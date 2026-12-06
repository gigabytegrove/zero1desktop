package companion

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

type nasManagementRequest struct {
	ID          string   `json:"id"`
	Operation   string   `json:"operation"`
	Target      string   `json:"target,omitempty"`
	Action      string   `json:"action,omitempty"`
	Devices     []string `json:"devices,omitempty"`
	Acknowledge string   `json:"acknowledge,omitempty"`
}

var managementDisk = regexp.MustCompile(`^/dev/sd[a-z]+$`)
var managementName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,127}$`)
var managementImage = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.:/@-]{0,254}$`)
var managementUnit = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.@:-]{0,127}\.service$`)

func managementAction(in nasManagementRequest) (method, endpoint string, payload any, err error) {
	invalid := errors.New("unsupported or invalid NAS management operation")
	empty := func() bool { return in.Target == "" && in.Action == "" && len(in.Devices) == 0 && in.Acknowledge == "" }
	simple := func() bool { return len(in.Devices) == 0 && in.Acknowledge == "" }
	switch in.Operation {
	case "raid-create":
		if in.Target == "" && in.Action == "" && len(in.Devices) == 2 && in.Devices[0] != in.Devices[1] &&
			managementDisk.MatchString(in.Devices[0]) && managementDisk.MatchString(in.Devices[1]) && in.Acknowledge == "ERASE BOTH DATA DRIVES" {
			return http.MethodPost, "/api/storage/raid1/create", map[string]any{"Devices": in.Devices, "Acknowledge": in.Acknowledge}, nil
		}
	case "raid-add":
		if in.Action == "" && len(in.Devices) == 0 && managementDisk.MatchString(in.Target) && in.Acknowledge == "ADD REPLACEMENT DRIVE" {
			return http.MethodPost, "/api/storage/raid1/add", map[string]string{"Device": in.Target, "Acknowledge": in.Acknowledge}, nil
		}
	case "raid-scrub":
		if empty() { return http.MethodPost, "/api/storage/raid1/scrub", map[string]string{}, nil }
	case "smart-test":
		if simple() && managementDisk.MatchString(in.Target) && (in.Action == "short" || in.Action == "long") {
			return http.MethodPost, "/api/storage/smart-test", map[string]string{"Device": in.Target, "Test": in.Action}, nil
		}
	case "container-action":
		if simple() && managementName.MatchString(in.Target) && (in.Action == "start" || in.Action == "stop" || in.Action == "restart") {
			return http.MethodPost, "/api/docker/containers/" + url.PathEscape(in.Target) + "/action", map[string]string{"Action": in.Action}, nil
		}
	case "container-logs":
		if simple() && managementName.MatchString(in.Target) && in.Action == "" {
			return http.MethodGet, "/api/docker/containers/" + url.PathEscape(in.Target) + "/logs?lines=300", nil, nil
		}
	case "image-pull":
		if simple() && managementImage.MatchString(in.Target) && in.Action == "" && !strings.Contains(in.Target, "..") {
			return http.MethodPost, "/api/docker/images/pull", map[string]string{"Image": in.Target}, nil
		}
	case "service-action":
		if simple() && managementUnit.MatchString(in.Target) {
			switch in.Action {
			case "start", "stop", "restart", "enable", "disable":
				return http.MethodPost, "/api/services/" + url.PathEscape(in.Target) + "/action", map[string]string{"Action": in.Action}, nil
			}
		}
	case "task-control":
		if simple() && managementName.MatchString(in.Target) {
			switch in.Action {
			case "pause", "resume", "stop", "cancel":
				return http.MethodPost, "/api/tasks/control", map[string]string{"task_id": in.Target, "action": in.Action}, nil
			}
		}
	case "task-dismiss":
		if simple() && managementName.MatchString(in.Target) && in.Action == "" {
			return http.MethodPost, "/api/tasks/dismiss", map[string]string{"task_id": in.Target}, nil
		}
	}
	return "", "", nil, invalid
}

// Fixed operations only: no caller-controlled URLs, verbs, raw bodies or shell.
// The original appliance enforces its own session, role and device safety checks.
func (s *Server) manageNAS(w http.ResponseWriter, r *http.Request) {
	var in nasManagementRequest
	if err := s.decode(r, &in); err != nil { s.bad(w, err); return }
	method, endpoint, payload, err := managementAction(in)
	if err != nil { s.bad(w, err); return }
	session, ok := s.activeNASSession(r.Context(), in.ID)
	if !ok {
		s.writeJSON(w, http.StatusUnauthorized, map[string]string{"error":"NAS administrator sign-in is required"})
		return
	}
	var body io.Reader
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil { s.bad(w, err); return }
		body = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(r.Context(), method, session.origin+endpoint, body)
	if err != nil { s.bad(w, err); return }
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Zero1Local-Desktop")
	if method == http.MethodPost {
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Zero1Local-Request", "1")
	}
	// Keep the same isolated cookie jar and no-redirect transport, with a
	// longer deadline for formatting or service actions. Never retry a mutation.
	client := *session.client
	client.Timeout = 3*time.Minute
	resp, err := client.Do(req)
	if err != nil {
		s.writeJSON(w, http.StatusBadGateway, map[string]string{"error":"NAS request did not return a result. Refresh the NAS state before retrying; the operation may have started."})
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized { s.dropNASSession(in.ID) }
	raw, err := io.ReadAll(io.LimitReader(resp.Body, (2<<20)+1))
	var result map[string]any
	if err != nil || len(raw) > 2<<20 || json.Unmarshal(raw, &result) != nil || result == nil {
		s.writeJSON(w, http.StatusBadGateway, map[string]string{"error":fmt.Sprintf("NAS returned HTTP %d without a valid operation result. Refresh before retrying.", resp.StatusCode)})
		return
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 || result["ok"] == false {
		msg, _ := result["error"].(string)
		if msg == "" { msg = fmt.Sprintf("NAS rejected operation (HTTP %d)", resp.StatusCode) }
		status := resp.StatusCode
		if status >= 200 && status < 300 { status = http.StatusConflict }
		s.writeJSON(w, status, map[string]string{"error":limitedNASMessage(msg)})
		return
	}
	s.writeJSON(w, http.StatusOK, result)
}

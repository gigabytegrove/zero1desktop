package companion

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
 "sync/atomic"
)

func TestManagementActionContract(t *testing.T) {
	for _, c := range []struct{ in nasManagementRequest; path string }{
		{nasManagementRequest{Operation:"raid-create", Devices:[]string{"/dev/sda","/dev/sdb"}, Acknowledge:"ERASE BOTH DATA DRIVES"}, "/api/storage/raid1/create"},
		{nasManagementRequest{Operation:"raid-add", Target:"/dev/sdb", Acknowledge:"ADD REPLACEMENT DRIVE"}, "/api/storage/raid1/add"},
		{nasManagementRequest{Operation:"raid-scrub"}, "/api/storage/raid1/scrub"},
		{nasManagementRequest{Operation:"smart-test",Target:"/dev/sda",Action:"short"}, "/api/storage/smart-test"},
		{nasManagementRequest{Operation:"container-action",Target:"monita",Action:"restart"}, "/api/docker/containers/monita/action"},
		{nasManagementRequest{Operation:"container-logs",Target:"monita"}, "/api/docker/containers/monita/logs?lines=300"},
		{nasManagementRequest{Operation:"image-pull",Target:"ghcr.io/gigabytegrove/monita:latest"}, "/api/docker/images/pull"},
		{nasManagementRequest{Operation:"service-action",Target:"smbd.service",Action:"restart"}, "/api/services/smbd.service/action"},
		{nasManagementRequest{Operation:"task-control",Target:"abc123",Action:"pause"}, "/api/tasks/control"},
		{nasManagementRequest{Operation:"raid-create",Devices:[]string{"/dev/sda","/dev/sda"},Acknowledge:"ERASE BOTH DATA DRIVES"}, ""},
		{nasManagementRequest{Operation:"raid-create",Devices:[]string{"/dev/sda","/dev/sdb"}}, ""},
		{nasManagementRequest{Operation:"raid-add",Target:"/dev/../../etc/passwd",Acknowledge:"ADD REPLACEMENT DRIVE"}, ""},
		{nasManagementRequest{Operation:"container-action",Target:"../escape",Action:"start"}, ""},
		{nasManagementRequest{Operation:"service-action",Target:"smbd.service",Action:"mask"}, ""},
		{nasManagementRequest{Operation:"http://external.invalid"}, ""},
	} {
		_, path, _, err := managementAction(c.in)
		if path != c.path || (err == nil) != (c.path != "") { t.Errorf("%+v: %q %v",c.in,path,err) }
	}
}

func TestManagementUsesNASSessionAndMutationGuard(t *testing.T) {
	var calls atomic.Int32
	nas := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
		w.Header().Set("Content-Type","application/json")
		switch r.URL.Path {
		case "/api/login":
			http.SetCookie(w,&http.Cookie{Name:"zero1_session",Value:"session-a",Path:"/",HttpOnly:true})
			io.WriteString(w,`{"ok":true,"username":"root","role":"administrator"}`)
		case "/api/storage/raid1/scrub":
			calls.Add(1)
			c,err:=r.Cookie("zero1_session")
			if err!=nil||c.Value!="session-a"||r.Method!="POST"||r.Header.Get("X-Zero1Local-Request")!="1" {t.Error("missing NAS authorization");w.WriteHeader(403);io.WriteString(w,`{"error":"denied"}`);return}
			var p map[string]any
			if json.NewDecoder(r.Body).Decode(&p)!=nil||len(p)!=0 {t.Error("wrong payload")}
			w.WriteHeader(409)
			io.WriteString(w,`{"error":"RAID unavailable"}`)
		default: http.NotFound(w,r)
		}
	}))
	defer nas.Close()
	s,err:=New(tempStore(t),nil)
	if err!=nil {t.Fatal(err)}
	s.origin="http://127.0.0.1:8124"
	if err:=s.store.Update(func(c *Config)error{c.Devices=append(c.Devices,InstalledDevice{ID:"nas",Name:"NAS",URL:nas.URL});return nil});err!=nil{t.Fatal(err)}
	req:=map[string]string{"id":"nas","operation":"raid-scrub"}
	if w:=nasTestRequest(t,s,"POST","/api/nas/manage",req);w.Code!=401 {t.Fatalf("unauthenticated: %d",w.Code)}
	session,err:=s.loginNAS(context.Background(),nas.URL,nasLoginRequest{Username:"root",Password:"secret",AllowHTTP:true})
	if err!=nil{t.Fatal(err)}
	s.nasMu.Lock()
	s.nasSessions["nas"]=session
	s.nasMu.Unlock()
	w:=nasTestRequest(t,s,"POST","/api/nas/manage",req)
	if w.Code!=409||calls.Load()!=1 {t.Fatalf("status %d, calls %d: %s",w.Code,calls.Load(),w.Body.String())}
}

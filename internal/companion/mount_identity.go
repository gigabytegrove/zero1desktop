package companion

import (
 "context"
 "encoding/json"
 "errors"
 "net/http"
 "strings"
 "time"
)

// A saved mapping is not proof of an active connection. Only an exact
// native redirector or mount-table match establishes its current identity.
type MappingStatus struct {
 Status string `json:"status"`
 Message string `json:"message"`
}

func inspectWindowsMapping(raw string, m Mapping) MappingStatus {
 var records []struct {
  LocalPath string
  RemotePath string
  Status string
 }
 if err:=json.Unmarshal([]byte(strings.TrimPrefix(raw,"\ufeff")),&records);err!=nil || len(records)!=1 {
  return MappingStatus{"unknown","Windows mapping identity could not be verified."}
 }
 record:=records[0]
 if !strings.EqualFold(record.LocalPath,m.Target) || !strings.EqualFold(record.RemotePath,`\\`+m.Server+`\`+m.Remote) {
  return MappingStatus{"conflict","The drive letter is assigned to a different mapping. No changes were made."}
 }
 if strings.EqualFold(record.Status,"OK") {
  return MappingStatus{"connected","Windows reports the expected SMB mapping is connected."}
 }
 return MappingStatus{"disconnected","Windows reports the expected mapping, but not an active connection."}
}

func inspectNFSMount(raw string,m Mapping) MappingStatus {
 var table struct { Filesystems []struct { Source string; Target string; Fstype string } }
 if err:=json.Unmarshal([]byte(raw),&table);err!=nil || len(table.Filesystems)!=1 {
  return MappingStatus{"unknown","Linux mount identity could not be verified."}
 }
 f:=table.Filesystems[0]
 if f.Target!=m.Target || f.Source!=m.Server+":"+m.Remote || (f.Fstype!="nfs" && f.Fstype!="nfs4") {
  return MappingStatus{"conflict","The mount point does not match the saved NFS source. No changes were made."}
 }
 return MappingStatus{"mounted","Linux reports the expected NFS mount. Server availability is not tested."}
}

func(s *Server) inspectMapping(ctx context.Context,m Mapping) MappingStatus {
 ctx,cancel:=context.WithTimeout(ctx,8*time.Second)
 defer cancel()
 switch {
 case s.goos=="windows" && m.Protocol=="smb":
  // The only interpolated value is a validated drive letter. No NAS-supplied
  // hostname, share, password or other untrusted string enters PowerShell.
  if !targetPattern.MatchString(m.Target) {return MappingStatus{"unknown","Invalid saved drive letter."}}
  script:="$ErrorActionPreference='Stop'; $m=@(Get-SmbMapping -LocalPath '"+m.Target+"'); ConvertTo-Json -InputObject @($m | ForEach-Object { @{LocalPath=[string]$_.LocalPath;RemotePath=[string]$_.RemotePath;Status=[string]$_.Status} }) -Compress"
  out,err:=s.runner.Run(ctx,"powershell.exe","-NoLogo","-NoProfile","-NonInteractive","-Command",script)
  if err!=nil{return MappingStatus{"unknown","Windows did not return a verified SMB mapping. Check File Explorer."}}
  return inspectWindowsMapping(out,m)
 case s.goos=="linux" && m.Protocol=="nfs":
  out,err:=s.runner.Run(ctx,"findmnt","--json","--mountpoint",m.Target,"--output","SOURCE,TARGET,FSTYPE")
  if err!=nil{return MappingStatus{"unknown","Linux did not return a verified NFS mount. Check the system mount table."}}
  return inspectNFSMount(out,m)
 default:
  return MappingStatus{"unverified","Live status is not available for this desktop-volume adapter. Check your file manager."}
 }
}

func(s *Server) mappingStatusAPI(w http.ResponseWriter,r *http.Request) {
 var in struct{ID string `json:"id"`}
 if err:=s.decode(r,&in);err!=nil{s.bad(w,err);return}
 s.mountMu.Lock();defer s.mountMu.Unlock()
 for _,m:=range s.store.Snapshot().Mappings {
  if m.ID==in.ID{s.writeJSON(w,200,s.inspectMapping(r.Context(),m));return}
 }
 s.bad(w,errors.New("unknown saved mapping"))
}

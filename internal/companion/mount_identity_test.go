package companion

import (
 "context"
 "encoding/json"
 "errors"
 "strings"
 "testing"
)

func TestMappingIdentity(t *testing.T) {
 windows:=Mapping{Protocol:"smb",Server:"NAS",Remote:"Docs",Target:"Z:"}
 for _,x:=range []struct{local,remote,state,want string}{
  {"z:",`\\nas\docs`,"OK","connected"},
  {"Z:",`\\NAS\Docs`,"Unavailable","disconnected"},
  {"Z:",`\\other\Docs`,"OK","conflict"},
  {"Y:",`\\NAS\Docs`,"OK","conflict"},
 } {
  b,_:=json.Marshal([]map[string]string{{"LocalPath":x.local,"RemotePath":x.remote,"Status":x.state}})
  if got:=inspectWindowsMapping(string(b),windows);got.Status!=x.want{t.Fatalf("Windows: %+v want %s",got,x.want)}
 }
 if got:=inspectWindowsMapping("[]",windows);got.Status!="unknown"{t.Fatal(got)}
 linux:=Mapping{Protocol:"nfs",Server:"nas",Remote:"/disk0/Docs",Target:"/mnt/docs"}
 for _,x:=range []struct{source,target,fstype,want string}{
  {"nas:/disk0/Docs","/mnt/docs","nfs","mounted"},
  {"other:/disk0/Docs","/mnt/docs","nfs","conflict"},
  {"nas:/disk0/Docs","/mnt","nfs","conflict"},
  {"nas:/disk0/Docs","/mnt/docs","ext4","conflict"},
 } {
  b,_:=json.Marshal(map[string]any{"filesystems":[]map[string]string{{"source":x.source,"target":x.target,"fstype":x.fstype}}})
  if got:=inspectNFSMount(string(b),linux);got.Status!=x.want{t.Fatalf("Linux: %+v want %s",got,x.want)}
 }
 if got:=inspectNFSMount("invalid",linux);got.Status!="unknown"{t.Fatal(got)}
}

type identityRunner struct {commands []string; output string; err error}
func(f *identityRunner)Run(_ context.Context,name string,args ...string)(string,error){
 f.commands=append(f.commands,name+" "+strings.Join(args," "))
 return f.output,f.err
}

func TestUnmountRefusesChangedMapping(t *testing.T){
 for _,platform:=range []string{"windows","linux"}{
  t.Run(platform,func(t *testing.T){
   svc,err:=New(tempStore(t),nil);if err!=nil{t.Fatal(err)}
   svc.goos=platform
   m:=Mapping{ID:"saved",DeviceID:"a",Server:"nas",Protocol:"smb",Remote:"Docs",Target:"Z:"}
   output:=`[{"LocalPath":"Z:","RemotePath":"\\\\other\\Docs","Status":"OK"}]`
   if platform=="linux"{m.Protocol="nfs";m.Remote="/disk0/Docs";m.Target="/mnt/docs";output=`{"filesystems":[{"source":"other:/disk0/Docs","target":"/mnt/docs","fstype":"nfs"}]}`}
   f:=&identityRunner{output:output};svc.runner=f
   if err:=svc.store.Update(func(c *Config)error{c.Mappings=append(c.Mappings,m);return nil});err!=nil{t.Fatal(err)}
   if _,err:=svc.unmount(context.Background(),m.ID);err==nil{t.Fatal("conflicting mapping was accepted")}
   if len(f.commands)!=1||strings.Contains(f.commands[0],"/delete")||strings.Contains(f.commands[0],"umount"){t.Fatal(f.commands)}
   if len(svc.store.Snapshot().Mappings)!=1{t.Fatal("saved metadata removed")}
   f.err=errors.New("native utility failed")
   if _,err:=svc.unmount(context.Background(),m.ID);err==nil{t.Fatal("unverified mapping was accepted")}
   if len(f.commands)!=2{t.Fatal(f.commands)}
  })
 }
}

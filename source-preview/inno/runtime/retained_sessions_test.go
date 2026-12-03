package main
import ("os";"path/filepath";"testing")
func TestRetainedSessionsReinstall(t *testing.T) {
	r:=claimed(t)
	base:="sessions/native-v210-integrated-20261129_180000_123456/"
	put(t,r,base+"native-preview.log","generated")
	put(t,r,base+"original.rpv","keep recording")
	put(t,r,base+"unknown.txt","keep unknown")
	if e:=cleanupGeneratedData(r,true,link);e!=nil {t.Fatal(e)}
	if e:=validateRetainedSessions(r,link);e!=nil {t.Fatal(e)}
	exists(t,filepath.Join(r,filepath.FromSlash(base+"native-preview.log")),false)
	for n,want:=range map[string]string{"original.rpv":"keep recording","unknown.txt":"keep unknown"} {
		b,e:=os.ReadFile(filepath.Join(r,filepath.FromSlash(base+n)));if e!=nil||string(b)!=want {t.Fatal("retained data changed",n,e)}
	}
	if e:=validateRetainedSessions(r,func(path string,st os.FileInfo)bool{return link(path,st)||filepath.Base(path)=="unknown.txt"});e==nil {t.Fatal("reparse-like entry was accepted")}
}

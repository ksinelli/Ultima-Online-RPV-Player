package main
import ("testing"; "fmt")
func TestPythonSlotSelection(t *testing.T) {
    for _,tc := range []struct{occupied map[string]bool; want string}{
        {map[string]bool{}, "3.14"},
        {map[string]bool{"3.14":true}, "3.13"},
        {map[string]bool{"3.13":true}, "3.14"},
        {map[string]bool{"3.13":true,"3.14":true}, ""},
    } {
        p,e:=selectPythonPackage(func(v string)error{if tc.occupied[v]{return fmt.Errorf("registered elsewhere: %s",v)};return nil})
        if tc.want=="" {if e==nil {t.Fatal("occupied slots must fail")};continue}
        if e!=nil || p.version!=tc.want {t.Fatalf("want %s, got %+v %v",tc.want,p,e)}
        q,ok:=pythonPackageForTree("python-"+p.version);if !ok || q.sha!=p.sha || !knownPythonBootstrapHash(p.sha){t.Fatal("inconsistent ownership metadata")}
    }
}

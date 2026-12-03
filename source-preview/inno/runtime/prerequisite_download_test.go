package main

import (
	"archive/zip"
	"crypto/sha256"
	"crypto/sha512"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestDownloadChecks(t *testing.T) {
	data := []byte("fixture vendor download")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/missing" {
			w.WriteHeader(404)
			return
		}
		w.Write(data)
	}))
	defer server.Close()
	for _, c := range []struct {
		name, route, hash string
		max               int64
		ok                bool
	}{
		{"sha256", "/", fmt.Sprintf("%x", sha256.Sum256(data)), 1024, true},
		{"sha512", "/", fmt.Sprintf("%x", sha512.Sum512(data)), 1024, true},
		{"wrong hash", "/", fmt.Sprintf("%x", sha256.Sum256([]byte("wrong"))), 1024, false},
		{"size limit", "/", fmt.Sprintf("%x", sha256.Sum256(data)), 1, false},
		{"http error", "/missing", fmt.Sprintf("%x", sha256.Sum256(data)), 1024, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), "download")
			e := checkedDownload(server.Client(), server.URL+c.route, p, c.hash, c.max)
			if (e == nil) != c.ok {
				t.Fatalf("unexpected outcome %v", e)
			}
			b, e := os.ReadFile(p)
			if c.ok && string(b) != string(data) {
				t.Fatal("incorrect bytes")
			}
			if !c.ok && !os.IsNotExist(e) {
				t.Fatal("bad file retained")
			}
		})
	}
}
func TestRuntimeZipSafety(t *testing.T) {
	for _, c := range []struct {
		name    string
		entries []string
		ok      bool
	}{{"normal", []string{"dotnet.exe", "shared/Microsoft.NETCore.App/10.0.15/coreclr.dll"}, true}, {"traversal", []string{"../escape"}, false}, {"case alias", []string{"dotnet.exe", "DOTNET.EXE"}, false}, {"absolute", []string{"/escape"}, false}, {"device", []string{"CON"}, false}} {
		t.Run(c.name, func(t *testing.T) {
			d := t.TempDir()
			p := filepath.Join(d, "fixture.zip")
			f, e := os.Create(p)
			if e != nil {
				t.Fatal(e)
			}
			z := zip.NewWriter(f)
			for _, n := range c.entries {
				w, e := z.Create(n)
				if e != nil {
					t.Fatal(e)
				}
				w.Write([]byte("sample"))
			}
			z.Close()
			f.Close()
			stage := filepath.Join(d, "stage")
			os.Mkdir(stage, 0700)
			e = extractRuntime(p, stage)
			if (e == nil) != c.ok {
				t.Fatalf("unexpected result %v", e)
			}
		})
	}
}

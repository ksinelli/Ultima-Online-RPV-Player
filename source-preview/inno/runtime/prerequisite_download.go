package main

import (
	"archive/zip"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"fmt"
	"hash"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Pinned vendor packages, not third-party mirrors. See PREREQUISITES.md.
const pythonURL = "https://www.python.org/ftp/python/3.14.10/python-3.14.10-amd64.exe"
const pythonSHA = "92480239264744fe0386a1bd8275786fefa126e3129e56a68e22b52c73329965"
const dotnetURL = "https://builds.dotnet.microsoft.com/dotnet/Runtime/10.0.15/dotnet-runtime-10.0.15-win-x64.zip"
const dotnetSHA = "06f0bedd59ae4ac722ada805a6d6bbf605bcdc790c71f59b7003878072902b5cde5dec8c40c0baa81192660d4748e9d79afdbdcb0c0ea9d6b821d0a044c4c6dd"
const downloadLimit int64 = 128 << 20
// The fallback uses the official signed 3.13.17 x64 installer; the
// existing wheel pins already cover CPython 3.13.
type pythonPackage struct { version, release, url, sha string }
var pythonPackages = []pythonPackage{
    {"3.14", "3.14.10", pythonURL, pythonSHA},
    {"3.13", "3.13.17", "https://www.python.org/ftp/python/3.13.17/python-3.13.17-amd64.exe", "5da012101ba2e17113a9a1cd901e9ce1441086f2b7ecb5de06ec94163899a190"},
}
func selectPythonPackage(check func(string) error) (pythonPackage, error) {
    var reasons []string
    for _, p := range pythonPackages {
        if e := check(p.version); e == nil { return p, nil } else { reasons = append(reasons,e.Error()) }
    }
    return pythonPackage{}, fmt.Errorf("No unoccupied private Python install slot; existing installations preserved: %s",strings.Join(reasons,"; "))
}
func pythonPackageForTree(tree string) (pythonPackage, bool) {
    for _, p := range pythonPackages {
        if tree == "python-"+p.version { return p,true }
    }
    return pythonPackage{},false
}
func knownPythonBootstrapHash(h string) bool {
    for _, p := range pythonPackages { if h==p.sha {return true} }
    return false
}

func checkedDownload(client *http.Client, url, target, want string, max int64) error {
	var h hash.Hash
	switch len(want) {
	case 64:
		h = sha256.New()
	case 128:
		h = sha512.New()
	default:
		return fmt.Errorf("invalid digest length")
	}
	r, e := client.Get(url)
	if e != nil {
		return e
	}
	defer r.Body.Close()
	if r.StatusCode != http.StatusOK {
		return fmt.Errorf("download HTTP status %d", r.StatusCode)
	}
	if r.ContentLength > max {
		return fmt.Errorf("download too large")
	}
	f, e := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		return e
	}
	ok := false
	defer func() {
		if !ok {
			os.Remove(target)
		}
	}()
	n, e := io.Copy(io.MultiWriter(f, h), io.LimitReader(r.Body, max+1))
	closeErr := f.Close()
	if e != nil {
		return e
	}
	if closeErr != nil {
		return closeErr
	}
	if n > max || hex.EncodeToString(h.Sum(nil)) != want {
		return fmt.Errorf("download size or checksum mismatch")
	}
	ok = true
	return nil
}
func vendorClient() *http.Client {
	return &http.Client{Timeout: 15 * time.Minute, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) >= 5 || r.URL.Scheme != "https" || r.URL.Host != via[0].URL.Host {
			return fmt.Errorf("unexpected download redirect")
		}
		return nil
	}}
}

// Caller creates a new empty private staging directory; never unpack over installed files.
func extractRuntime(archive, stage string) error {
	z, e := zip.OpenReader(archive)
	if e != nil {
		return e
	}
	defer z.Close()
	if len(z.File) > 10000 {
		return fmt.Errorf("too many runtime entries")
	}
	seen := map[string]bool{}
	var total uint64
	for _, f := range z.File {
		n := strings.TrimSuffix(f.Name, "/")
		k := strings.ToLower(n)
		if !valid(n) || seen[k] || (!f.FileInfo().IsDir() && !f.Mode().IsRegular()) {
			return fmt.Errorf("unsafe runtime entry %s", f.Name)
		}
		seen[k] = true
		if f.UncompressedSize64 > 256<<20 || total > 512<<20-f.UncompressedSize64 {
			return fmt.Errorf("runtime archive too large")
		}
		total += f.UncompressedSize64
		p := filepath.Join(stage, filepath.FromSlash(n))
		if f.FileInfo().IsDir() {
			if e = os.MkdirAll(p, 0700); e != nil {
				return e
			}
			continue
		}
		if e = os.MkdirAll(filepath.Dir(p), 0700); e != nil {
			return e
		}
		r, e := f.Open()
		if e != nil {
			return e
		}
		out, e := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if e != nil {
			r.Close()
			return e
		}
		nbytes, cp := io.Copy(out, io.LimitReader(r, int64(f.UncompressedSize64)+1))
		r.Close()
		cl := out.Close()
		if cp != nil || cl != nil || nbytes != int64(f.UncompressedSize64) {
			return fmt.Errorf("runtime extraction failed: %s", n)
		}
	}
	return nil
}

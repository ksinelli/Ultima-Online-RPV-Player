package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func exists(t *testing.T, p string, want bool) {
	t.Helper()
	_, e := os.Lstat(p)
	if want && e != nil || !want && !os.IsNotExist(e) {
		t.Fatalf("%s exists want %v, error=%v", p, want, e)
	}
}
func claimed(t *testing.T) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "data")
	if e := claimData(p, link); e != nil {
		t.Fatal(e)
	}
	return p
}
func TestRefuseUnrecognizedData(t *testing.T) {
	r := t.TempDir()
	put(t, r, "my.rpv", "recording")
	if e := claimData(r, link); e == nil {
		t.Fatal("adopted unrelated directory")
	}
	exists(t, filepath.Join(r, "my.rpv"), true)
}
func TestRuntimeCleanRemoval(t *testing.T) {
	r := claimed(t)
	for _, tree := range runtimeTrees {
		if e := startOwnedTree(r, tree, link); e != nil {
			t.Fatal(e)
		}
		put(t, r, tree+"/lib/module.py", "test")
		put(t, r, tree+"/bin/host.exe", "runtime")
		put(t, r, tree+"/lib/__pycache__/module.cpython-314.pyc", "first")
		if e := capturePendingTrees(r, []string{tree}, link); e != nil {
			t.Fatal(e)
		}
		put(t, r, tree+"/lib/__pycache__/module.cpython-314.pyc", "regenerated")
		p, e := removeOwnedTree(r, tree, link)
		if e != nil || len(p) != 0 {
			t.Fatal(p, e)
		}
		exists(t, filepath.Join(r, tree), false)
		exists(t, filepath.Join(r, runtimeManifestName(tree)), false)
	}
	exists(t, filepath.Join(r, dataOwnerName), true)
}
func TestRuntimePreservesUnknownModifiedMedia(t *testing.T) {
	r := claimed(t)
	if e := startOwnedTree(r, "runtime", link); e != nil {
		t.Fatal(e)
	}
	put(t, r, "runtime/a.dll", "original")
	put(t, r, "runtime/b.dll", "original")
	put(t, r, "runtime/pkg/a.py", "source")
	if e := capturePendingTrees(r, []string{"runtime"}, link); e != nil {
		t.Fatal(e)
	}
	put(t, r, "runtime/a.dll", "modified")
	put(t, r, "runtime/copy.rpv", "recording")
	put(t, r, "runtime/movie.mp4", "video")
	put(t, r, "runtime/pkg/__pycache__/a.cpython-314.pyc", "generated")
	put(t, r, "runtime/pkg/__pycache__/unrelated.cpython-314.pyc", "unknown")
	if e := startOwnedTree(r, "runtime", link); e == nil {
		t.Fatal("repair enrolled unknown/modified data")
	}
	p, e := removeOwnedTree(r, "runtime", link)
	if e != nil || len(p) < 1 {
		t.Fatal(p, e)
	}
	for _, n := range []string{"runtime/a.dll", "runtime/copy.rpv", "runtime/movie.mp4", "runtime/pkg/__pycache__/unrelated.cpython-314.pyc"} {
		exists(t, filepath.Join(r, filepath.FromSlash(n)), true)
	}
	for _, n := range []string{"runtime/b.dll", "runtime/pkg/a.py", "runtime/pkg/__pycache__/a.cpython-314.pyc"} {
		exists(t, filepath.Join(r, filepath.FromSlash(n)), false)
	}
}
func TestRuntimeRefusesUnownedAndLinks(t *testing.T) {
	r := claimed(t)
	put(t, r, "runtime/external.exe", "independent")
	if e := startOwnedTree(r, "runtime", link); e == nil {
		t.Fatal("adopted runtime")
	}
	kept, e := removeOwnedTree(r, "runtime", link)
	if e != nil || len(kept) == 0 {
		t.Fatal(kept, e)
	}
	exists(t, filepath.Join(r, "runtime/external.exe"), true)
	other := t.TempDir()
	put(t, other, "external.dll", "external")
	if e := startOwnedTree(r, "dotnet-10", link); e != nil {
		t.Fatal(e)
	}
	if e := os.Symlink(other, filepath.Join(r, "dotnet-10")); e != nil {
		t.Skip(e)
	}
	if e := capturePendingTrees(r, []string{"dotnet-10"}, link); e == nil {
		t.Fatal("captured linked runtime")
	}
	exists(t, filepath.Join(other, "external.dll"), true)
}
func TestInterruptedRuntimeNotAdopted(t *testing.T) {
	r := claimed(t)
	if e := startOwnedTree(r, "runtime", link); e != nil {
		t.Fatal(e)
	}
	put(t, r, "runtime/partial.exe", "partial")
	if e := startOwnedTree(r, "runtime", link); e == nil {
		t.Fatal("accepted previous pending ownership")
	}
	p, e := removeOwnedTree(r, "runtime", link)
	if e != nil || len(p) == 0 {
		t.Fatal(p, e)
	}
	exists(t, filepath.Join(r, "runtime/partial.exe"), true)
}
func TestRuntimeManifestScope(t *testing.T) {
	r := claimed(t)
	h := put(t, r, "outside.txt", "keep")
	put(t, r, runtimeManifestName("runtime"), fmt.Sprintf(`{"outside.txt":"%s"}`, h))
	if _, e := removeOwnedTree(r, "runtime", link); e == nil {
		t.Fatal("accepted path outside runtime")
	}
	exists(t, filepath.Join(r, "outside.txt"), true)
}
func TestGeneratedDataAndOptionalPreferences(t *testing.T) {
	for _, removePrefs := range []bool{false, true} {
		t.Run(fmt.Sprint(removePrefs), func(t *testing.T) {
			r := claimed(t)
			key := strings.Repeat("a", 64)
			cache := "cache-v199/" + key + "/"
			put(t, r, cache+"prepared.json", fmt.Sprintf(`{"recording_sha256":"%s","product_version":149}`, key))
			for _, n := range []string{"clip.json", "bootstrap.json", "inventory.json", "report.json"} {
				put(t, r, cache+n, "generated")
			}
			session := "sessions/native-v210-integrated-20261129_180000_123456/"
			for _, n := range []string{"native-preview.log", "control/open_next.txt", "profiles/offline-rpv/OfflineReplay/RecordedPlayer/profile.json", "effective-packets.rpn"} {
				put(t, r, session+n, "generated")
			}
			put(t, r, session+"original.rpv", "original")
			put(t, r, session+"export.mp4", "export")
			put(t, r, session+"unknown.txt", "keep")
			put(t, r, "python-install_core.log", "log")
			put(t, r, "launcher.log", "log")
			put(t, r, "export-preferences.json", "preferences")
			put(t, r, "layouts/"+key+".txt", "layout")
			put(t, r, "outside.mp4", "video")
			if e := cleanupGeneratedData(r, removePrefs, link); e != nil {
				t.Fatal(e)
			}
			for _, n := range []string{cache + "prepared.json", session + "native-preview.log", session + "control/open_next.txt", session + "effective-packets.rpn", "python-install_core.log", "launcher.log"} {
				exists(t, filepath.Join(r, filepath.FromSlash(n)), false)
			}
			for _, n := range []string{session + "original.rpv", session + "export.mp4", session + "unknown.txt", "outside.mp4"} {
				exists(t, filepath.Join(r, filepath.FromSlash(n)), true)
			}
			for _, n := range []string{"export-preferences.json", "layouts/" + key + ".txt"} {
				exists(t, filepath.Join(r, filepath.FromSlash(n)), !removePrefs)
			}
		})
	}
}
func TestUnrecognizedCachePreserved(t *testing.T) {
	r := claimed(t)
	key := strings.Repeat("b", 64)
	base := "cache-v199/" + key + "/"
	put(t, r, base+"prepared.json", `{"recording_sha256":"wrong","product_version":149}`)
	for _, n := range []string{"clip.json", "bootstrap.json", "inventory.json", "original.rpv"} {
		put(t, r, base+n, "user data")
	}
	if e := cleanupGeneratedData(r, true, link); e != nil {
		t.Fatal(e)
	}
	exists(t, filepath.Join(r, filepath.FromSlash(base+"original.rpv")), true)
	exists(t, filepath.Join(r, filepath.FromSlash(base+"prepared.json")), true)
}

// The vendor's uninstall is outside our control. Only allow it for an unchanged
// private tree (plus normal regenerated bytecode); these tests never execute it.
func TestVendorUninstallTreeGuard(t *testing.T) {
	for _, scenario := range []struct {
		name     string
		file     string
		contents string
		allow    bool
	}{
		{"unchanged", "", "", true},
		{"regenerated bytecode", "lib/__pycache__/module.cpython-314.pyc", "updated", true},
		{"modified source", "lib/module.py", "changed", false},
		{"extra installed package", "lib/site-packages/extra.py", "user package", false},
		{"unknown bytecode", "lib/__pycache__/other.cpython-314.pyc", "unknown", false},
		{"original recording", "recording.rpv", "user recording", false},
		{"exported video", "video.mp4", "user video", false},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			r := claimed(t)
			const tree = "python-3.14"
			if e := startOwnedTree(r, tree, link); e != nil {
				t.Fatal(e)
			}
			put(t, r, tree+"/python.exe", "interpreter")
			put(t, r, tree+"/lib/module.py", "original")
			put(t, r, tree+"/lib/__pycache__/module.cpython-314.pyc", "first")
			if e := capturePendingTrees(r, []string{tree}, link); e != nil {
				t.Fatal(e)
			}
			m, e := loadTreeManifest(r, tree, link)
			if e != nil {
				t.Fatal(e)
			}
			if scenario.file != "" {
				put(t, r, tree+"/"+scenario.file, scenario.contents)
			}
			e = verifyVendorUninstallTree(r, tree, m, link)
			if (e == nil) != scenario.allow {
				t.Fatalf("allow=%v; got %v", scenario.allow, e)
			}
			if scenario.file != "" {
				p := filepath.Join(r, filepath.FromSlash(tree+"/"+scenario.file))
				b, e := os.ReadFile(p)
				if e != nil || string(b) != scenario.contents {
					t.Fatalf("guard modified user files: %v", e)
				}
			}
		})
	}
}

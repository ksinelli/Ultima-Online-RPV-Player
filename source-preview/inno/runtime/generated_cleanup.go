package main

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var cacheEntryName = regexp.MustCompile(`^[0-9a-f]{64}(-[0-9a-f]{32})?$`)
var sessionEntryName = regexp.MustCompile(`^native-v210-integrated-[0-9]{8}_[0-9]{6}_[0-9]{6}$`)
var commandFileName = regexp.MustCompile(`^cmd_[0-9]+\.txt$`)
var layoutFileName = regexp.MustCompile(`^[0-9a-f]{64}\.txt$`)
var pythonLogName = regexp.MustCompile(`^python-(install|uninstall)(_[A-Za-z0-9_.-]+)?\.log$`)
var cacheFiles = map[string]bool{"prepared.json": true, "clip.json": true, "bootstrap.json": true, "inventory.json": true, "report.json": true}
var sessionFiles = map[string]bool{
	"legacy_preparation_v220.json": true, "clock_preparation_v199.json": true, "effective-packets.rpn": true,
	"ctf_detection_v195.json": true, "native_packet_audit.json": true, "settings.json": true, "clip_parity_v199.json": true,
	"native-preview.log": true, "native-export-v208.log": true, "native-export-v202.log": true, "export_profile_v208.json": true,
	"export-spec.json": true, "movement_calibration_v186.json": true, "movement_calibration_v187.json": true,
	"spatial_calibration_v185.json": true, "route_audit_summary_v183.json": true, "animation_trace_v210.txt": true, "elevation_trace_error.txt": true,
}
var sessionProfileFiles = map[string]bool{"default.json": true, "globalprofile.json": true, "profile.json": true, "gumps.xml": true, "macros.xml": true}
var sessionControlFiles = map[string]bool{"open_next.txt": true, "restore-layout-v213.txt": true, "restore-gumps-v213.txt": true, "restore-viewport-v213.txt": true, "viewer-layout-v213.txt": true, "export_request_v208.txt": true, "command.txt": true, "status.txt": true, "status.json": true, "status_0.json": true, "status_1.json": true, "position_audit.jsonl": true, "playback_status.txt": true, "playback_command.txt": true}

func cleanGeneratedCache(root, name string, link reparseCheck) error {
	p, e := checkedPath(root, name, link)
	if e != nil {
		return e
	}
	entries, e := os.ReadDir(p)
	if os.IsNotExist(e) {
		return nil
	}
	if e != nil {
		return e
	}
	for _, entry := range entries {
		if !entry.IsDir() || !cacheEntryName.MatchString(entry.Name()) {
			continue
		}
		rel := name + "/" + entry.Name()
		d, e := checkedPath(root, rel, link)
		if e != nil {
			return e
		}
		files, e := os.ReadDir(d)
		if e != nil {
			return e
		}
		expected := map[string]bool{}
		safe := true
		for _, f := range files {
			if !cacheFiles[f.Name()] || f.IsDir() {
				safe = false
				break
			}
			q, e := checkedPath(root, rel+"/"+f.Name(), link)
			if e != nil {
				return e
			}
			st, e := os.Lstat(q)
			if e != nil {
				return e
			}
			if !st.Mode().IsRegular() {
				safe = false
				break
			}
			expected[f.Name()] = true
		}
		if !safe || !expected["prepared.json"] || !expected["clip.json"] || !expected["bootstrap.json"] || !expected["inventory.json"] {
			continue
		}
		b, e := readSmall(filepath.Join(d, "prepared.json"), 16<<20)
		if e != nil {
			continue
		}
		var report struct {
			SHA     string `json:"recording_sha256"`
			Version int    `json:"product_version"`
		}
		if json.Unmarshal(b, &report) != nil || report.SHA != entry.Name()[:64] || report.Version != 149 {
			continue
		}
		for n := range expected {
			if e = removeRegular(root, rel+"/"+n, link); e != nil {
				return e
			}
		}
		_ = os.Remove(d)
	}
	_ = os.Remove(p)
	return nil
}
func generatedSessionFile(rel string) bool {
	parts := strings.Split(rel, "/")
	if len(parts) == 1 {
		return sessionFiles[rel]
	}
	if parts[0] == "control" && len(parts) == 2 {
		return sessionControlFiles[parts[1]] || commandFileName.MatchString(parts[1])
	}
	if parts[0] == "profiles" {
		return sessionProfileFiles[parts[len(parts)-1]]
	}
	return false
}
// Retained session files are not runtime dependencies. Do not follow links,
 // execute retained files, overwrite them, or authorize their deletion here.
func validateRetainedSessions(root string, link reparseCheck) error {
	p, e := checkedPath(root, "sessions", link)
	if e != nil { return e }
	st, e := os.Lstat(p)
	if e != nil { return e }
	if !st.IsDir() || link(p,st) { return fmt.Errorf("Unsafe retained sessions directory: %s",p) }
	return filepath.WalkDir(p,func(path string,item fs.DirEntry,err error) error {
		if err != nil { return err }
		st,err:=item.Info()
		if err != nil { return err }
		if link(path,st) || (!st.IsDir() && !st.Mode().IsRegular()) {
			return fmt.Errorf("Unsafe retained session entry: %s",path)
		}
		return nil
	})
}

func cleanSessions(root string, link reparseCheck) error {
	p, e := checkedPath(root, "sessions", link)
	if e != nil {
		return e
	}
	entries, e := os.ReadDir(p)
	if os.IsNotExist(e) {
		return nil
	}
	if e != nil {
		return e
	}
	for _, entry := range entries {
		if !entry.IsDir() || !sessionEntryName.MatchString(entry.Name()) {
			continue
		}
		rel := "sessions/" + entry.Name()
		d, e := checkedPath(root, rel, link)
		if e != nil {
			return e
		}
		var remove []string
		e = filepath.WalkDir(d, func(path string, item fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			st, err := item.Info()
			if err != nil {
				return err
			}
			if link(path, st) {
				if item.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			if item.IsDir() || !st.Mode().IsRegular() {
				return nil
			}
			n, err := filepath.Rel(d, path)
			if err != nil {
				return err
			}
			n = filepath.ToSlash(n)
			if valid(n) && !protectedMedia(n) && generatedSessionFile(n) {
				remove = append(remove, rel+"/"+n)
			}
			return nil
		})
		if e != nil {
			return e
		}
		for _, n := range remove {
			if e = removeRegular(root, n, link); e != nil {
				return e
			}
		}
		if e = pruneEmpty(d, link); e != nil {
			return e
		}
	}
	_ = os.Remove(p)
	return nil
}
func cleanupGeneratedData(root string, removePrefs bool, link reparseCheck) error {
	for _, n := range []string{"setup-runtime.log", "launcher.log", "native-v210-integrated-session.log"} {
		if e := removeRegular(root, n, link); e != nil {
			return e
		}
	}
	entries, e := os.ReadDir(root)
	if e != nil {
		return e
	}
	for _, entry := range entries {
		if pythonLogName.MatchString(entry.Name()) && !entry.IsDir() {
			if e = removeRegular(root, entry.Name(), link); e != nil {
				return e
			}
		}
	}
	if e = cleanGeneratedCache(root, "cache-v199", link); e != nil {
		return e
	}
	if e = cleanSessions(root, link); e != nil {
		return e
	}
	if removePrefs {
		for _, n := range []string{"saved-installed.json", "layout-default.txt", "export-preferences.json", "recent-native-v209.json", "native-v213-layout-preferences-experiment.json"} {
			if e = removeRegular(root, n, link); e != nil {
				return e
			}
		}
		p, e := checkedPath(root, "layouts", link)
		if e != nil {
			return e
		}
		files, e := os.ReadDir(p)
		if e != nil && !os.IsNotExist(e) {
			return e
		}
		for _, f := range files {
			if !f.IsDir() && layoutFileName.MatchString(f.Name()) {
				if e = removeRegular(root, "layouts/"+f.Name(), link); e != nil {
					return e
				}
			}
		}
		_ = os.Remove(p)
	}
	return nil
}
func pruneEmptyChildren(root string, link reparseCheck) error {
	for _, name := range []string{"runtime", "dotnet-10", "python-3.14", "python-3.13", "sessions", "cache-v199", "layouts"} {
		p, e := checkedPath(root, name, link)
		if e != nil {
			return e
		}
		if e = pruneEmpty(p, link); e != nil {
			return e
		}
	}
	return nil
}

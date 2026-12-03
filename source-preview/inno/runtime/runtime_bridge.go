// Runtime provisioning only. Inno Setup owns UI, installed files, shortcuts and uninstall registration.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const readyName = ".runtime-ready"
const readyValue = "rpv-inno-1.0.3-ready\n"

func preflight(root string) error {
	if err := checkInstallRoot(root); err != nil {
		return err
	}
	old, err := registeredLocation()
	if err != nil {
		return err
	}
	if old != "" {
		return fmt.Errorf("Uninstall the existing Inno candidate first: %s", old)
	}
	if _, err = os.Lstat(root); !os.IsNotExist(err) {
		return fmt.Errorf("Select a new dedicated installation folder; existing files will not be overwritten: %s", root)
	}
	data, err := dataRoot()
	if err != nil {
		return err
	}
	if _, err = os.Lstat(data); os.IsNotExist(err) {
		return nil
	} else if err != nil {
		return err
	}
	ok, err := dataClaimed(data, winReparse)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("Unrecognized app data; not overwriting %s", data)
	}
	// Only preferences and safe retained session data can be reused after uninstall.
	entries, err := os.ReadDir(data)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		switch entry.Name() {
		case dataOwnerName, "saved-installed.json", "layout-default.txt", "export-preferences.json", "recent-native-v209.json", "native-v213-layout-preferences-experiment.json", "layouts":
			if _, err = checkedPath(data, entry.Name(), winReparse); err != nil {
				return err
			}
		case "sessions":
			// Previous sessions may contain user recordings or other unknown files.
			// Never adopt or overwrite them. New playback uses a new session directory.
			if err = validateRetainedSessions(data, winReparse); err != nil {
				return err
			}
		default:
			return fmt.Errorf("Previous runtime or unrecognized data remains: %s", filepath.Join(data, entry.Name()))
		}
	}
	return nil
}

func manifest(root string, verify bool) (map[string]string, error) {
	p, err := checkedPath(root, "release-manifest.json", winReparse)
	if err != nil {
		return nil, err
	}
	b, err := readSmall(p, 8<<20)
	if err != nil {
		return nil, err
	}
	var m map[string]string
	if err = json.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	if err = validateManifest(m); err != nil {
		return nil, err
	}
	for _, n := range []string{"Offline_RPV_Player.exe", "RPVRuntime.exe", "installed.json", "renderer/cuo.dll", "renderer/MP3Sharp.dll", "ffmpeg/ffmpeg.exe", "app/player.py"} {
		if _, ok := m[n]; !ok {
			return nil, fmt.Errorf("Missing manifest entry: %s", n)
		}
	}
	for n, h := range m {
		if protectedMedia(n) {
			return nil, fmt.Errorf("Unexpected media in manifest: %s", n)
		}
		p, err := checkedPath(root, n, winReparse)
		if err != nil {
			return nil, err
		}
		if verify {
			got, err := fileDigest(p)
			if err != nil || got != h {
				return nil, fmt.Errorf("Package verification failed: %s", n)
			}
		}
	}
	return m, nil
}

func runBridge() error {
	if len(os.Args) != 3 {
		return fmt.Errorf("Expected preflight, prepare, cleanup or cleanup-all and an absolute installation path")
	}
	mode, root := os.Args[1], os.Args[2]
	if mode == "preflight" {
		return preflight(root)
	}
	if mode != "prepare" && mode != "cleanup" && mode != "cleanup-all" {
		return fmt.Errorf("Unknown runtime operation")
	}
	if err := checkInstallRoot(root); err != nil {
		return err
	}
	if !registeredHere(root) {
		return fmt.Errorf("Installation registration does not match")
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if !strings.EqualFold(exe, filepath.Join(root, "RPVRuntime.exe")) {
		return fmt.Errorf("Run the installed runtime helper")
	}
	unlock, err := acquire()
	if err != nil {
		return err
	}
	defer unlock()
	m, err := manifest(root, mode == "prepare")
	if err != nil {
		return err
	}
	data, err := dataRoot()
	if err != nil {
		return err
	}
	if mode == "prepare" {
		if err = prepareRuntime(root, os.Stdout); err != nil {
			return err
		}
		if err = restoreSavedSettings(root); err != nil {
			return err
		}
		p, err := checkedPath(data, readyName, winReparse)
		if err != nil {
			return err
		}
		return writeExclusive(p, []byte(readyValue))
	}
	// Disable launch before touching runtime files. Preserve unknown or changed marker files.
	if ok, err := dataClaimed(data, winReparse); err != nil {
		return err
	} else if ok {
		p, err := checkedPath(data, readyName, winReparse)
		if err != nil {
			return err
		}
		if b, err := readSmall(p, 512); err == nil && string(b) == readyValue {
			if err = os.Remove(p); err != nil {
				return err
			}
		} else if err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	kept, err := removeData(root, mode == "cleanup-all", os.Stdout)
	if err != nil {
		return err
	}
	if err = removeBytecode(root, m, winReparse); err != nil {
		return err
	}
	if err = cleanGeneratedCache(root, "cache", winReparse); err != nil {
		return err
	}
	// Downloaded native DLLs and replaceable LGPL library are not blindly deleted by Inno.
	special := map[string]string{"renderer/MP3Sharp.dll": m["renderer/MP3Sharp.dll"], "renderer/FAudio.dll": "6712e5affbd1ab0c4f819f0711e70c4a5b7ddbaee82b5c051b8a773c20261061", "renderer/FNA3D.dll": "cc4fce4770c36b6f5b4897d883a87b7d30e61734726aa837527f07dc23cd5491", "renderer/SDL3.dll": "eb46fbc3ceaf11a06ea4b9ea63f1783fbe8616018d70feb1711c68e1a6ab2e2e"}
	preserved, err := removePayload(root, special, winReparse)
	if err != nil {
		return err
	}
	for _, p := range append(kept, preserved...) {
		fmt.Println("Retained:", p)
	}
	if len(kept)+len(preserved) > 0 {
		return nil
	}
	return nil
}
func main() {
	if err := runBridge(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

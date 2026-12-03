package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

const pythonOwnerName = ".owned-python-vendor"
const pythonBootstrap = "python-bootstrap.exe"

func ensureDataOwnership(data, root string) error {
	if !registeredHere(root) {
		return fmt.Errorf("Installation is not registered")
	}
	if e := safeRoot(data); e != nil {
		return e
	}
	if e := claimData(data, winReparse); e != nil {
		return e
	}
	for _, tree := range runtimeTrees {
		p, e := checkedPath(data, runtimePendingName(tree), winReparse)
		if e != nil {
			return e
		}
		if _, e = os.Lstat(p); !os.IsNotExist(e) {
			return fmt.Errorf("A previous runtime setup was interrupted. Existing files were not overwritten: %s", p)
		}
	}
	return nil
}

var startedTrees []string

func beginRuntimeTree(data, tree string) error {
	if e := startOwnedTree(data, tree, winReparse); e != nil {
		return e
	}
	startedTrees = append(startedTrees, tree)
	return nil
}
func captureOwnedRuntime(data string) error {
	return capturePendingTrees(data, startedTrees, winReparse)
}
func pythonRegistryKey(version string) string {
	return `Software\Python\PythonCore\` + version + `\InstallPath`
}
func registeredPython(hive syscall.Handle, version string) (string, error) {
	p, e := registryString(hive, pythonRegistryKey(version), "")
	if e == syscall.ERROR_FILE_NOT_FOUND {
		return "", nil
	}
	if e != nil {
		return "", e
	}
	if !filepath.IsAbs(p) {
		return "", fmt.Errorf("Invalid registered Python path")
	}
	return filepath.Clean(p), nil
}
func pythonOwner(data string) (string, error) {
	p, e := checkedPath(data, pythonOwnerName, winReparse)
	if e != nil {
		return "", e
	}
	b, e := readSmall(p, 4096)
	if os.IsNotExist(e) {
		return "", nil
    }
    if e != nil { return "",e }
    for _, pkg := range pythonPackages {
        tree := "python-"+pkg.version
        if strings.EqualFold(string(b),filepath.Join(data,tree)) { return tree,nil }
    }
    return "",fmt.Errorf("Unrecognized Python ownership marker")
}
func checkPythonInstallSlot(version string) error {
	for _, hive := range []syscall.Handle{syscall.HKEY_CURRENT_USER, syscall.HKEY_LOCAL_MACHINE} {
		p, e := registeredPython(hive, version)
		if e != nil {
			return e
		}
		if p != "" {
			return fmt.Errorf("Python %s is already registered at %s; setup will not change it",version,p)
		}
	}
	return nil
}

// Use the vendor's verified bootstrapper to unregister the Python installed by
// this application. Never run uninstall against a different registered target.
func uninstallOwnedPython(data string) error {
	tree, e := pythonOwner(data)
	if e != nil {
		return e
	}
	if tree == "" {
		return nil
	}
	pkgInfo,ok := pythonPackageForTree(tree)
    if !ok {return fmt.Errorf("Unknown private Python version")}
    target := filepath.Join(data, tree)
	user, e := registeredPython(syscall.HKEY_CURRENT_USER, pkgInfo.version)
	if e != nil {
		return e
	}
	if user != "" {
		if !strings.EqualFold(user, target) {
			return fmt.Errorf("Python registration points to another installation; no Python uninstall performed: %s", user)
		}
		machine, e := registeredPython(syscall.HKEY_LOCAL_MACHINE, pkgInfo.version)
		if e != nil {
			return e
		}
		if machine != "" {
			return fmt.Errorf("Another system Python of the same version is registered; refusing to run vendor uninstall")
		}
		exe, e := checkedPath(data, pythonBootstrap, winReparse)
		if e != nil {
			return e
		}
		h, e := fileDigest(exe)
		if e != nil || h != pkgInfo.sha {
			return fmt.Errorf("Private Python uninstall package missing or modified; no Python uninstall performed")
		}
		// A changed interpreter may be a separately updated Python installation.
		inv, e := loadTreeManifest(data, tree, winReparse)
		if e != nil {
			return fmt.Errorf("Cannot verify ownership of installed Python: %w", e)
		}
		interpreter, e := checkedPath(data, tree+"/python.exe", winReparse)
		if e != nil {
			return e
		}
		got, e := fileDigest(interpreter)
		if e != nil || got != inv[tree+"/python.exe"] {
			return fmt.Errorf("Private Python executable changed; refusing vendor uninstall")
		}
		if e = verifyVendorUninstallTree(data, tree, inv, winReparse); e != nil {
			return fmt.Errorf("Private Python contains unrecognized or changed files; vendor uninstall was not run. Review and back up retained files in %s: %w", target, e)
		}
		log, e := checkedPath(data, "python-uninstall.log", winReparse)
		if e != nil {
			return e
		}
		c := hidden(exe, "/uninstall", "/quiet", "/log", log)
		if out, e := c.CombinedOutput(); e != nil {
			return fmt.Errorf("Python uninstall failed: %v %s; see %s", e, out, log)
		}
		user, e = registeredPython(syscall.HKEY_CURRENT_USER, pkgInfo.version)
		if e != nil {
			return e
		}
		if strings.EqualFold(user, target) {
			return fmt.Errorf("Python still registered; retry removal after any required restart")
		}
	}
	return nil
}
func finishPythonRemoval(data string) error {
	tree, e := pythonOwner(data)
	if e != nil {
		return e
	}
	// If any private interpreter files are preserved, retain the recovery metadata.
	for _, pkg := range pythonPackages {
        if _,e = os.Lstat(filepath.Join(data,"python-"+pkg.version)); e==nil {return nil} else if !os.IsNotExist(e) {return e}
    }
	p, e := checkedPath(data, pythonBootstrap, winReparse)
	if e != nil {
		return e
	}
	h, e := fileDigest(p)
	if e == nil && knownPythonBootstrapHash(h) {
		if e = os.Remove(p); e != nil {
			return e
		}
	} else if e != nil && !os.IsNotExist(e) {
		return e
	} else if e == nil {
		return fmt.Errorf("Modified Python bootstrapper preserved at %s", p)
	}
	if tree != "" {
		return removeRegular(data, pythonOwnerName, winReparse)
	}
	return nil
}
func installedSettings(path string) ([]byte, error) {
	b, e := readSmall(path, 1<<20)
	if e != nil {
		return nil, e
	}
	var m map[string]any
	if json.Unmarshal(b, &m) != nil || m["version"] != versionSlot {
		return nil, fmt.Errorf("Unrecognized application settings")
	}
	for _, k := range []string{"asset_dir", "last_folder"} {
		if _, ok := m[k].(string); !ok {
			return nil, fmt.Errorf("Invalid application settings")
		}
	}
	if _, ok := m["start_maximized"].(bool); !ok {
		return nil, fmt.Errorf("Invalid application settings")
	}
	return b, nil
}
func restoreSavedSettings(root string) error {
	data, e := dataRoot()
	if e != nil {
		return e
	}
	ok, e := dataClaimed(data, winReparse)
	if e != nil || !ok {
		return e
	}
	saved, e := checkedPath(data, "saved-installed.json", winReparse)
	if e != nil {
		return e
	}
	b, e := installedSettings(saved)
	if os.IsNotExist(e) {
		return nil
	}
	if e != nil {
		return e
	}
	p, e := checkedPath(root, "installed.json", winReparse)
	if e != nil {
		return e
	}
	return os.WriteFile(p, b, 0600)
}
func cleanupSettings(root, data string, removePrefs bool) error {
	p, e := checkedPath(root, "installed.json", winReparse)
	if e != nil {
		return e
	}
	b, e := installedSettings(p)
	if os.IsNotExist(e) {
		return nil
	}
	if e != nil {
		return nil
	} // preserve unrecognized settings
	if !removePrefs {
		if e = claimData(data, winReparse); e != nil {
			return e
		}
		saved, e := checkedPath(data, "saved-installed.json", winReparse)
		if e != nil {
			return e
		}
		if e = os.WriteFile(saved, b, 0600); e != nil {
			return e
		}
	}
	return os.Remove(p)
}
func removeData(root string, removePrefs bool, output io.Writer) ([]string, error) {
	data, e := dataRoot()
	if e != nil {
		return nil, e
	}
	if _, e = os.Lstat(data); os.IsNotExist(e) {
		if removePrefs {
			return nil, cleanupSettings(root, data, true)
		}
		if e = cleanupSettings(root, data, false); e != nil {
			return nil, e
		}
	} else if e != nil {
		return nil, e
	}
	ok, e := dataClaimed(data, winReparse)
	if e != nil {
		return nil, e
	}
	if !ok {
		return []string{data + " (unrecognized application data)"}, nil
	}
	if e = cleanupSettings(root, data, removePrefs); e != nil {
		return nil, e
	}
	// Python's vendor uninstall must happen before the private interpreter is removed.
	if e = uninstallOwnedPython(data); e != nil {
		return nil, e
	}
	var kept []string
	for _, tree := range runtimeTrees {
		fmt.Fprintln(output, "Removing private "+tree+" files...")
		items, e := removeOwnedTree(data, tree, winReparse)
		if e != nil {
			return kept, e
		}
		kept = append(kept, items...)
	}
	if e = finishPythonRemoval(data); e != nil {
		return kept, e
	}
	if e = cleanupGeneratedData(data, removePrefs, winReparse); e != nil {
		return kept, e
	}
	// Keep marker only if settings/unknown files remain; never remove another version.
	if e = pruneEmptyChildren(data, winReparse); e != nil {
		return kept, e
	}
	entries, e := os.ReadDir(data)
	if e != nil {
		return kept, e
	}
	if len(entries) == 1 && entries[0].Name() == dataOwnerName {
		if e = removeRegular(data, dataOwnerName, winReparse); e != nil {
			return kept, e
		}
		if e = os.Remove(data); e != nil {
			return kept, e
		}
		_ = os.Remove(filepath.Dir(data))
	} else if len(entries) > 0 {
		kept = append(kept, data)
	}
	return kept, nil
}

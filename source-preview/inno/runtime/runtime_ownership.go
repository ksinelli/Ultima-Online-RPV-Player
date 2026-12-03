package main

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Data directory is exclusively claimed by this version. Unknown directories
// and files (including recordings and exports) are never adopted on uninstall.
const dataOwner = "rpv-1.0.3-owned-data-v1\n"
const dataOwnerName = ".rpv-data-owner"

var runtimeTrees = []string{"runtime", "dotnet-10", "python-3.14", "python-3.13"}

type reparseCheck func(string, os.FileInfo) bool

func readSmall(path string, max int64) ([]byte, error) {
	f, e := os.Open(path)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil {
		return nil, e
	}
	if !st.Mode().IsRegular() || st.Size() > max {
		return nil, fmt.Errorf("Unexpected file: %s", path)
	}
	b, e := io.ReadAll(io.LimitReader(f, max+1))
	if e == nil && int64(len(b)) > max {
		return nil, fmt.Errorf("File too large: %s", path)
	}
	return b, e
}
func writeExclusive(path string, b []byte) error {
	f, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	_, e = f.Write(b)
	ce := f.Close()
	if e == nil {
		e = ce
	}
	if e != nil {
		_ = os.Remove(path)
	}
	return e
}
func dataClaimed(root string, link reparseCheck) (bool, error) {
	p, e := checkedPath(root, dataOwnerName, link)
	if e != nil {
		return false, e
	}
	b, e := readSmall(p, 512)
	if os.IsNotExist(e) {
		return false, nil
	}
	if e != nil {
		return false, e
	}
	return string(b) == dataOwner, nil
}
func claimData(root string, link reparseCheck) error {
	if ok, e := dataClaimed(root, link); e != nil {
		return e
	} else if ok {
		return nil
	}
	if _, e := os.Lstat(root); !os.IsNotExist(e) {
		if e != nil {
			return e
		}
		return fmt.Errorf("Existing unrecognized application data: %s (not overwritten)", root)
	}
	if e := os.MkdirAll(filepath.Dir(root), 0700); e != nil {
		return e
	}
	if e := os.Mkdir(root, 0700); e != nil {
		return e
	}
	if e := writeExclusive(filepath.Join(root, dataOwnerName), []byte(dataOwner)); e != nil {
		_ = os.Remove(root)
		return e
	}
	return nil
}
func runtimeManifestName(tree string) string { return ".owned-" + tree + ".json" }
func runtimePendingName(tree string) string  { return ".pending-" + tree }
func isRuntimeTree(tree string) bool {
	for _, v := range runtimeTrees {
		if v == tree {
			return true
		}
	}
	return false
}
func protectedMedia(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".rpv", ".mp4", ".mkv", ".avi", ".mov", ".flv", ".wmv", ".webm", ".mpg", ".mpeg", ".m4v", ".uop", ".mul", ".idx":
		return true
	}
	return false
}
func loadTreeManifest(root, tree string, link reparseCheck) (map[string]string, error) {
	if !isRuntimeTree(tree) {
		return nil, fmt.Errorf("Unknown runtime tree")
	}
	p, e := checkedPath(root, runtimeManifestName(tree), link)
	if e != nil {
		return nil, e
	}
	b, e := readSmall(p, 8<<20)
	if e != nil {
		return nil, e
	}
	var m map[string]string
	if e = json.Unmarshal(b, &m); e != nil {
		return nil, e
	}
	if e = validateManifest(m); e != nil {
		return nil, e
	}
	for n := range m {
		if !strings.HasPrefix(n, tree+"/") || protectedMedia(n) {
			return nil, fmt.Errorf("Unexpected runtime manifest entry: %s", n)
		}
	}
	return m, nil
}

// Walk one named private tree, without following any link or junction.
func inventoryTree(root, tree string, link reparseCheck) (map[string]string, error) {
	if !isRuntimeTree(tree) {
		return nil, fmt.Errorf("Unknown runtime tree")
	}
	p, e := checkedPath(root, tree, link)
	if e != nil {
		return nil, e
	}
	st, e := os.Lstat(p)
	if os.IsNotExist(e) {
		return map[string]string{}, nil
	}
	if e != nil {
		return nil, e
	}
	if !st.IsDir() {
		return nil, fmt.Errorf("Invalid runtime directory: %s", p)
	}
	m := map[string]string{}
	e = filepath.WalkDir(p, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		s, err := d.Info()
		if err != nil {
			return err
		}
		if link(path, s) {
			return fmt.Errorf("Linked runtime path: %s", path)
		}
		if d.IsDir() {
			return nil
		}
		if !s.Mode().IsRegular() {
			return fmt.Errorf("Unexpected runtime file: %s", path)
		}
		n, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		n = filepath.ToSlash(n)
		if !valid(n) || protectedMedia(n) {
			return fmt.Errorf("Unrecognized file in private runtime: %s", path)
		}
		h, err := fileDigest(path)
		if err != nil {
			return err
		}
		m[n] = h
		if len(m) > 50000 {
			return fmt.Errorf("Too many runtime files")
		}
		return nil
	})
	return m, e
}

var pycName = regexp.MustCompile(`^(.+)\.cpython-[0-9]+(?:\.opt-[0-9]+)?\.pyc$`)

func knownBytecode(name string, manifest map[string]string) bool {
	n := filepath.ToSlash(name)
	parts := strings.Split(n, "/")
	if len(parts) < 2 || parts[len(parts)-2] != "__pycache__" {
		return false
	}
	match := pycName.FindStringSubmatch(parts[len(parts)-1])
	if match == nil {
		return false
	}
	src := strings.Join(append(parts[:len(parts)-2], match[1]+".py"), "/")
	_, ok := manifest[src]
	return ok
}

// Before invoking a vendor uninstaller, refuse unknown or changed files in the
// private interpreter tree. Unlike removePayload, the vendor controls deletion;
// do not assume that it will preserve files it did not install.
func verifyVendorUninstallTree(root, tree string, recorded map[string]string, link reparseCheck) error {
	if tree != "python-3.14" && tree != "python-3.13" {
		return fmt.Errorf("Unexpected vendor uninstall tree: %s", tree)
	}
	current, e := inventoryTree(root, tree, link)
	if e != nil {
		return e
	}
	for n, h := range current {
		if recorded[n] == h {
			continue
		}
		if knownBytecode(n, recorded) {
			continue
		}
		return fmt.Errorf("Unknown or changed file in private Python: %s", n)
	}
	return nil
}

func startOwnedTree(root, tree string, link reparseCheck) error {
	if !isRuntimeTree(tree) {
		return fmt.Errorf("Unknown runtime tree")
	}
	ok, e := dataClaimed(root, link)
	if e != nil {
		return e
	}
	if !ok {
		return fmt.Errorf("Unrecognized application data")
	}
	pending, e := checkedPath(root, runtimePendingName(tree), link)
	if e != nil {
		return e
	}
	if _, e = os.Lstat(pending); !os.IsNotExist(e) {
		return fmt.Errorf("Interrupted runtime setup for %s; uninstall or inspect the retained files before retrying", tree)
	}
	p, e := checkedPath(root, tree, link)
	if e != nil {
		return e
	}
	if _, e = os.Lstat(p); e == nil {
		previous, e := loadTreeManifest(root, tree, link)
		if e != nil {
			return fmt.Errorf("Unrecognized existing runtime %s: %w", tree, e)
		}
		current, e := inventoryTree(root, tree, link)
		if e != nil {
			return e
		}
		for n, h := range current {
			if previous[n] != h && !knownBytecode(n, previous) {
				return fmt.Errorf("Unexpected modified or unknown file in private runtime: %s", n)
			}
		}
	} else if !os.IsNotExist(e) {
		return e
	}
	return writeExclusive(pending, []byte(dataOwner))
}
func capturePendingTrees(root string, trees []string, link reparseCheck) error {
	for _, tree := range trees {
		if !isRuntimeTree(tree) {
			return fmt.Errorf("Unknown runtime tree")
		}
		pending, e := checkedPath(root, runtimePendingName(tree), link)
		if e != nil {
			return e
		}
		b, e := readSmall(pending, 512)
		if os.IsNotExist(e) {
			continue
		}
		if e != nil {
			return e
		}
		if string(b) != dataOwner {
			return fmt.Errorf("Unrecognized runtime ownership marker")
		}
		m, e := inventoryTree(root, tree, link)
		if e != nil {
			return e
		}
		p, e := checkedPath(root, runtimeManifestName(tree), link)
		if e != nil {
			return e
		}
		if len(m) > 0 {
			if e = validateManifest(m); e != nil {
				return e
			}
			b, e = json.Marshal(m)
			if e != nil {
				return e
			}
			tmp, e := os.CreateTemp(root, ".runtime-inventory-")
			if e != nil {
				return e
			}
			_, we := tmp.Write(b)
			ce := tmp.Close()
			if we != nil || ce != nil {
				_ = os.Remove(tmp.Name())
				return fmt.Errorf("Could not record runtime ownership")
			}
			if e = os.Rename(tmp.Name(), p); e != nil {
				_ = os.Remove(tmp.Name())
				return e
			}
		} else {
			if e = os.Remove(p); e != nil && !os.IsNotExist(e) {
				return e
			}
		}
		if e = os.Remove(pending); e != nil {
			return e
		}
	}
	return nil
}

// Remove only generated bytecode with a corresponding known source file, even if
// its timestamp/hash changed. Every other unknown/modified file is preserved.
func removeBytecode(root string, manifest map[string]string, link reparseCheck) error {
	dirs := map[string]bool{}
	for n := range manifest {
		if strings.HasSuffix(n, ".py") {
			d := filepath.ToSlash(filepath.Join(filepath.Dir(n), "__pycache__"))
			dirs[d] = true
		}
	}
	for d := range dirs {
		p, e := checkedPath(root, d, link)
		if e != nil {
			return e
		}
		entries, e := os.ReadDir(p)
		if os.IsNotExist(e) {
			continue
		}
		if e != nil {
			return e
		}
		for _, f := range entries {
			n := d + "/" + f.Name()
			if !knownBytecode(n, manifest) {
				continue
			}
			q, e := checkedPath(root, n, link)
			if e != nil {
				return e
			}
			st, e := os.Lstat(q)
			if e != nil {
				return e
			}
			if st.Mode().IsRegular() {
				if e = os.Remove(q); e != nil {
					return e
				}
			}
		}
		_ = os.Remove(p)
	}
	return nil
}
func pruneEmpty(root string, link reparseCheck) error {
	st, e := os.Lstat(root)
	if os.IsNotExist(e) {
		return nil
	}
	if e != nil {
		return e
	}
	if !st.IsDir() || link(root, st) {
		return fmt.Errorf("Unsafe directory: %s", root)
	}
	dirs := []string{}
	e = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		s, e := d.Info()
		if e != nil {
			return e
		}
		if link(path, s) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			dirs = append(dirs, path)
		}
		return nil
	})
	if e != nil {
		return e
	}
	for i := len(dirs) - 1; i >= 0; i-- {
		st, e := os.Lstat(dirs[i])
		if e == nil && st.IsDir() && !link(dirs[i], st) {
			_ = os.Remove(dirs[i])
		}
	}
	return nil
}
func removeOwnedTree(root, tree string, link reparseCheck) ([]string, error) {
	m, e := loadTreeManifest(root, tree, link)
	if os.IsNotExist(e) {
		p, err := checkedPath(root, tree, link)
		if err != nil {
			return nil, err
		}
		if _, err = os.Lstat(p); os.IsNotExist(err) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		return []string{tree + " (unrecognized runtime)"}, nil
	}
	if e != nil {
		return nil, e
	}
	if e = removeBytecode(root, m, link); e != nil {
		return nil, e
	}
	preserved, e := removePayload(root, m, link)
	if e != nil {
		return preserved, e
	}
	p, e := checkedPath(root, tree, link)
	if e != nil {
		return preserved, e
	}
	if e = pruneEmpty(p, link); e != nil {
		return preserved, e
	}
	if _, e = os.Lstat(p); e == nil {
		preserved = append(preserved, tree+" (contains retained files)")
		return preserved, nil
	} else if !os.IsNotExist(e) {
		return preserved, e
	}
	// No remaining tree: remove its inventory, but only after successful cleanup.
	p, e = checkedPath(root, runtimeManifestName(tree), link)
	if e != nil {
		return preserved, e
	}
	if e = os.Remove(p); e != nil && !os.IsNotExist(e) {
		return preserved, e
	}
	return preserved, nil
}
func removeRegular(root, name string, link reparseCheck) error {
	if protectedMedia(name) {
		return fmt.Errorf("Refusing media removal: %s", name)
	}
	p, e := checkedPath(root, name, link)
	if e != nil {
		return e
	}
	s, e := os.Lstat(p)
	if os.IsNotExist(e) {
		return nil
	}
	if e != nil {
		return e
	}
	if !s.Mode().IsRegular() {
		return fmt.Errorf("Unexpected file: %s", p)
	}
	return os.Remove(p)
}

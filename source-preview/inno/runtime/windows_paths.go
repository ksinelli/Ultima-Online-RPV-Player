package main

import (
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

const versionSlot = "1.0.3"
const regKey = `HKCU\Software\OfflineRPVPlayer\Inno-1.0.3`

func systemExe(name string) string { return filepath.Join(os.Getenv("SystemRoot"), "System32", name) }
func hidden(exe string, args ...string) *exec.Cmd {
	c := exec.Command(exe, args...)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return c
}
func winReparse(p string, st os.FileInfo) bool {
	u, e := syscall.UTF16PtrFromString(p)
	if e != nil {
		return true
	}
	a, e := syscall.GetFileAttributes(u)
	return e != nil || a&0x400 != 0 || st.Mode()&os.ModeSymlink != 0
}

// Validate every existing ancestor; refuse UNC, device and linked paths.
func safeRoot(dest string) error {
	if !filepath.IsAbs(dest) || filepath.Clean(dest) != dest || strings.HasPrefix(dest, `\\`) || len(filepath.VolumeName(dest)) != 2 || filepath.Dir(dest) == dest {
		return fmt.Errorf("Choose a dedicated directory on a local drive")
	}
	if !valid(filepath.ToSlash(dest[len(filepath.VolumeName(dest))+1:])) {
		return fmt.Errorf("Unsafe local directory name")
	}
	for p := dest; ; p = filepath.Dir(p) {
		st, e := os.Lstat(p)
		if e == nil && (!st.IsDir() || winReparse(p, st)) {
			return fmt.Errorf("Unsafe installation path: %s", p)
		}
		if e != nil && !os.IsNotExist(e) {
			return e
		}
		if filepath.Dir(p) == p {
			break
		}
	}
	return nil
}
func dataRoot() (string, error) {
	local := os.Getenv("LOCALAPPDATA")
	if !filepath.IsAbs(local) {
		return "", fmt.Errorf("LOCALAPPDATA unavailable")
	}
	p := filepath.Join(local, "Offline RPV Player", "release-1.0.3-data")
	return p, safeRoot(p)
}

// The wizard selects a dedicated new directory. Never overlap shared data.
func checkInstallRoot(dest string) error {
	if e := safeRoot(dest); e != nil {
		return e
	}
	d, e := dataRoot()
	if e != nil {
		return e
	}
	if pathWithin(dest, d) || pathWithin(d, dest) {
		return fmt.Errorf("Program and data directories must be separate")
	}
	return nil
}
func pathWithin(child, parent string) bool {
	r, e := filepath.Rel(strings.ToLower(parent), strings.ToLower(child))
	return e == nil && r != ".." && !strings.HasPrefix(r, ".."+string(filepath.Separator))
}

func registryString(hive syscall.Handle, keyPath, value string) (string, error) {
	key, e := syscall.UTF16PtrFromString(keyPath)
	if e != nil {
		return "", e
	}
	var h syscall.Handle
	if e = syscall.RegOpenKeyEx(hive, key, 0, syscall.KEY_QUERY_VALUE, &h); e != nil {
		return "", e
	}
	defer syscall.RegCloseKey(h)
	name, e := syscall.UTF16PtrFromString(value)
	if e != nil {
		return "", e
	}
	var size, typ uint32
	if e = syscall.RegQueryValueEx(h, name, nil, &typ, nil, &size); e != nil {
		return "", e
	}
	if typ != syscall.REG_SZ || size < 2 || size > 65536 || size%2 != 0 {
		return "", fmt.Errorf("Invalid registry string")
	}
	b := make([]byte, size)
	if e = syscall.RegQueryValueEx(h, name, nil, &typ, &b[0], &size); e != nil {
		return "", e
	}
	if typ != syscall.REG_SZ || size%2 != 0 || int(size) > len(b) {
		return "", fmt.Errorf("Invalid registry string")
	}
	chars := make([]uint16, size/2)
	for i := range chars {
		chars[i] = binary.LittleEndian.Uint16(b[i*2:])
	}
	return syscall.UTF16ToString(chars), nil
}
func registeredLocation() (string, error) {
	v, e := registryString(syscall.HKEY_CURRENT_USER, strings.TrimPrefix(regKey, `HKCU\`), "InstallLocation")
	if e == syscall.ERROR_FILE_NOT_FOUND {
		return "", nil
	}
	return v, e
}
func registeredHere(dest string) bool {
	v, e := registeredLocation()
	return e == nil && v != "" && strings.EqualFold(v, dest)
}

// A named mutex is held for the lifetime of the player launcher or removal.
func acquire() (func(), error) {
	n, _ := syscall.UTF16PtrFromString(`Local\OfflineRPVPlayer-1.0.3-active`)
	h, _, e := syscall.NewLazyDLL("kernel32.dll").NewProc("CreateMutexW").Call(0, 0, uintptr(unsafe.Pointer(n)))
	if h == 0 {
		return nil, e
	}
	if e == syscall.Errno(183) {
		syscall.CloseHandle(syscall.Handle(h))
		return nil, fmt.Errorf("Another Offline RPV Player 1.0.3 setup, player, or uninstall is already running. Close it and any export before continuing.")
	}
	return func() { syscall.CloseHandle(syscall.Handle(h)) }, nil
}

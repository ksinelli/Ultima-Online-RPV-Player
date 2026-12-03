package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"unsafe"
)

func alert(s string) {
	m, _ := syscall.UTF16PtrFromString(s)
	t, _ := syscall.UTF16PtrFromString("Offline RPV Player")
	syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)), 0x10)
}
func run() error {
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	root := filepath.Dir(exe)
	unlock, e := acquire()
	if e != nil {
		return e
	}
	defer unlock()
	src := filepath.Join(root, "replay")
	local := os.Getenv("LOCALAPPDATA")
	if local == "" {
		return fmt.Errorf("LOCALAPPDATA unavailable")
	}
	data := filepath.Join(local, "Offline RPV Player", "release-1.0.3-data")
	if !registeredHere(root) {
		return fmt.Errorf("Run Offline RPV Player Setup; installation is not registered")
	}
	if e = checkInstallRoot(root); e != nil {
		return e
	}
	if e = safeRoot(data); e != nil {
		return e
	}
	ready, e := checkedPath(data, ".runtime-ready", winReparse)
	if e != nil {
		return e
	}
	if b, e := os.ReadFile(ready); e != nil || string(b) != "rpv-inno-1.0.3-ready\n" {
		return fmt.Errorf("Runtime setup is incomplete. Uninstall and reinstall Offline RPV Player.")
	}
	log, e := os.OpenFile(filepath.Join(data, "launcher.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	defer log.Close()
	for _, p := range []string{"renderer/FAudio.dll", "renderer/FNA3D.dll", "renderer/SDL3.dll", "renderer/cuo.dll", "ffmpeg/ffmpeg.exe", "app/player.py", "replay/native_trial_v168.py"} {
		if st, e := os.Stat(filepath.Join(root, filepath.FromSlash(p))); e != nil || st.IsDir() {
			return fmt.Errorf("Incomplete installation: %s. Run Offline RPV Player Setup again", p)
		}
	}
	python := filepath.Join(data, "runtime", "Scripts", "python.exe")
	if st, err := os.Stat(python); err != nil || st.IsDir() {
		return fmt.Errorf("Run Offline RPV Player Setup again (installed at %s)", root)
	}
	cmd := exec.Command(python, "-I", "-B", filepath.Join(src, "native_trial_v168.py"), root, filepath.Join(src, "native_source_patch_v167.py"), filepath.Join(src, "OfflineNativePacketsV164.cs"), filepath.Join(src, "native_packet_tape_v164.py"))
	cmd.Dir = root
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	cmd.Stdout = log
	cmd.Stderr = log
	if e = cmd.Run(); e != nil {
		return fmt.Errorf("Player failed: %v\nLog: %s", e, log.Name())
	}
	return nil
}
func main() {
	if e := run(); e != nil {
		alert(e.Error())
		os.Exit(1)
	}
}

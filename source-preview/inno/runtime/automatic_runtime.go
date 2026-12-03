package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

type pythonCommand struct {
	exe    string
	prefix []string
}

func (p pythonCommand) command(root string, args ...string) *exec.Cmd {
	c := hidden(p.exe, append(append([]string{}, p.prefix...), args...)...)
	c.Dir = root
	for _, v := range os.Environ() {
		k := strings.ToUpper(strings.SplitN(v, "=", 2)[0])
		if k != "PYLAUNCHER_ALLOW_INSTALL" && k != "PYLAUNCHER_ALWAYS_INSTALL" && k != "PYTHON_MANAGER_AUTOMATIC_INSTALL" {
			c.Env = append(c.Env, v)
		}
	}
	c.Env = append(c.Env, "PYLAUNCHER_ALLOW_INSTALL=", "PYLAUNCHER_ALWAYS_INSTALL=", "PYTHON_MANAGER_AUTOMATIC_INSTALL=false")
	return c
}
func probePython(p pythonCommand, root string) bool {
	out, err := p.command(root, "-I", filepath.Join(root, "provision_runtime.py"), "--probe").Output()
	switch strings.TrimSpace(string(out)) {
	case "runtime-requirements-3.13.txt", "runtime-requirements-3.14.txt", "runtime-requirements-3.15.txt":
		return err == nil
	}
	return false
}
func discoverPython(root, venv string) (pythonCommand, error) {
	p := pythonCommand{venv, nil}
	if probePython(p, root) {
		return p, nil
	}
	data := filepath.Dir(filepath.Dir(filepath.Dir(venv)))
	for _, pkg := range pythonPackages {
        p = pythonCommand{filepath.Join(data, "python-"+pkg.version, "python.exe"), nil}
        if probePython(p,root) {return p,nil}
    }
	for _, hive := range []syscall.Handle{syscall.HKEY_CURRENT_USER, syscall.HKEY_LOCAL_MACHINE} {
		for _, v := range []string{"3.15", "3.14", "3.13"} {
			path, e := registryString(hive, pythonRegistryKey(v), "")
			if e == nil && filepath.IsAbs(path) {
				p = pythonCommand{filepath.Join(path, "python.exe"), nil}
				if probePython(p, root) {
					return p, nil
				}
			}
		}
	}
	if py, e := exec.LookPath("py.exe"); e == nil {
		list, e := (pythonCommand{py, nil}).command(root, "-0p").Output()
		if e == nil {
			for _, v := range []string{"3.15", "3.14", "3.13"} {
				if strings.Contains(string(list), v) {
					p = pythonCommand{py, []string{"-" + v}}
					if probePython(p, root) {
						return p, nil
					}
				}
			}
		}
	}
	for _, base := range []string{filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "Python"), os.Getenv("ProgramW6432"), os.Getenv("ProgramFiles")} {
		if !filepath.IsAbs(base) {
			continue
		}
		for _, ver := range []string{"315", "314", "313"} {
			p = pythonCommand{filepath.Join(base, "Python"+ver, "python.exe"), nil}
			if probePython(p, root) {
				return p, nil
			}
		}
	}
	if out, e := hidden(systemExe("where.exe"), "python.exe").Output(); e == nil {
		for _, path := range strings.Split(string(out), "\n") {
			path = strings.TrimSpace(path)
			if filepath.IsAbs(path) && !strings.Contains(strings.ToLower(path), `\windowsapps\`) {
				p = pythonCommand{path, nil}
				if probePython(p, root) {
					return p, nil
				}
			}
		}
	}
	return pythonCommand{}, fmt.Errorf("No compatible standard x64 Python 3.13, 3.14 or 3.15 was found.")
}
func runtimeReady(root, venv string) bool {
	p := pythonCommand{venv, nil}
	if !probePython(p, root) {
		return false
	}
	if p.command(root, "-I", "-c", "import tkinter,numpy,PIL; assert numpy.__version__=='2.5.5' and PIL.__version__=='13.0.0'").Run() != nil {
		return false
	}
	b, e := os.ReadFile(filepath.Join(root, "native-dependencies.json"))
	if e != nil {
		return false
	}
	var m map[string]struct {
		SHA string `json:"sha256"`
	}
	if json.Unmarshal(b, &m) != nil || len(m) != 3 {
		return false
	}
	for _, n := range []string{"FAudio.dll", "FNA3D.dll", "SDL3.dll"} {
		p, e := checkedPath(root, "renderer/"+n, winReparse)
		if e != nil {
			return false
		}
		h, e := fileDigest(p)
		if e != nil || h != m[n].SHA {
			return false
		}
	}
	return true
}
func prepareRuntime(root string, progress io.Writer) (result error) {
	data, e := dataRoot()
	if e != nil {
		return e
	}
	if e = ensureDataOwnership(data, root); e != nil {
		return e
	}
	venv := filepath.Join(data, "runtime", "Scripts", "python.exe")
	logPath, e := checkedPath(data, "setup-runtime.log", winReparse)
	if e != nil {
		return e
	}
	log, e := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
	if e != nil {
		return e
	}
	defer log.Close()
	output := io.MultiWriter(progress, log)
    defer func() { if result != nil { fmt.Fprintf(output,"ERROR: %v\n",result) } }()
	// Snapshot only newly created dependency trees; never enroll unknown files added later.
	defer func() {
		fmt.Fprintln(output, "Recording installed dependency ownership...")
		if err := captureOwnedRuntime(data); err != nil && result == nil {
			result = err
		}
	}()
	fmt.Fprintln(output, "Checking required runtimes...")
	pythonReady := runtimeReady(root, venv)
	netReady := dotnetReady(filepath.Join(data, "dotnet-10", "dotnet.exe")) || dotnetReady(systemDotnet())
	if !netReady {
		if e = beginRuntimeTree(data, "dotnet-10"); e != nil {
			return e
		}
		if e = ensureDotnet(data, output); e != nil {
			return fmt.Errorf(".NET setup failed: %w; details: %s", e, log.Name())
		}
	}
	if !pythonReady {
		p, e := discoverPython(root, venv)
		if e != nil {
			if p, e = installPython(root, data, output); e != nil {
				return fmt.Errorf("Python setup failed: %w; details: %s", e, log.Name())
			}
		}
		if e = beginRuntimeTree(data, "runtime"); e != nil {
			return e
		}
		fmt.Fprintln(output, "Preparing Python packages and native libraries...")
		c := p.command(root, "-I", "-B", filepath.Join(root, "provision_runtime.py"))
		c.Stdout = output
		c.Stderr = output
		if e = c.Run(); e != nil {
			return fmt.Errorf("Runtime preparation failed: %v; details: %s", e, log.Name())
		}
		if !runtimeReady(root, venv) {
			return fmt.Errorf("Runtime verification failed. Details: %s", log.Name())
		}
	}
	if !(dotnetReady(filepath.Join(data, "dotnet-10", "dotnet.exe")) || dotnetReady(systemDotnet())) {
		return fmt.Errorf(".NET runtime verification failed")
	}
	fmt.Fprintln(output, "All required dependencies are ready.")
	return nil
}

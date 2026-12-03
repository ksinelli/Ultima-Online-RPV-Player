package main

import (
	"debug/pe"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

func x64PE(path string) bool {
	f, e := pe.Open(path)
	if e != nil {
		return false
	}
	defer f.Close()
	return f.Machine == pe.IMAGE_FILE_MACHINE_AMD64
}
func dotnetReady(path string) bool {
	if !x64PE(path) {
		return false
	}
	c := hidden(path, "--list-runtimes")
	c.Dir = filepath.Dir(path)
	for _, v := range os.Environ() {
		k := strings.ToUpper(strings.SplitN(v, "=", 2)[0])
		if !strings.HasPrefix(k, "DOTNET_") && !strings.HasPrefix(k, "CORECLR_") {
			c.Env = append(c.Env, v)
		}
	}
	c.Env = append(c.Env, "DOTNET_ROOT="+filepath.Dir(path), "DOTNET_CLI_TELEMETRY_OPTOUT=1", "DOTNET_MULTILEVEL_LOOKUP=0")
	out, e := c.Output()
	if e != nil {
		return false
	}
	for _, l := range strings.Split(string(out), "\n") {
		if strings.HasPrefix(l, "Microsoft.NETCore.App 10.") {
			return true
		}
	}
	return false
}
func systemDotnet() string {
	p := os.Getenv("ProgramW6432")
	if p == "" {
		p = os.Getenv("ProgramFiles")
	}
	if !filepath.IsAbs(p) {
		return ""
	}
	return filepath.Join(p, "dotnet", "dotnet.exe")
}
func ensureDotnet(data string, output io.Writer) error {
	target, e := checkedPath(data, "dotnet-10", winReparse)
	if e != nil {
		return e
	}
	if dotnetReady(filepath.Join(target, "dotnet.exe")) || dotnetReady(systemDotnet()) {
		fmt.Fprintln(output, "Compatible .NET 10 Runtime found.")
		return nil
	}
	if _, e = os.Lstat(target); !os.IsNotExist(e) {
		return fmt.Errorf("Existing private .NET runtime is invalid; not overwriting %s", target)
	}
	fmt.Fprintln(output, "Downloading Microsoft .NET 10.0.15 x64 Runtime (no SDK)...")
	temp, e := os.MkdirTemp(data, "dotnet-download-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(temp)
	pkg := filepath.Join(temp, "dotnet.zip")
	if e = checkedDownload(vendorClient(), dotnetURL, pkg, dotnetSHA, downloadLimit); e != nil {
		return e
	}
	stage := filepath.Join(temp, "runtime")
	if e = os.Mkdir(stage, 0700); e != nil {
		return e
	}
	if e = extractRuntime(pkg, stage); e != nil {
		return e
	}
	if !dotnetReady(filepath.Join(stage, "dotnet.exe")) {
		return fmt.Errorf("Downloaded .NET runtime failed verification")
	}
	if _, e = os.Lstat(target); !os.IsNotExist(e) {
		return fmt.Errorf("Private runtime destination appeared")
	}
	if e = os.Rename(stage, target); e != nil {
		return e
	}
	fmt.Fprintln(output, ".NET runtime ready.")
	return nil
}
func installPython(root, data string, output io.Writer) (pythonCommand, error) {
	var empty pythonCommand
	pkgInfo, e := selectPythonPackage(checkPythonInstallSlot)
    if e != nil { return empty,e }
    tree := "python-"+pkgInfo.version
    fmt.Fprintf(output,"Selected private Python %s; occupied registrations left unchanged.\n",pkgInfo.release)
    target, e := checkedPath(data, tree, winReparse)
	if e != nil {
		return empty, e
	}
	p := pythonCommand{filepath.Join(target, "python.exe"), nil}
	if probePython(p, root) {
		return p, nil
	}
	if _, e = os.Lstat(target); !os.IsNotExist(e) {
		return empty, fmt.Errorf("Existing private Python is invalid; not overwriting %s", target)
	}
	if e = checkPythonInstallSlot(pkgInfo.version); e != nil {
		return empty, e
	}
	if e = beginRuntimeTree(data, tree); e != nil {
		return empty, e
	}
	pkg, e := checkedPath(data, pythonBootstrap, winReparse)
	if e != nil {
		return empty, e
	}
	if _, e = os.Lstat(pkg); os.IsNotExist(e) {
		fmt.Fprintf(output, "Downloading Python %s x64 from python.org...\n",pkgInfo.release)
		if e = checkedDownload(vendorClient(), pkgInfo.url, pkg, pkgInfo.sha, downloadLimit); e != nil {
			return empty, e
		}
	} else if e != nil {
		return empty, e
	} else {
		h, e := fileDigest(pkg)
		if e != nil || h != pkgInfo.sha {
			return empty, fmt.Errorf("Unrecognized cached Python installer")
		}
	}
	if e = checkPythonInstallSlot(pkgInfo.version); e != nil {
		return empty, e
	}
	owner, e := checkedPath(data, pythonOwnerName, winReparse)
	if e != nil {
		return empty, e
	}
	if e = writeExclusive(owner, []byte(target)); e != nil {
		return empty, e
	}
	fmt.Fprintln(output, "Installing per-user Python with Tcl/Tk and pip (no PATH changes)...")
	c := hidden(pkg, "/quiet", "InstallAllUsers=0", "TargetDir="+target, "PrependPath=0", "AppendPath=0", "Include_launcher=0", "InstallLauncherAllUsers=0", "Include_test=0", "Include_doc=0", "Include_tcltk=1", "Include_pip=1", "Include_dev=0", "Include_symbols=0", "Include_debug=0", "Shortcuts=0", "AssociateFiles=0", "/log", filepath.Join(data, "python-install.log"))
	c.Stdout = output
	c.Stderr = output
	if e = c.Run(); e != nil && !probePython(p, root) {
		return empty, fmt.Errorf("Python installation failed: %w; see python-install.log", e)
	}
	if !probePython(p, root) {
		return empty, fmt.Errorf("Python installation did not produce a compatible interpreter at %s", target)
	}
	registered, e := registeredPython(syscall.HKEY_CURRENT_USER, pkgInfo.version)
	if e != nil || !strings.EqualFold(registered, target) {
		return empty, fmt.Errorf("Python installed but its registration could not be verified at %s", target)
	}
	fmt.Fprintln(output, "Python ready.")
	return p, nil
}

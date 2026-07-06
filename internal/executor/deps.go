// Package executor provides code execution and dependency management.
package executor

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
)

// DepsReport describes what dependencies are missing and what needs to happen.
type DepsReport struct {
	AllOK         bool     `json:"all_ok"`
	PipMissing    []string `json:"pip_missing"`
	SystemMissing []string `json:"system_missing"`
	BinaryMissing []string `json:"binary_missing"`
	Details       string   `json:"details"`
	// ModuleDir is the absolute path to the directory containing gointerpreter_screenshot.py
	ModuleDir string `json:"-"`
}

// InstallResult describes the outcome of an installation attempt.
type InstallResult struct {
	Success         bool     `json:"success"`
	InstalledPip    []string `json:"installed_pip"`
	InstalledSystem []string `json:"installed_system"`
	Errors          []string `json:"errors"`
}

// CheckScreenshotDeps runs the Python dependency check and returns what's missing.
// moduleDir is the directory containing gointerpreter_screenshot.py.
func CheckScreenshotDeps(moduleDir string) (*DepsReport, error) {
	checkCode := `
import sys, json
sys.path.insert(0, __MODULE_DIR__)
from gointerpreter_screenshot import check_dependencies
print(json.dumps(check_dependencies()))
`
	checkCode = strings.ReplaceAll(checkCode, "__MODULE_DIR__", escapePath(moduleDir))

	cmd := exec.Command("python3", "-c", checkCode)
	output, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return nil, fmt.Errorf("dep check python error: %s", string(exitErr.Stderr))
		}
		return nil, fmt.Errorf("dep check failed: %w", err)
	}

	var report DepsReport
	if err := json.Unmarshal(output, &report); err != nil {
		return nil, fmt.Errorf("parsing dep check output: %w (output: %s)", err, string(output))
	}

	report.ModuleDir = moduleDir
	return &report, nil
}

// InstallScreenshotDeps installs the missing dependencies using pip and apt.
// It asks the user for permission via askPermission (return true = approved).
func InstallScreenshotDeps(report *DepsReport, askPermission func(msg string) bool) *InstallResult {
	res := &InstallResult{
		Success: true,
	}

	// --- 1. System packages via apt ---
	if len(report.SystemMissing) > 0 {
		pkgList := uniqueStrings(report.SystemMissing)
		msg := fmt.Sprintf("Folgende System-Pakete muessen installiert werden:\n  sudo apt install %s\nFortfahren?", strings.Join(pkgList, " "))
		if !askPermission(msg) {
			res.Errors = append(res.Errors, "System-Paketinstallation abgelehnt")
			res.Success = false
			return res
		}

		args := append([]string{"apt", "install", "-y"}, pkgList...)
		cmd := exec.Command("sudo", args...)
		stderr := &strings.Builder{}
		cmd.Stderr = stderr
		if err := cmd.Run(); err != nil {
			res.Errors = append(res.Errors, fmt.Sprintf("apt install fehlgeschlagen: %s", stderr.String()))
			res.Success = false
		} else {
			res.InstalledSystem = pkgList
		}
	}

	// --- 2. Python packages via pip ---
	if len(report.PipMissing) > 0 && res.Success {
		msg := fmt.Sprintf("Folgende Python-Pakete muessen installiert werden:\n  pip install %s\nFortfahren?", strings.Join(report.PipMissing, " "))
		if !askPermission(msg) {
			res.Errors = append(res.Errors, "Python-Paketinstallation abgelehnt")
			res.Success = false
			return res
		}

		for _, pkg := range report.PipMissing {
			// Try --user first, fallback to --break-system-packages
			if err := pipInstall(pkg, "--user"); err != nil {
				if err2 := pipInstall(pkg, "--break-system-packages"); err2 != nil {
					res.Errors = append(res.Errors, fmt.Sprintf("pip install %s fehlgeschlagen: %v (--user: %v)", pkg, err2, err))
					res.Success = false
					continue
				}
			}
			res.InstalledPip = append(res.InstalledPip, pkg)
		}
	}

	return res
}

// pipInstall tries to install a Python package with the given pip flag.
func pipInstall(pkg, flag string) error {
	cmd := exec.Command("python3", "-m", "pip", "install", flag, pkg)
	stderr := &strings.Builder{}
	cmd.Stderr = stderr
	return cmd.Run()
}

// escapePath escapes a path for safe embedding in Python code.
func escapePath(p string) string {
	// Replace backslashes and wrap in raw string
	return `r"` + strings.ReplaceAll(p, `\`, `\\`) + `"`
}

// uniqueStrings deduplicates a string slice while preserving order.
func uniqueStrings(s []string) []string {
	seen := make(map[string]bool)
	result := make([]string, 0, len(s))
	for _, v := range s {
		if !seen[v] {
			seen[v] = true
			result = append(result, v)
		}
	}
	return result
}

// FindModuleDir attempts to locate the directory containing gointerpreter_screenshot.py.
// It checks the current working directory and the binary's location.
func FindModuleDir() string {
	// Check CWD first
	if ok, _ := fileExists("gointerpreter_screenshot.py"); ok {
		wd, err := filepath.Abs(".")
		if err == nil {
			return wd
		}
		return "."
	}

	// Check relative to the executable
	execPath, err := exec.LookPath("gointerpreter")
	if err == nil {
		dir := filepath.Dir(execPath)
		if ok, _ := fileExists(filepath.Join(dir, "gointerpreter_screenshot.py")); ok {
			return dir
		}
	}

	// Fallback: return CWD
	return "."
}

func fileExists(path string) (bool, error) {
	cmd := exec.Command("test", "-f", path)
	err := cmd.Run()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 1 {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

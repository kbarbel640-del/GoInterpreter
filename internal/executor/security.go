// security.go provides code scanning and safety checks before execution.
// Equivalent of Python's scan_code.py.
package executor

import (
	"regexp"
	"strings"
)

// ScanCode checks code for potentially dangerous operations.
// Returns a list of warnings that should be shown to the user.
func ScanCode(language, code string) []string {
	var warnings []string

	lower := strings.ToLower(code)

	// Dangerous shell commands
	dangerousPatterns := []struct {
		pattern *regexp.Regexp
		msg     string
	}{
		{regexp.MustCompile(`\brm\s+-rf?\s+/`), "Destructive rm -rf / or similar"},
		{regexp.MustCompile(`\brm\s+-rf?\s+~`), "rm -rf on home directory"},
		{regexp.MustCompile(`\bdd\s+if=`), "dd command (disk operations)"},
		{regexp.MustCompile(`\bmkfs`), "Formatting filesystems"},
		{regexp.MustCompile(`\bshutdown|reboot|halt|poweroff`), "System shutdown/reboot"},
		{regexp.MustCompile(`\b:(){ :|:& };:|\bforkbomb`), "Fork bomb"},
		{regexp.MustCompile(`\bcurl\s+.*\|\s*(sh|bash)`), "Curl pipe to shell (remote code execution risk)"},
		{regexp.MustCompile(`\bwget\s+.*\|\s*(sh|bash)`), "Wget pipe to shell"},
		{regexp.MustCompile(`\bapt\s+install|\byum\s+install|\bpip\s+install|\bbrew\s+install`), "Package installation (may require approval)"},
		{regexp.MustCompile(`\bchmod\s+777`), "Overly permissive chmod 777"},
		{regexp.MustCompile(`\bchown\s+-R\s+root`), "Recursive chown to root"},
		{regexp.MustCompile(`> /dev/sd|dd\s+of=/dev/`), "Direct disk write"},
	}

	for _, p := range dangerousPatterns {
		if p.pattern.MatchString(lower) {
			warnings = append(warnings, p.msg)
		}
	}

	// Language specific
	if language == "python" {
		if strings.Contains(lower, "os.system") || strings.Contains(lower, "subprocess") {
			warnings = append(warnings, "Python code using os.system/subprocess (shell execution)")
		}
		if strings.Contains(lower, "open('/etc/") || strings.Contains(lower, "open('/dev/") {
			warnings = append(warnings, "Access to sensitive system paths")
		}
	}

	if len(warnings) == 0 {
		return nil
	}
	return warnings
}

// permission.go handles user permission prompts before code execution.
// Asks the user to confirm (y/n) before running code, unless auto_run is enabled.
package terminal

// AskPermission displays the code to be executed and asks the user for confirmation.
// Returns true if the user approves execution.
func AskPermission(language, code string) (bool, error) {
	// TODO: Implement permission prompt:
	// 1. Display code block with syntax highlighting
	// 2. Show any security warnings from ScanCode
	// 3. Prompt: "Would you like to run this code? (y/n)"
	// 4. Read user input
	// 5. Return true if "y" or "yes"
	return false, nil
}

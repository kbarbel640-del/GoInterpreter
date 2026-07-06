// permission.go handles user permission prompts before code execution.
package terminal

import (
	"fmt"
	"strings"

	"github.com/fatih/color"
)

var (
	warnColor = color.New(color.FgRed, color.Bold)
)

// AskPermission shows the code to be executed, any security warnings,
// and asks the user for y/N confirmation.
// Returns true if the user approves.
func AskPermission(language, code string, warnings []string) (bool, error) {
	border := color.New(color.FgYellow)
	label := color.New(color.FgYellow, color.Bold)

	fmt.Println()
	border.Println("┌─ Code to execute ──────────────────────────────────")
	label.Printf("│ Language: %s\n", language)
	border.Println("│")
	for _, line := range strings.Split(code, "\n") {
		border.Print("│  ")
		fmt.Println(line)
	}
	border.Println("└─────────────────────────────────────────────────────")

	if len(warnings) > 0 {
		fmt.Println()
		warnColor.Printf("  ⚠  Security warnings (%d):\n", len(warnings))
		for _, w := range warnings {
			warnColor.Printf("     • %s\n", w)
		}
	}

	fmt.Print("\nRun this code? [y/N] ")

	var input string
	_, err := fmt.Scanln(&input)
	if err != nil {
		fmt.Println()
		return false, nil
	}

	input = strings.TrimSpace(strings.ToLower(input))
	return input == "y" || input == "yes", nil
}

// promptConfirm zeigt eine allgemeine Ja/Nein-Frage und gibt true bei Zustimmung.
func promptConfirm(msg string) bool {
	fmt.Printf("\n%s [y/N] ", msg)
	var input string
	_, err := fmt.Scanln(&input)
	if err != nil {
		fmt.Println()
		return false
	}
	input = strings.TrimSpace(strings.ToLower(input))
	return input == "y" || input == "yes"
}

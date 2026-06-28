// Package utils provides shared utility functions.
package utils

import "fmt"

// MaxOutputLength is the default maximum length for command output.
const MaxOutputLength = 10000

// TruncateOutput truncates output to the given max length,
// keeping the beginning and end with a truncation notice in the middle.
func TruncateOutput(output string, maxLength int) string {
	if maxLength <= 0 || len(output) <= maxLength {
		return output
	}

	// Keep roughly 40% at start, 40% at end, 20% for notice.
	keep := (maxLength * 2) / 5
	if keep < 10 {
		keep = 10
	}
	if keep > len(output)/2 {
		keep = len(output) / 2
	}

	head := output[:keep]
	tail := output[len(output)-keep:]

	truncated := len(output) - 2*keep
	notice := "\n[... truncated " + fmt.Sprintf("%d", truncated) + " chars ...]\n"

	return head + notice + tail
}

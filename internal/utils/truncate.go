// Package utils provides shared utility functions.
package utils

// MaxOutputLength is the default maximum length for command output.
const MaxOutputLength = 10000

// TruncateOutput truncates output to the given max length,
// keeping the beginning and end with a truncation notice in the middle.
func TruncateOutput(output string, maxLength int) string {
	// TODO: Implement smart truncation:
	// - If output <= maxLength, return as-is
	// - Otherwise keep first N and last M characters
	// - Insert "[...truncated X characters...]" in the middle
	return output
}

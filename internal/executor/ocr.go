// Package executor provides code execution and screenshot/OCR capabilities.
package executor

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// OcrImage runs tesseract OCR on the given image file and returns the recognized text.
// lang is a tesseract language code (e.g. "deu+eng", "eng").
// If lang is empty, "deu+eng" is used.
func OcrImage(path, lang string) (string, error) {
	if lang == "" {
		lang = "deu+eng"
	}

	absPath, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("pfad-auffoesung fehlgeschlagen: %w", err)
	}

	// Check file exists
	if _, err := os.Stat(absPath); err != nil {
		return "", fmt.Errorf("datei nicht gefunden: %s", absPath)
	}

	// Check tesseract is available
	if _, err := exec.LookPath("tesseract"); err != nil {
		return "", fmt.Errorf("tesseract ist nicht installiert (sudo apt install tesseract-ocr)")
	}

	// Run tesseract: tesseract <image> stdout -l <lang>
	// We need to strip the extension for tesseract's output prefix,
	// but since we use stdout, we pass "stdout" as the output file.
	args := []string{absPath, "stdout", "-l", lang}
	cmd := exec.Command("tesseract", args...)

	output, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return "", fmt.Errorf("tesseract fehlgeschlagen: %s", string(exitErr.Stderr))
		}
		return "", fmt.Errorf("tesseract fehlgeschlagen: %w", err)
	}

	text := strings.TrimSpace(string(output))
	return text, nil
}

// OcrSupportedLanguages returns the list of installed tesseract language packs.
func OcrSupportedLanguages() ([]string, error) {
	cmd := exec.Command("tesseract", "--list-langs")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("tesseract --list-langs fehlgeschlagen: %w", err)
	}

	lines := strings.Split(string(output), "\n")
	var langs []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		// Skip header lines like "List of available languages..."
		if line == "" || strings.Contains(line, "List of") || strings.Contains(line, "tessdata") {
			continue
		}
		langs = append(langs, line)
	}
	return langs, nil
}

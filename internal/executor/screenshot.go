// Package executor provides code execution and screenshot/OCR capabilities.
package executor

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"

	"github.com/kbinani/screenshot"
)

// TakeScreenshot captures the entire screen and saves it to the given path.
// If path is empty, it defaults to "screenshot.png" in the current directory.
// Returns the absolute path to the saved file.
func TakeScreenshot(path string) (string, error) {
	if path == "" {
		path = "screenshot.png"
	}

	// Get the number of displays
	n := screenshot.NumActiveDisplays()
	if n == 0 {
		return "", fmt.Errorf("kein aktiver Bildschirm gefunden")
	}

	// Capture the primary display (index 0)
	bounds := screenshot.GetDisplayBounds(0)
	img, err := screenshot.CaptureRect(bounds)
	if err != nil {
		return "", fmt.Errorf("screenshot fehlgeschlagen: %w", err)
	}

	// Resolve path and ensure directory exists
	absPath, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("pfad-auffoesung fehlgeschlagen: %w", err)
	}
	dir := filepath.Dir(absPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("verzeichnis erstellen fehlgeschlagen: %w", err)
	}

	// Save as PNG
	f, err := os.Create(absPath)
	if err != nil {
		return "", fmt.Errorf("datei erstellen fehlgeschlagen: %w", err)
	}
	defer f.Close()

	if err := png.Encode(f, img); err != nil {
		return "", fmt.Errorf("png-encodierung fehlgeschlagen: %w", err)
	}

	return absPath, nil
}

// Package voice implements wake word detection for voice activation.
package voice

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/kbarbel640-del/GoInterpreter/internal/utils"
)

// WakeWordDetector listens for a wake word (e.g., "Robert") and triggers transcription.
type WakeWordDetector struct {
	wakeWord      string
	transcriber   Transcriber
	config        *utils.VoiceConfig
	isListening   bool
	mu            sync.Mutex
	stopChan      chan struct{}
	wakeWordChan  chan bool
	audioBuffer   []byte
	audioBufferMu sync.Mutex
}

// NewWakeWordDetector creates a new wake word detector.
func NewWakeWordDetector(wakeWord string, transcriber Transcriber, cfg *utils.VoiceConfig) *WakeWordDetector {
	return &WakeWordDetector{
		wakeWord:     wakeWord,
		transcriber:  transcriber,
		config:       cfg,
		isListening:  false,
		stopChan:     make(chan struct{}),
		wakeWordChan: make(chan bool, 1),
	}
}

// Start begins listening for the wake word in a background goroutine.
func (w *WakeWordDetector) Start() error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.isListening {
		return fmt.Errorf("already listening")
	}

	w.isListening = true
	go w.listenLoop()
	
	if w.config != nil && w.config.Verbose {
		fmt.Printf("  [wake_word] Listening for wake word: %q\n", w.wakeWord)
	}
	
	return nil
}

// Stop stops the wake word detector.
func (w *WakeWordDetector) Stop() {
	w.mu.Lock()
	defer w.mu.Unlock()

	if !w.isListening {
		return
	}

	close(w.stopChan)
	w.isListening = false
	
	if w.config != nil && w.config.Verbose {
		fmt.Println("  [wake_word] Stopped listening")
	}
}

// listenLoop continuously listens for audio and checks for the wake word.
func (w *WakeWordDetector) listenLoop() {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-w.stopChan:
			return
		case <-ticker.C:
			if w.checkWakeWord() {
				w.wakeWordChan <- true
			}
		}
	}
}

// checkWakeWord checks if the wake word has been detected in the audio buffer.
// This is a placeholder for actual wake word detection.
// In production, use a library like porcupine, snowboy, or a custom MFCC-based detector.
func (w *WakeWordDetector) checkWakeWord() bool {
	// For now, we'll use a simple approach:
	// 1. Record a short audio clip
	// 2. Transcribe it
	// 3. Check if it contains the wake word
	
	// TODO: Replace with proper wake word detection
	// For demo purposes, we'll just check if the audio buffer contains the wake word
	// In a real implementation, you'd use a dedicated wake word detection library
	
	// Try to record a short clip and transcribe
	tempFile := filepath.Join(os.TempDir(), "wake_word_check.wav")
	if err := w.recordShortClip(tempFile, 2); err != nil {
		if w.config != nil && w.config.Verbose {
			fmt.Printf("  [wake_word] Record error: %v\n", err)
		}
		return false
	}
	defer os.Remove(tempFile)

	// Transcribe the short clip
	text, err := w.transcriber.TranscribeFile(tempFile)
	if err != nil {
		if w.config != nil && w.config.Verbose {
			fmt.Printf("  [wake_word] Transcribe error: %v\n", err)
		}
		return false
	}

	// Check if wake word is in the transcription (case-insensitive)
	text = strings.ToLower(text)
	wakeWordLower := strings.ToLower(w.wakeWord)
	
	if strings.Contains(text, wakeWordLower) {
		if w.config != nil && w.config.Verbose {
			fmt.Printf("  [wake_word] Detected wake word in: %q\n", text)
		}
		return true
	}

	return false
}

// recordShortClip records audio for the specified duration (in seconds).
func (w *WakeWordDetector) recordShortClip(outputPath string, duration int) error {
	// Use arecord (Linux) or sox for recording
	// This is a simple implementation - in production, use a proper audio library
	
	cmd := exec.Command("arecord", 
		"-D", w.getInputDevice(),
		"-f", "S16_LE",
		"-r", "16000",
		"-c", "1",
		"-d", fmt.Sprintf("%d", duration),
		outputPath)
	
	if err := cmd.Run(); err != nil {
		// Try with sox as fallback
		cmd = exec.Command("sox", 
			"-d", 
			"-r", "16000",
			"-c", "1",
			outputPath,
			"trim", "0.0", fmt.Sprintf("%d.0", duration))
			if err := cmd.Run(); err != nil {
				return fmt.Errorf("failed to record audio: %w (tried arecord and sox)", err)
			}
	}
	
	return nil
}

// getInputDevice returns the configured input device or default.
func (w *WakeWordDetector) getInputDevice() string {
	if w.config != nil && w.config.Audio.InputDevice != "" {
		return w.config.Audio.InputDevice
	}
	return "default"
}

// WakeWordDetected returns a channel that receives true when the wake word is detected.
func (w *WakeWordDetector) WakeWordDetected() <-chan bool {
	return w.wakeWordChan
}

// TranscribeAfterWakeWord blocks until the wake word is detected, then transcribes the next utterance.
func (w *WakeWordDetector) TranscribeAfterWakeWord(timeout time.Duration) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	select {
	case <-w.wakeWordChan:
		// Wake word detected, now record and transcribe the actual command
		tempFile := filepath.Join(os.TempDir(), "command_audio.wav")
		defer os.Remove(tempFile)
		
		if err := w.recordShortClip(tempFile, 5); err != nil {
			return "", fmt.Errorf("failed to record command: %w", err)
		}
		
		return w.transcriber.TranscribeFile(tempFile)
	case <-ctx.Done():
		return "", fmt.Errorf("timeout waiting for wake word")
	case <-w.stopChan:
		return "", fmt.Errorf("wake word detector stopped")
	}
}

// IsListening returns whether the detector is currently listening.
func (w *WakeWordDetector) IsListening() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.isListening
}

// SetWakeWord changes the wake word.
func (w *WakeWordDetector) SetWakeWord(word string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.wakeWord = word
}

// WakeWord returns the current wake word.
func (w *WakeWordDetector) WakeWord() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.wakeWord
}

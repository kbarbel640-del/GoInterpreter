package voice

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// LocalTTS implements TTSEngine using espeak-ng CLI for local speech synthesis.
// espeak-ng is small, fast, and available in most package managers.
type LocalTTS struct {
	espeakBin    string
	outputDevice string
}

// NewLocalTTS creates a new local TTS engine using espeak-ng.
func NewLocalTTS() *LocalTTS {
	bin := detectEspeak()
	return &LocalTTS{espeakBin: bin}
}

// detectEspeak checks for espeak-ng or espeak on the system.
func detectEspeak() string {
	for _, name := range []string{"espeak-ng", "espeak"} {
		if path, err := exec.LookPath(name); err == nil {
			return path
		}
	}
	return ""
}

// SetOutputDevice sets the audio output device for playback.
func (l *LocalTTS) SetOutputDevice(device string) {
	l.outputDevice = device
}

// Speak converts text to speech using espeak-ng and plays it via aplay.
func (l *LocalTTS) Speak(text string) error {
	if l.espeakBin == "" {
		return fmt.Errorf("espeak-ng not found (install with: apt install espeak-ng)")
	}
	if strings.TrimSpace(text) == "" {
		return nil
	}

	tmpDir := os.TempDir()
	wavPath := filepath.Join(tmpDir, "gointerpreter_tts.wav")

	// Generate WAV from text using espeak-ng
	args := []string{
		"-w", wavPath,           // output WAV file
		"-v", "de",              // German voice
		"-s", "150",             // speed (words per minute)
		"-p", "50",              // pitch (0-99)
		text,
	}

	cmd := exec.Command(l.espeakBin, args...)
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("espeak-ng synthesis failed: %w", err)
	}

	// Play the generated WAV
	if err := PlayAudio(wavPath, l.outputDevice); err != nil {
		os.Remove(wavPath)
		return err
	}

	// Cleanup
	os.Remove(wavPath)
	return nil
}

// Name returns a human-readable name for this TTS engine.
func (l *LocalTTS) Name() string {
	if l.espeakBin == "" {
		return "local-espeak(not installed)"
	}
	return "local-espeak(" + l.espeakBin + ")"
}

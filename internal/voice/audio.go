// Package voice provides speech-to-text (STT) and text-to-speech (TTS) capabilities
// with support for both Mistral Voxtral (cloud) and local CLI-based engines.
package voice

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// RecordAudio records audio from the default microphone using arecord.
// Returns the WAV file path. The caller should remove the file after use.
// Duration is in seconds. Sample rate and format are set for speech recognition (16kHz, 16-bit mono).
func RecordAudio(durationSec int, device string) (string, error) {
	tmpDir := os.TempDir()
	outPath := filepath.Join(tmpDir, "gointerpreter_recording.wav")

	args := []string{
		"-q",                    // quiet
		"-t", "wav",             // WAV format
		"-c", "1",               // mono
		"-r", "16000",           // 16kHz sample rate
		"-f", "S16_LE",          // 16-bit signed little-endian
		"-d", fmt.Sprintf("%d", durationSec),
	}
	if device != "" {
		args = append(args, "-D", device)
	}
	args = append(args, outPath)

	cmd := exec.Command("arecord", args...)
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("audio recording failed (arecord): %w", err)
	}
	return outPath, nil
}

// RecordAudioStream records audio and returns the raw PCM data as a byte slice.
// Useful for streaming to WebSocket-based transcribers.
// Duration is in seconds.
func RecordAudioStream(durationSec int, device string) ([]byte, error) {
	args := []string{
		"-q",
		"-t", "wav",
		"-c", "1",
		"-r", "16000",
		"-f", "S16_LE",
		"-d", fmt.Sprintf("%d", durationSec),
	}
	if device != "" {
		args = append(args, "-D", device)
	}

	cmd := exec.Command("arecord", args...)
	data, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("audio recording failed (arecord): %w", err)
	}
	return data, nil
}

// PlayAudio plays a WAV file using aplay.
func PlayAudio(wavPath string, device string) error {
	args := []string{"-q"}
	if device != "" {
		args = append(args, "-D", device)
	}
	args = append(args, wavPath)

	cmd := exec.Command("aplay", args...)
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("audio playback failed (aplay): %w", err)
	}
	return nil
}

// PlayAudioData plays raw WAV bytes by piping them to aplay.
func PlayAudioData(wavData []byte, device string) error {
	args := []string{"-q"}
	if device != "" {
		args = append(args, "-D", device)
	}

	cmd := exec.Command("aplay", args...)
	cmd.Stdin = nil // will use StdinPipe

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return fmt.Errorf("aplay stdin pipe: %w", err)
	}
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("aplay start: %w", err)
	}

	if _, err := stdin.Write(wavData); err != nil {
		return fmt.Errorf("aplay write: %w", err)
	}
	stdin.Close()

	return cmd.Wait()
}

// CheckAudioTools checks if required audio CLI tools are available.
func CheckAudioTools() error {
	for _, tool := range []string{"arecord", "aplay"} {
		if _, err := exec.LookPath(tool); err != nil {
			return fmt.Errorf("%s not found (install alsa-utils)", tool)
		}
	}
	return nil
}

// CleanupFile removes a temporary file, ignoring errors.
func CleanupFile(path string) {
	os.Remove(path)
}

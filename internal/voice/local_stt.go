package voice

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// LocalSTT implements Transcriber using a local whisper CLI.
// It supports both openai-whisper (Python) and whisper.cpp CLI.
type LocalSTT struct {
	whisperBin string
}

// NewLocalSTT creates a new local STT transcriber.
// It auto-detects which whisper binary is available (whisper.cpp preferred, then openai-whisper).
func NewLocalSTT() *LocalSTT {
	bin := detectWhisper()
	return &LocalSTT{whisperBin: bin}
}

// detectWhisper checks for available whisper CLI tools.
// Priority: whisper.cpp > whisper-cli > openai-whisper
func detectWhisper() string {
	// Check for whisper.cpp binaries
	for _, name := range []string{"whisper-cli", "whisper", "whisper.cpp"} {
		if path, err := exec.LookPath(name); err == nil {
			return path
		}
	}
	// Check for openai-whisper Python module (used via python -m whisper)
	if _, err := exec.LookPath("python3"); err == nil {
		cmd := exec.Command("python3", "-c", "import whisper; print(whisper.__version__)")
		if cmd.Run() == nil {
			return "python3"
		}
	}
	return ""
}

// TranscribeFile transcribes a WAV audio file using the local whisper CLI.
func (l *LocalSTT) TranscribeFile(wavPath string) (string, error) {
	if l.whisperBin == "" {
		return "", fmt.Errorf("no whisper installation found (install whisper.cpp or openai-whisper)")
	}

	switch l.whisperBin {
	case "python3":
		return l.transcribePython(wavPath)
	default:
		return l.transcribeCLI(wavPath)
	}
}

// transcribeCLI uses a native whisper CLI (whisper.cpp, etc.)
func (l *LocalSTT) transcribeCLI(wavPath string) (string, error) {
	tmpDir := os.TempDir()

	cmd := exec.Command(l.whisperBin,
		"-f", wavPath,
		"-m", "tiny",    // use tiny model for speed
		"-l", "de",      // German language
		"-otxt",          // output as text file
		"-ojf",           // also JSON
		"-of", filepath.Join(tmpDir, "gointerpreter_whisper_out"),
	)
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("whisper transcription failed: %w", err)
	}

	// Read the output text file
	outPath := filepath.Join(tmpDir, "gointerpreter_whisper_out.txt")
	data, err := os.ReadFile(outPath)
	if err != nil {
		return "", fmt.Errorf("reading whisper output: %w", err)
	}

	// Clean up
	os.Remove(outPath)

	return strings.TrimSpace(string(data)), nil
}

// transcribePython uses openai-whisper via python3 -m whisper
func (l *LocalSTT) transcribePython(wavPath string) (string, error) {
	script := fmt.Sprintf(`
import whisper
model = whisper.load_model("tiny")
result = model.transcribe(%q, language="de")
print(result["text"].strip())
`, wavPath)

	cmd := exec.Command("python3", "-c", script)
	cmd.Stderr = os.Stderr

	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("whisper transcription failed: %w", err)
	}

	return strings.TrimSpace(string(out)), nil
}

// Name returns a human-readable name for this transcriber.
func (l *LocalSTT) Name() string {
	if l.whisperBin == "" {
		return "local-whisper(not installed)"
	}
	return "local-whisper(" + l.whisperBin + ")"
}

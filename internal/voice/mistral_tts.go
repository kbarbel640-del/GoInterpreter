package voice

import (
	"fmt"
	"io"
	"net/http"
	"strings"
)

// MistralTTS implements TTSEngine using Mistral Voxtral REST API.
type MistralTTS struct {
	baseURL     string
	apiKey      string
	modelName   string
	voice       string
	outputDevice string
}

// NewMistralTTS creates a new Mistral TTS engine.
// baseURL: REST API base URL (e.g. "https://api.mistral.ai")
// apiKey: Mistral API key
// modelName: Model name or alias
// voice: Voice name (e.g. "de_helena_neutral")
func NewMistralTTS(baseURL, apiKey, modelName, voice string) *MistralTTS {
	return &MistralTTS{
		baseURL:   baseURL,
		apiKey:    apiKey,
		modelName: modelName,
		voice:     voice,
	}
}

// SetOutputDevice sets the audio output device for playback.
func (m *MistralTTS) SetOutputDevice(device string) {
	m.outputDevice = device
}

// Speak converts text to speech using Mistral Voxtral TTS and plays it.
func (m *MistralTTS) Speak(text string) error {
	if m.apiKey == "" {
		return fmt.Errorf("Mistral API key is not set for TTS")
	}
	if strings.TrimSpace(text) == "" {
		return nil
	}

	url := m.baseURL + "/v1/audio/tts"

	// Mistral TTS supports POST with JSON body and returns WAV audio data.
	bodyReader := strings.NewReader(
		fmt.Sprintf(`{"model":"%s","input":"%s","voice":"%s","response_format":"wav"}`,
			m.modelName, escapeJSON(text), m.voice),
	)

	req, err := http.NewRequest("POST", url, bodyReader)
	if err != nil {
		return fmt.Errorf("creating TTS request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+m.apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("Mistral TTS request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("Mistral TTS returned HTTP %d: %s", resp.StatusCode, string(body))
	}

	// Read the WAV audio data
	wavData, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("reading TTS response: %w", err)
	}

	if len(wavData) == 0 {
		return fmt.Errorf("TTS returned empty audio data")
	}

	// Play the audio
	return PlayAudioData(wavData, m.outputDevice)
}

// Name returns a human-readable name for this TTS engine.
func (m *MistralTTS) Name() string {
	return fmt.Sprintf("mistral-voxtral-tts(%s, %s)", m.modelName, m.voice)
}

// escapeJSON escapes a string for use inside a JSON string value.
func escapeJSON(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "\"", "\\\"")
	s = strings.ReplaceAll(s, "\n", "\\n")
	s = strings.ReplaceAll(s, "\r", "\\r")
	s = strings.ReplaceAll(s, "\t", "\\t")
	return s
}

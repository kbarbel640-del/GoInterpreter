package voice

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Mistral's text-to-speech endpoint and the current valid defaults. The older
// "/v1/audio/tts" path, the "voxtral-tts" model alias and the "de_helena_neutral"
// voice never existed on the Mistral API and always 404'd.
const (
	mistralTTSPath         = "/v1/audio/speech"
	defaultMistralTTSModel = "voxtral-mini-tts-latest"
	defaultMistralTTSVoice = "en_paul_neutral"
)

// MistralTTS implements TTSEngine using Mistral's /v1/audio/speech REST API.
type MistralTTS struct {
	baseURL      string
	apiKey       string
	modelName    string
	voice        string
	outputDevice string
	httpClient   *http.Client
}

// NewMistralTTS creates a new Mistral TTS engine.
// baseURL: REST API base URL (e.g. "https://api.mistral.ai")
// apiKey: Mistral API key
// modelName: TTS model id (e.g. "voxtral-mini-tts-latest")
// voice: voice slug (e.g. "en_paul_neutral"); list them via GET /v1/audio/voices
func NewMistralTTS(baseURL, apiKey, modelName, voice string) *MistralTTS {
	// Map legacy/placeholder values that never matched a real Mistral model or
	// voice onto the current valid defaults, so stale configs keep working.
	if modelName == "" || modelName == "voxtral-tts" {
		modelName = defaultMistralTTSModel
	}
	if voice == "" || voice == "de_helena_neutral" {
		voice = defaultMistralTTSVoice
	}
	return &MistralTTS{
		baseURL:    baseURL,
		apiKey:     apiKey,
		modelName:  modelName,
		voice:      voice,
		httpClient: &http.Client{Timeout: 60 * time.Second},
	}
}

// SetOutputDevice sets the audio output device for playback.
func (m *MistralTTS) SetOutputDevice(device string) {
	m.outputDevice = device
}

// Speak converts text to speech via Mistral TTS and plays it.
func (m *MistralTTS) Speak(text string) error {
	if m.apiKey == "" {
		return fmt.Errorf("Mistral API key is not set for TTS")
	}
	if strings.TrimSpace(text) == "" {
		return nil
	}

	audio, err := m.synthesize(text)
	if err != nil {
		return err
	}
	return PlayAudioBytes(audio, m.outputDevice)
}

// synthesize calls /v1/audio/speech and returns the decoded audio bytes (MP3).
// The endpoint responds with JSON: {"audio_data": "<base64>"}.
func (m *MistralTTS) synthesize(text string) ([]byte, error) {
	url := strings.TrimRight(m.baseURL, "/") + mistralTTSPath

	reqBody, _ := json.Marshal(map[string]string{
		"model": m.modelName,
		"input": text,
		"voice": m.voice,
	})

	req, err := http.NewRequest("POST", url, bytes.NewReader(reqBody))
	if err != nil {
		return nil, fmt.Errorf("creating TTS request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+m.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := m.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Mistral TTS request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading TTS response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Mistral TTS returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	audio, err := decodeTTSAudio(body)
	if err != nil {
		return nil, err
	}
	if len(audio) == 0 {
		return nil, fmt.Errorf("TTS returned empty audio data")
	}
	return audio, nil
}

// decodeTTSAudio extracts and base64-decodes the audio from Mistral's JSON TTS
// response body.
func decodeTTSAudio(body []byte) ([]byte, error) {
	var r struct {
		AudioData string `json:"audio_data"`
	}
	if err := json.Unmarshal(body, &r); err != nil {
		return nil, fmt.Errorf("parsing TTS response: %w", err)
	}
	if r.AudioData == "" {
		return nil, fmt.Errorf("TTS response contained no audio_data")
	}
	audio, err := base64.StdEncoding.DecodeString(r.AudioData)
	if err != nil {
		return nil, fmt.Errorf("decoding TTS audio: %w", err)
	}
	return audio, nil
}

// Name returns a human-readable name for this TTS engine.
func (m *MistralTTS) Name() string {
	return fmt.Sprintf("mistral-tts(%s, %s)", m.modelName, m.voice)
}

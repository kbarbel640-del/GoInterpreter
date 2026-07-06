package voice

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/gorilla/websocket"
)

// MistralSTT implements Transcriber using Mistral Voxtral WebSocket API.
type MistralSTT struct {
	baseURL   string
	apiKey    string
	modelName string
}

// NewMistralSTT creates a new Mistral STT transcriber.
// baseURL: WebSocket base URL (e.g. "wss://api.mistral.ai")
// apiKey: Mistral API key
// modelName: Model name or alias from config
func NewMistralSTT(baseURL, apiKey, modelName string) *MistralSTT {
	return &MistralSTT{
		baseURL:   baseURL,
		apiKey:    apiKey,
		modelName: modelName,
	}
}

// wsTranscribeRequest is sent as the first JSON message to configure the session.
type wsTranscribeRequest struct {
	Type       string `json:"type"`
	Model      string `json:"model,omitempty"`
	SampleRate int    `json:"sample_rate,omitempty"`
	Encoding   string `json:"encoding,omitempty"`
	Language   string `json:"language,omitempty"`
}

// wsTranscribeResponse is received from the WebSocket after sending audio.
type wsTranscribeResponse struct {
	Type    string `json:"type"`
	Text    string `json:"text,omitempty"`
	IsFinal bool   `json:"is_final,omitempty"`
	Error   string `json:"error,omitempty"`
}

// TranscribeFile transcribes a WAV file using Mistral's WebSocket API.
// It reads the WAV file, connects to the WebSocket, sends the audio data,
// and returns the final transcription.
func (m *MistralSTT) TranscribeFile(wavPath string) (string, error) {
	if m.apiKey == "" {
		return "", fmt.Errorf("Mistral API key is not set for STT")
	}

	audioData, err := os.ReadFile(wavPath)
	if err != nil {
		return "", fmt.Errorf("reading audio file: %w", err)
	}

	// Connect to WebSocket
	url := m.baseURL + "/v1/audio/transcriptions"
	header := map[string][]string{
		"Authorization": {"Bearer " + m.apiKey},
	}

	conn, _, err := websocket.DefaultDialer.Dial(url, header)
	if err != nil {
		return "", fmt.Errorf("WebSocket connection to Mistral STT: %w", err)
	}
	defer conn.Close()

	// Send session configuration
	initMsg := wsTranscribeRequest{
		Type:       "session_init",
		Model:      m.modelName,
		SampleRate: 16000,
		Encoding:   "pcm_s16le",
	}
	initData, _ := json.Marshal(initMsg)
	if err := conn.WriteMessage(websocket.TextMessage, initData); err != nil {
		return "", fmt.Errorf("sending session init: %w", err)
	}

	// Wait for session_ready
	_, msg, err := conn.ReadMessage()
	if err != nil {
		return "", fmt.Errorf("reading session ready: %w", err)
	}
	var readyResp wsTranscribeResponse
	if err := json.Unmarshal(msg, &readyResp); err != nil {
		return "", fmt.Errorf("parsing session ready: %w", err)
	}
	if readyResp.Type != "session_ready" {
		return "", fmt.Errorf("unexpected response: %s (expected session_ready)", readyResp.Type)
	}

	// Send audio data as binary
	if err := conn.WriteMessage(websocket.BinaryMessage, audioData); err != nil {
		return "", fmt.Errorf("sending audio data: %w", err)
	}

	// Signal end of audio stream
	endMsg := wsTranscribeRequest{Type: "session_end"}
	endData, _ := json.Marshal(endMsg)
	if err := conn.WriteMessage(websocket.TextMessage, endData); err != nil {
		return "", fmt.Errorf("sending session end: %w", err)
	}

	// Read transcription results
	var fullText string
	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			break // connection closed
		}
		var resp wsTranscribeResponse
		if err := json.Unmarshal(msg, &resp); err != nil {
			continue
		}
		if resp.Type == "transcription" {
			if resp.IsFinal {
				fullText += resp.Text
				break
			}
			fullText += resp.Text
		}
		if resp.Type == "error" {
			return "", fmt.Errorf("Mistral STT error: %s", resp.Error)
		}
	}

	return fullText, nil
}

// Name returns a human-readable name for this transcriber.
func (m *MistralSTT) Name() string {
	return fmt.Sprintf("mistral-voxtral(%s)", m.modelName)
}

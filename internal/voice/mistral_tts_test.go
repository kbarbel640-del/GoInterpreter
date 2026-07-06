package voice

import (
	"encoding/base64"
	"encoding/json"
	"testing"
)

// TestDecodeTTSAudio_ExtractsBase64 verifies the JSON {"audio_data": "<base64>"}
// response is parsed and decoded to the original bytes.
func TestDecodeTTSAudio_ExtractsBase64(t *testing.T) {
	want := []byte("ID3\x04fake-mp3-bytes")
	body, _ := json.Marshal(map[string]string{
		"audio_data": base64.StdEncoding.EncodeToString(want),
	})

	got, err := decodeTTSAudio(body)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(got) != string(want) {
		t.Errorf("decoded = %q, want %q", got, want)
	}
}

func TestDecodeTTSAudio_Errors(t *testing.T) {
	cases := map[string]string{
		"invalid json":     `not json`,
		"missing field":    `{"foo":"bar"}`,
		"bad base64":       `{"audio_data":"!!!not-base64!!!"}`,
	}
	for name, body := range cases {
		if _, err := decodeTTSAudio([]byte(body)); err == nil {
			t.Errorf("%s: expected error, got nil", name)
		}
	}
}

// TestNewMistralTTS_MapsLegacyDefaults ensures the placeholder model/voice that
// never existed on Mistral are mapped to valid current defaults, while real
// values are preserved.
func TestNewMistralTTS_MapsLegacyDefaults(t *testing.T) {
	cases := []struct {
		inModel, inVoice   string
		wantModel, wantVoice string
	}{
		{"voxtral-tts", "de_helena_neutral", defaultMistralTTSModel, defaultMistralTTSVoice},
		{"", "", defaultMistralTTSModel, defaultMistralTTSVoice},
		{"voxtral-mini-tts-latest", "gb_oliver_neutral", "voxtral-mini-tts-latest", "gb_oliver_neutral"},
	}
	for _, c := range cases {
		m := NewMistralTTS("https://api.mistral.ai", "key", c.inModel, c.inVoice)
		if m.modelName != c.wantModel {
			t.Errorf("model: in %q → %q, want %q", c.inModel, m.modelName, c.wantModel)
		}
		if m.voice != c.wantVoice {
			t.Errorf("voice: in %q → %q, want %q", c.inVoice, m.voice, c.wantVoice)
		}
	}
}

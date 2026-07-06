package voice

import (
	"os"
	"testing"
)

// TestMistralTTS_SynthesizeLive drives the real /v1/audio/speech endpoint end to
// end. It is skipped unless MISTRAL_API_KEY is set, so it never runs in CI.
func TestMistralTTS_SynthesizeLive(t *testing.T) {
	key := os.Getenv("MISTRAL_API_KEY")
	if key == "" {
		t.Skip("MISTRAL_API_KEY not set; skipping live Mistral TTS test")
	}

	// Uses the mapped defaults (voxtral-mini-tts-latest / en_paul_neutral).
	m := NewMistralTTS("https://api.mistral.ai", key, "voxtral-tts", "de_helena_neutral")

	audio, err := m.synthesize("Hallo, das ist ein Test.")
	if err != nil {
		t.Fatalf("synthesize failed: %v", err)
	}
	if len(audio) < 100 {
		t.Fatalf("audio too small (%d bytes) — likely not real audio", len(audio))
	}
	// Mistral returns MP3: either an ID3 tag or a raw MPEG frame sync (0xFF 0xEx/0xFx).
	isID3 := len(audio) >= 3 && string(audio[:3]) == "ID3"
	isMPEG := len(audio) >= 2 && audio[0] == 0xFF && (audio[1]&0xE0) == 0xE0
	if !isID3 && !isMPEG {
		t.Errorf("unexpected audio header: %x", audio[:4])
	}
	t.Logf("OK: %d bytes of MP3 from %s", len(audio), m.Name())
}

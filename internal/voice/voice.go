package voice

import (
	"fmt"
	"strings"

	"github.com/kbarbel640-del/GoInterpreter/internal/utils"
)

// Transcriber defines the interface for speech-to-text engines.
type Transcriber interface {
	// TranscribeFile transcribes a WAV audio file and returns the recognized text.
	TranscribeFile(wavPath string) (string, error)

	// Name returns a human-readable name for this transcriber.
	Name() string
}

// TTSEngine defines the interface for text-to-speech engines.
type TTSEngine interface {
	// Speak converts text to speech and plays it through the default audio output.
	Speak(text string) error

	// Name returns a human-readable name for this TTS engine.
	Name() string
}

// EngineManager holds the active transcriber and TTS engine.
// It is created from the application config.
type EngineManager struct {
	Transcriber Transcriber
	TTS         TTSEngine
	Config      *utils.VoiceConfig
}

// NewEngineManager creates voice engines from the application configuration.
// It selects Mistral or local engines based on the configured model aliases.
func NewEngineManager(cfg *utils.Config) (*EngineManager, error) {
	voiceCfg := cfg.Voice

	if !voiceCfg.VoiceModeEnabled && !voiceCfg.NarratorEnabled {
		// Voice is disabled entirely, return a no-op manager.
		return &EngineManager{Config: &voiceCfg}, nil
	}

	var tr Transcriber
	var tts TTSEngine

	// Select transcriber based on active model alias.
	if voiceCfg.VoiceModeEnabled && voiceCfg.ActiveTranscribeModel != "" {
		provider := resolveTranscribeProvider(voiceCfg.ActiveTranscribeModel, &voiceCfg)
		switch provider {
		case "mistral":
			apiKey := resolveAPIKey(&voiceCfg, "mistral", cfg.APIKey)
			baseURL := resolveTranscribeBaseURL(&voiceCfg, "mistral")
			tr = NewMistralSTT(baseURL, apiKey, voiceCfg.ActiveTranscribeModel)
		case "local":
			tr = NewLocalSTT()
		default:
			return nil, fmt.Errorf("unknown transcribe provider: %s", provider)
		}
	}

	// Select TTS engine based on active model alias.
	if voiceCfg.NarratorEnabled && voiceCfg.ActiveTTSModel != "" {
		provider := resolveTTSProvider(voiceCfg.ActiveTTSModel, &voiceCfg)
		switch provider {
		case "mistral":
			apiKey := resolveAPIKey(&voiceCfg, "mistral", cfg.APIKey)
			baseURL := resolveTTSBaseURL(&voiceCfg, "mistral")
			voice := resolveTTSVoice(&voiceCfg, voiceCfg.ActiveTTSModel)
			tts = NewMistralTTS(baseURL, apiKey, voiceCfg.ActiveTTSModel, voice)
		case "local":
			tts = NewLocalTTS()
		default:
			return nil, fmt.Errorf("unknown TTS provider: %s", provider)
		}
	}

	return &EngineManager{
		Transcriber: tr,
		TTS:         tts,
		Config:      &voiceCfg,
	}, nil
}

// resolveTranscribeProvider finds the provider for a given model alias.
// Falls back to "mistral" if not found.
func resolveTranscribeProvider(alias string, vc *utils.VoiceConfig) string {
	for _, m := range vc.TranscribeModels {
		if m.Alias == alias || m.Name == alias {
			return m.Provider
		}
	}
	// Automatic fallback: if alias contains "local" or "whisper", use local.
	if strings.Contains(strings.ToLower(alias), "local") ||
		strings.Contains(strings.ToLower(alias), "whisper") {
		return "local"
	}
	return "mistral"
}

// resolveTTSProvider finds the provider for a given TTS model alias.
// Falls back to "mistral" if not found.
func resolveTTSProvider(alias string, vc *utils.VoiceConfig) string {
	for _, m := range vc.TTSModels {
		if m.Alias == alias || m.Name == alias {
			return m.Provider
		}
	}
	if strings.Contains(strings.ToLower(alias), "local") ||
		strings.Contains(strings.ToLower(alias), "espeak") {
		return "local"
	}
	return "mistral"
}

// resolveTranscribeBaseURL returns the API base URL for a given transcribe provider.
func resolveTranscribeBaseURL(vc *utils.VoiceConfig, provider string) string {
	for _, p := range vc.TranscribeProviders {
		if p.Name == provider {
			if p.APIBase != "" {
				return p.APIBase
			}
		}
	}
	switch provider {
	case "mistral":
		return "wss://api.mistral.ai"
	default:
		return ""
	}
}

// resolveTTSBaseURL returns the API base URL for a given TTS provider.
func resolveTTSBaseURL(vc *utils.VoiceConfig, provider string) string {
	for _, p := range vc.TTSProviders {
		if p.Name == provider {
			if p.APIBase != "" {
				return p.APIBase
			}
		}
	}
	switch provider {
	case "mistral":
		return "https://api.mistral.ai"
	default:
		return ""
	}
}

// resolveAPIKey returns the API key for a given provider.
// Falls back to the global API key.
func resolveAPIKey(vc *utils.VoiceConfig, provider string, fallbackKey string) string {
	for _, p := range vc.TranscribeProviders {
		if p.Name == provider && p.APIKey != "" {
			return p.APIKey
		}
	}
	for _, p := range vc.TTSProviders {
		if p.Name == provider && p.APIKey != "" {
			return p.APIKey
		}
	}
	return fallbackKey
}

// resolveTTSVoice returns the configured voice for a given TTS model alias.
func resolveTTSVoice(vc *utils.VoiceConfig, alias string) string {
	for _, m := range vc.TTSModels {
		if m.Alias == alias || m.Name == alias {
			return m.Voice
		}
	}
	return "de_helena_neutral"
}

// IsAvailable checks if the voice system has the requested engines initialized.
func (m *EngineManager) IsAvailable() bool {
	if m.Config == nil {
		return false
	}
	if m.Config.VoiceModeEnabled && m.Transcriber == nil {
		return false
	}
	if m.Config.NarratorEnabled && m.TTS == nil {
		return false
	}
	return true
}

// NoopTranscriber is a transcriber that returns an error on use.
// Used as placeholder when voice mode is disabled.
type NoopTranscriber struct{}

func (n *NoopTranscriber) TranscribeFile(_ string) (string, error) {
	return "", fmt.Errorf("voice mode is disabled")
}
func (n *NoopTranscriber) Name() string { return "noop" }

// NoopTTS is a TTS engine that does nothing.
// Used as placeholder when narrator is disabled.
type NoopTTS struct{}

func (n *NoopTTS) Speak(_ string) error { return nil }
func (n *NoopTTS) Name() string         { return "noop" }

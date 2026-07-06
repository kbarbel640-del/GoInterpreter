package dashboard

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"

	"github.com/kbarbel640-del/GoInterpreter/internal/utils"
)

// SaveConfig writes the current dashboard state to a YAML config file.
// Only the API key for the active provider is written; keys for other providers
// are intentionally omitted to avoid leaking unused credentials.
func SaveConfig(cfg *utils.Config, providerKeys map[string]string, path string) error {
	out := *cfg

	// Apply the active provider's API key if one was entered in the dashboard.
	if cfg.Provider != "" {
		if key, ok := providerKeys[cfg.Provider]; ok && key != "" {
			out.APIKey = key
		}
	}

	data, err := yaml.Marshal(&out)
	if err != nil {
		return fmt.Errorf("marshaling config: %w", err)
	}

	if err := os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("writing %s: %w", path, err)
	}
	return nil
}

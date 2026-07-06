package dashboard

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/kbarbel640-del/GoInterpreter/internal/utils"
)

func TestSaveConfig_WritesActiveProviderKey(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")

	cfg := utils.DefaultConfig()
	cfg.Provider = "mistral"
	cfg.Model = "codestral-latest"

	keys := map[string]string{
		"mistral": "mistral-test-key-123",
	}

	if err := SaveConfig(cfg, keys, path); err != nil {
		t.Fatalf("SaveConfig failed: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading saved config: %v", err)
	}

	content := string(data)
	if !contains(content, "mistral-test-key-123") {
		t.Errorf("saved config should contain active provider key")
	}
	if !contains(content, "provider: mistral") {
		t.Errorf("saved config should contain provider")
	}
	if !contains(content, "model: codestral-latest") {
		t.Errorf("saved config should contain model")
	}
}

func TestSaveConfig_DoesNotLeakInactiveKeys(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")

	cfg := utils.DefaultConfig()
	cfg.Provider = "bigpickle"

	keys := map[string]string{
		"mistral": "mistral-secret-key",
	}

	if err := SaveConfig(cfg, keys, path); err != nil {
		t.Fatalf("SaveConfig failed: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading saved config: %v", err)
	}

	content := string(data)
	if contains(content, "mistral-secret-key") {
		t.Errorf("saved config should not contain inactive provider keys")
	}
}

func contains(s, substr string) bool {
	return len(substr) > 0 && len(s) >= len(substr) && (s == substr || len(s) > 0 && containsAt(s, substr, 0))
}

func containsAt(s, substr string, start int) bool {
	for i := start; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

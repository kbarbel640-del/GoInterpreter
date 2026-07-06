package dashboard

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"gopkg.in/yaml.v3"

	"github.com/kbarbel640-del/GoInterpreter/internal/utils"
)

// previewTab shows a YAML preview of the config and a save action.
type previewTab struct {
	cfg     *utils.Config
	keys    map[string]string
	content string
}

func newPreviewTab(cfg *utils.Config) previewTab {
	return previewTab{cfg: cfg, keys: make(map[string]string)}
}

func (t *previewTab) update(cfg *utils.Config, keys map[string]string) {
	t.cfg = cfg
	t.keys = keys

	// Build a config copy for preview, masking keys.
	previewCfg := *cfg
	for provider, keyVal := range keys {
		if previewCfg.Provider == provider {
			previewCfg.APIKey = keyVal
		}
	}
	if previewCfg.APIKey != "" {
		previewCfg.APIKey = utils.MaskAPIKey(previewCfg.APIKey)
	}

	data, err := yaml.Marshal(&previewCfg)
	if err != nil {
		t.content = "Error generating preview: " + err.Error()
		return
	}
	t.content = string(data)
}

func (t previewTab) Update(msg tea.Msg) (previewTab, tea.Cmd) {
	_ = msg
	_ = key.NewBinding
	return t, nil
}

func (t previewTab) View() string {
	var b strings.Builder
	b.WriteString(sectionStyle.Render("Preview & Save") + "\n")
	b.WriteString(hintStyle.Render("ctrl+s = save to config.yaml") + "\n")
	b.WriteString(lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		Padding(1).
		Width(76).
		Render(t.content))
	return b.String()
}

var _ = fmt.Sprintf

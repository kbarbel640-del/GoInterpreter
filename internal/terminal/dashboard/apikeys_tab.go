package dashboard

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/kbarbel640-del/GoInterpreter/internal/utils"
)

// apiKeysTab lets the user enter API keys per provider.
type apiKeysTab struct {
	cfg       *utils.Config
	providers []utils.ProviderInfo
	list      list.Model
	keys      map[string]string // provider name -> key value
	showKey   bool

	// editing state
	editing    bool
	editInput  textinput.Model
	editTarget string // provider name currently being edited
}

type apiKeyItem struct {
	provider string
	envVar   string
	hasKey   bool
}

func (i apiKeyItem) FilterValue() string { return i.provider }
func (i apiKeyItem) Title() string       { return i.provider }
func (i apiKeyItem) Description() string {
	if i.envVar == "" {
		return "no key required"
	}
	if i.hasKey {
		return i.envVar + " | key set"
	}
	return i.envVar + " | not set"
}

func newAPIKeysTab(cfg *utils.Config) apiKeysTab {
	providers := utils.AllProviders()
	keys := make(map[string]string)

	items := []list.Item{}
	for _, p := range providers {
		if p.APIKeyEnv != "" {
			// Try to read the key from the current config if the provider matches.
			if cfg.Provider == p.Name && cfg.APIKey != "" {
				keys[p.Name] = cfg.APIKey
			}
		}
		hasKey := keys[p.Name] != ""
		items = append(items, apiKeyItem{provider: p.Name, envVar: p.APIKeyEnv, hasKey: hasKey})
	}

	l := list.New(items, list.NewDefaultDelegate(), 50, 20)
	l.Title = "API Keys"
	l.SetShowStatusBar(false)
	l.DisableQuitKeybindings()

	t := apiKeysTab{
		cfg:       cfg,
		providers: providers,
		list:      l,
		keys:      keys,
		showKey:   false,
	}
	t.syncList()
	return t
}

func (t *apiKeysTab) syncList() {
	items := []list.Item{}
	for _, p := range t.providers {
		hasKey := t.keys[p.Name] != ""
		items = append(items, apiKeyItem{provider: p.Name, envVar: p.APIKeyEnv, hasKey: hasKey})
	}
	t.list.SetItems(items)
}

func (t *apiKeysTab) setShowKey(show bool) {
	t.showKey = show
}

func (t apiKeysTab) Update(msg tea.Msg) (apiKeysTab, tea.Cmd) {
	if t.editing {
		return updateEditing(t, msg)
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		if key.Matches(msg, key.NewBinding(key.WithKeys("enter"))) {
			if item, ok := t.list.SelectedItem().(apiKeyItem); ok {
				return startEdit(t, item.provider), nil
			}
		}
		if key.Matches(msg, key.NewBinding(key.WithKeys("d"))) {
			if item, ok := t.list.SelectedItem().(apiKeyItem); ok {
				delete(t.keys, item.provider)
				// If this is the active provider, clear the config key too.
				if t.cfg.Provider == item.provider {
					t.cfg.APIKey = ""
				}
				t.syncList()
				return t, nil
			}
		}
	}

	var cmd tea.Cmd
	t.list, cmd = t.list.Update(msg)
	return t, cmd
}

func startEdit(t apiKeysTab, provider string) apiKeysTab {
	t.editTarget = provider
	t.editInput = textinput.New()
	t.editInput.Placeholder = "paste API key here"
	if val := t.keys[provider]; val != "" {
		t.editInput.SetValue(val)
	}
	t.editInput.EchoMode = textinput.EchoPassword
	t.editInput.Focus()
	t.editing = true
	return t
}

func updateEditing(t apiKeysTab, msg tea.Msg) (apiKeysTab, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if key.Matches(msg, key.NewBinding(key.WithKeys("esc"))) {
			t.editing = false
			return t, nil
		}
		if key.Matches(msg, key.NewBinding(key.WithKeys("enter"))) {
			val := strings.TrimSpace(t.editInput.Value())
			if val != "" {
				t.keys[t.editTarget] = val
				if t.cfg.Provider == t.editTarget {
					t.cfg.APIKey = val
				}
			}
			t.editing = false
			t.syncList()
			return t, nil
		}
	}

	var cmd tea.Cmd
	t.editInput, cmd = t.editInput.Update(msg)
	return t, cmd
}

func (t apiKeysTab) View() string {
	var b strings.Builder
	b.WriteString(sectionStyle.Render("API Keys") + "\n")

	if t.editing {
		b.WriteString(fmt.Sprintf("Enter API key for %s:\n", t.editTarget))
		b.WriteString(t.editInput.View())
		b.WriteString("\n")
		b.WriteString(hintStyle.Render("enter = confirm | esc = cancel | ctrl+t = reveal"))
		return b.String()
	}

	b.WriteString(t.list.View())
	b.WriteString("\n")
	b.WriteString(hintStyle.Render("enter = edit | d = delete | ctrl+t = reveal keys"))
	return b.String()
}

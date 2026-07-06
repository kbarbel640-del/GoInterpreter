package dashboard

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/kbarbel640-del/GoInterpreter/internal/utils"
)

// providerTab lets the user pick the active provider.
type providerTab struct {
	cfg  *utils.Config
	list list.Model
}

type providerItem struct {
	name        string
	description string
}

func (i providerItem) FilterValue() string { return i.name }
func (i providerItem) Title() string       { return i.name }
func (i providerItem) Description() string { return i.description }

func newProviderTab(cfg *utils.Config) providerTab {
	items := []list.Item{}
	for _, p := range utils.AllProviders() {
		desc := p.BaseURL
		if p.NeedsAPIKey {
			desc += " | key: " + p.APIKeyEnv
		} else {
			desc += " | no key required"
		}
		items = append(items, providerItem{name: p.Name, description: desc})
	}

	l := list.New(items, list.NewDefaultDelegate(), 40, 20)
	l.Title = "Select active provider"
	l.SetShowStatusBar(false)
	l.DisableQuitKeybindings()
	l.AdditionalShortHelpKeys = func() []key.Binding {
		return []key.Binding{}
	}

	t := providerTab{cfg: cfg, list: l}
	t.syncSelection()
	return t
}

func (t *providerTab) syncSelection() {
	for i, item := range t.list.Items() {
		if it, ok := item.(providerItem); ok && it.name == t.cfg.Provider {
			t.list.Select(i)
			return
		}
	}
}

func (t providerTab) Update(msg tea.Msg) (providerTab, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if key.Matches(msg, key.NewBinding(key.WithKeys("enter"))) {
			if item, ok := t.list.SelectedItem().(providerItem); ok {
				utils.SwitchModel(t.cfg, item.name)
				return t, nil
			}
		}
	}
	var cmd tea.Cmd
	t.list, cmd = t.list.Update(msg)
	return t, cmd
}

func (t providerTab) View() string {
	var b strings.Builder
	b.WriteString(sectionStyle.Render("Provider") + "\n")
	b.WriteString(t.list.View())
	b.WriteString("\n")
	b.WriteString(hintStyle.Render("Current: " + t.cfg.Provider + " | Base URL: " + t.cfg.BaseURL))
	return b.String()
}

// styledItem is used by list.NewDefaultDelegate; we keep Title/Description methods on providerItem.
var _ list.Item = providerItem{}

// ensure list delegate styling looks decent in our dashboard.
func init() {
	_ = lipgloss.NewStyle()
	_ = fmt.Sprintf
}

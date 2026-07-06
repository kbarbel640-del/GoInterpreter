// Package dashboard provides a TUI for configuring GoInterpreter.
// It lets users pick providers, enter API keys, manage favorite models and
// preview/save the resulting config.yaml.
package dashboard

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/kbarbel640-del/GoInterpreter/internal/utils"
)

// tab identifies the currently active dashboard tab.
type tab int

const (
	tabProvider tab = iota
	tabAPIKeys
	tabModels
	tabPreview
)

var tabNames = []string{"Provider", "API Keys", "Models", "Preview & Save"}

// keyMap defines the dashboard key bindings.
type keyMap struct {
	NextTab     key.Binding
	PrevTab     key.Binding
	Up          key.Binding
	Down        key.Binding
	Enter       key.Binding
	Back        key.Binding
	Add         key.Binding
	Delete      key.Binding
	SetActive   key.Binding
	Save        key.Binding
	ToggleShow  key.Binding
	Quit        key.Binding
}

func defaultKeyMap() keyMap {
	return keyMap{
		NextTab: key.NewBinding(key.WithKeys("tab", "right", "l"), key.WithHelp("tab/→", "next tab")),
		PrevTab: key.NewBinding(key.WithKeys("shift+tab", "left", "h"), key.WithHelp("shift+tab/←", "prev tab")),
		Up:      key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "up")),
		Down:    key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "down")),
		Enter:   key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "select/confirm")),
		Back:    key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "back")),
		Add:     key.NewBinding(key.WithKeys("a"), key.WithHelp("a", "add")),
		Delete:  key.NewBinding(key.WithKeys("d"), key.WithHelp("d", "delete")),
		SetActive: key.NewBinding(key.WithKeys("s"), key.WithHelp("s", "set active")),
		Save:    key.NewBinding(key.WithKeys("ctrl+s"), key.WithHelp("ctrl+s", "save config")),
		ToggleShow: key.NewBinding(key.WithKeys("ctrl+t"), key.WithHelp("ctrl+t", "show key")),
		Quit:    key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q/ctrl+c", "quit")),
	}
}

// Model is the Bubble Tea model for the config dashboard.
type Model struct {
	cfg        *utils.Config
	keys       keyMap
	help       help.Model
	width      int
	height     int
	tab        tab
	showKeys   bool // reveal API keys on the API-keys tab

	// Sub-state for each tab (initialized lazily)
	provider providerTab
	apiKeys  apiKeysTab
	models   modelsTab
	preview  previewTab

	status   string // status message shown at the bottom
	statusOK bool   // true = success, false = error
}

// New creates a new dashboard model from the current config.
// The config is modified in place and should be saved by the caller if desired.
func New(cfg *utils.Config) *Model {
	m := &Model{
		cfg:      cfg,
		keys:     defaultKeyMap(),
		help:     help.New(),
		provider: newProviderTab(cfg),
		apiKeys:  newAPIKeysTab(cfg),
		models:   newModelsTab(cfg),
		preview:  newPreviewTab(cfg),
	}
	m.updatePreview()
	return m
}

// Init implements tea.Model.
func (m *Model) Init() tea.Cmd {
	return nil
}

// Update implements tea.Model.
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.help.Width = msg.Width
		return m, nil

	case tea.KeyMsg:
		if key.Matches(msg, m.keys.Quit) {
			return m, tea.Quit
		}
		if key.Matches(msg, m.keys.Save) {
			m.saveConfig()
			return m, nil
		}
		if key.Matches(msg, m.keys.NextTab) {
			m.nextTab()
			return m, nil
		}
		if key.Matches(msg, m.keys.PrevTab) {
			m.prevTab()
			return m, nil
		}
		if key.Matches(msg, m.keys.ToggleShow) && m.tab == tabAPIKeys {
			m.showKeys = !m.showKeys
			m.apiKeys.setShowKey(m.showKeys)
			return m, nil
		}
	}

	var cmd tea.Cmd
	switch m.tab {
	case tabProvider:
		m.provider, cmd = m.provider.Update(msg)
	case tabAPIKeys:
		m.apiKeys, cmd = m.apiKeys.Update(msg)
	case tabModels:
		m.models, cmd = m.models.Update(msg)
	case tabPreview:
		m.preview, cmd = m.preview.Update(msg)
	}
	m.updatePreview()
	return m, cmd
}

func (m *Model) nextTab() {
	if m.tab < tabPreview {
		m.tab++
	} else {
		m.tab = tabProvider
	}
}

func (m *Model) prevTab() {
	if m.tab > tabProvider {
		m.tab--
	} else {
		m.tab = tabPreview
	}
}

func (m *Model) updatePreview() {
	m.preview.update(m.cfg, m.apiKeys.keys)
}

func (m *Model) saveConfig() {
	if err := SaveConfig(m.cfg, m.apiKeys.keys, "config.yaml"); err != nil {
		m.status = fmt.Sprintf("Save failed: %v", err)
		m.statusOK = false
		return
	}
	m.status = "Config saved to config.yaml"
	m.statusOK = true
}

// View implements tea.Model.
func (m *Model) View() string {
	if m.width == 0 {
		return "Loading dashboard..."
	}

	var b strings.Builder
	b.WriteString(m.renderHeader())
	b.WriteString("\n")

	switch m.tab {
	case tabProvider:
		b.WriteString(m.provider.View())
	case tabAPIKeys:
		b.WriteString(m.apiKeys.View())
	case tabModels:
		b.WriteString(m.models.View())
	case tabPreview:
		b.WriteString(m.preview.View())
	}

	b.WriteString("\n")
	b.WriteString(m.renderStatus())
	b.WriteString("\n")
	b.WriteString(m.help.View(m.keys.helpMap()))
	return b.String()
}

// helpMap returns a help.KeyMap-compatible map from our dashboard keys.
func (k keyMap) helpMap() help.KeyMap {
	return helpMap{keys: k}
}

// helpMap wraps keyMap so it satisfies help.KeyMap.
type helpMap struct {
	keys keyMap
}

func (h helpMap) ShortHelp() []key.Binding {
	return []key.Binding{
		h.keys.NextTab, h.keys.PrevTab, h.keys.Enter, h.keys.Back, h.keys.Quit,
	}
}

func (h helpMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{h.keys.NextTab, h.keys.PrevTab},
		{h.keys.Up, h.keys.Down, h.keys.Enter, h.keys.Back},
		{h.keys.Add, h.keys.Delete, h.keys.SetActive, h.keys.Save, h.keys.ToggleShow},
		{h.keys.Quit},
	}
}

func (m *Model) renderHeader() string {
	tabs := make([]string, len(tabNames))
	for i, name := range tabNames {
		style := tabStyleInactive
		if tab(i) == m.tab {
			style = tabStyleActive
		}
		tabs[i] = style.Render(fmt.Sprintf(" %d. %s ", i+1, name))
	}
	header := lipgloss.JoinHorizontal(lipgloss.Top, tabs...)
	return titleStyle.Render("GoInterpreter Config Dashboard") + "\n" + header
}

func (m *Model) renderStatus() string {
	if m.status == "" {
		return ""
	}
	style := statusErrorStyle
	if m.statusOK {
		style = statusOKStyle
	}
	return style.Render(" " + m.status + " ")
}

// Styles used by the dashboard.
var (
	titleStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#00FFFF")).
		MarginBottom(1)

	tabStyleActive = lipgloss.NewStyle().
		Bold(true).
		Background(lipgloss.Color("#00FFFF")).
		Foreground(lipgloss.Color("#000000")).
		Padding(0, 1)

	tabStyleInactive = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FFFFFF")).
		Padding(0, 1)

	statusOKStyle = lipgloss.NewStyle().
		Background(lipgloss.Color("#00AA00")).
		Foreground(lipgloss.Color("#FFFFFF"))

	statusErrorStyle = lipgloss.NewStyle().
		Background(lipgloss.Color("#AA0000")).
		Foreground(lipgloss.Color("#FFFFFF"))

	sectionStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#FFFF00")).
		MarginTop(1).
		MarginBottom(1)

	hintStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#888888"))
)

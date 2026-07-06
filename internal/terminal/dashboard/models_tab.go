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

// modelsTab lets the user manage favorite models and pick the active one.
type modelsTab struct {
	cfg *utils.Config
	list list.Model

	// add-mode state
	adding    bool
	nameInput textinput.Model
	provInput textinput.Model
}

type favoriteItem struct {
	model utils.FavoriteModel
	active bool
}

func (i favoriteItem) FilterValue() string { return i.model.Name }
func (i favoriteItem) Title() string       { return i.model.Name }
func (i favoriteItem) Description() string {
	parts := []string{i.model.Provider}
	if i.active {
		parts = append([]string{"ACTIVE"}, parts...)
	}
	if i.model.BaseURL != "" {
		parts = append(parts, i.model.BaseURL)
	}
	return strings.Join(parts, " | ")
}

func newModelsTab(cfg *utils.Config) modelsTab {
	items := []list.Item{}
	for _, fav := range cfg.FavoriteModels {
		items = append(items, favoriteItem{model: fav, active: fav.Name == cfg.Model && fav.Provider == cfg.Provider})
	}

	l := list.New(items, list.NewDefaultDelegate(), 50, 20)
	l.Title = "Favorite Models"
	l.SetShowStatusBar(false)
	l.DisableQuitKeybindings()

	t := modelsTab{cfg: cfg, list: l}
	t = syncModelsList(t)
	return t
}

func syncModelsList(t modelsTab) modelsTab {
	items := []list.Item{}
	for _, fav := range t.cfg.FavoriteModels {
		active := fav.Name == t.cfg.Model && (fav.Provider == "" || fav.Provider == t.cfg.Provider)
		items = append(items, favoriteItem{model: fav, active: active})
	}
	t.list.SetItems(items)
	return t
}

func startAdd(t modelsTab) modelsTab {
	t.adding = true
	t.nameInput = textinput.New()
	t.nameInput.Placeholder = "model name, e.g. codestral-latest"
	t.nameInput.Focus()

	t.provInput = textinput.New()
	t.provInput.Placeholder = "provider (optional, e.g. mistral)"
	return t
}

func confirmAdd(t modelsTab) modelsTab {
	name := strings.TrimSpace(t.nameInput.Value())
	if name == "" {
		t.adding = false
		return t
	}
	prov := strings.TrimSpace(t.provInput.Value())
	if prov == "" {
		// Try to derive provider from model name.
		prov = utils.DetectProviderFromModel(name)
	}
	fav := utils.FavoriteModel{Name: name, Provider: prov}
	t.cfg.FavoriteModels = append(t.cfg.FavoriteModels, fav)
	t = syncModelsList(t)
	t.adding = false
	return t
}

func setActiveModel(t modelsTab) modelsTab {
	if item, ok := t.list.SelectedItem().(favoriteItem); ok {
		if item.model.Provider != "" {
			t.cfg.Provider = item.model.Provider
		}
		t.cfg.Model = item.model.Name
		if item.model.BaseURL != "" {
			t.cfg.BaseURL = item.model.BaseURL
		}
		utils.ApplyProviderDefaults(t.cfg)
		t = syncModelsList(t)
	}
	return t
}

func (t modelsTab) Update(msg tea.Msg) (modelsTab, tea.Cmd) {
	if t.adding {
		return updateAdding(t, msg)
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		if key.Matches(msg, key.NewBinding(key.WithKeys("a"))) {
			return startAdd(t), nil
		}
		if key.Matches(msg, key.NewBinding(key.WithKeys("d"))) {
			if idx := t.list.Index(); idx >= 0 && idx < len(t.cfg.FavoriteModels) {
				t.cfg.FavoriteModels = append(t.cfg.FavoriteModels[:idx], t.cfg.FavoriteModels[idx+1:]...)
				t = syncModelsList(t)
			}
			return t, nil
		}
		if key.Matches(msg, key.NewBinding(key.WithKeys("s"))) {
			return setActiveModel(t), nil
		}
		if key.Matches(msg, key.NewBinding(key.WithKeys("enter"))) {
			return setActiveModel(t), nil
		}
	}

	var cmd tea.Cmd
	t.list, cmd = t.list.Update(msg)
	return t, cmd
}

func updateAdding(t modelsTab, msg tea.Msg) (modelsTab, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if key.Matches(msg, key.NewBinding(key.WithKeys("esc"))) {
			t.adding = false
			return t, nil
		}
		if key.Matches(msg, key.NewBinding(key.WithKeys("tab"))) {
			if t.nameInput.Focused() {
				t.nameInput.Blur()
				t.provInput.Focus()
			} else {
				t.provInput.Blur()
				t.nameInput.Focus()
			}
			return t, nil
		}
		if key.Matches(msg, key.NewBinding(key.WithKeys("enter"))) {
			return confirmAdd(t), nil
		}
	}

	var cmd tea.Cmd
	if t.nameInput.Focused() {
		t.nameInput, cmd = t.nameInput.Update(msg)
	} else {
		t.provInput, cmd = t.provInput.Update(msg)
	}
	return t, cmd
}

func (t modelsTab) View() string {
	var b strings.Builder
	b.WriteString(sectionStyle.Render("Favorite Models") + "\n")

	if t.adding {
		b.WriteString("Add favorite model:\n")
		b.WriteString("Name:     " + t.nameInput.View() + "\n")
		b.WriteString("Provider: " + t.provInput.View() + "\n")
		b.WriteString(hintStyle.Render("tab = switch field | enter = add | esc = cancel"))
		return b.String()
	}

	b.WriteString(t.list.View())
	b.WriteString("\n")
	b.WriteString(hintStyle.Render("enter/s = set active | a = add | d = delete"))
	return b.String()
}

// ensure types satisfy list item interface.
var _ list.Item = favoriteItem{}

// avoid unused import if fmt is not used elsewhere in this file.
var _ = fmt.Sprintf

// Package terminal provides interactive menu system for GoInterpreter.
package terminal

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/fatih/color"
	"github.com/kbarbel640-del/GoInterpreter/internal/core"
	"github.com/kbarbel640-del/GoInterpreter/internal/terminal/dashboard"
	"github.com/kbarbel640-del/GoInterpreter/internal/utils"
	"github.com/kbarbel640-del/GoInterpreter/internal/voice"
)

// OllamaModel represents a model available in Ollama.
type OllamaModel struct {
	Name      string `json:"name"`
	Size      int64  `json:"size"`
	Digest    string `json:"digest"`
	ModifiedAt time.Time `json:"modified_at"`
}

// getOllamaModels fetches available models from a running Ollama instance.
func getOllamaModels() ([]OllamaModel, error) {
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get("http://localhost:11434/api/tags")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Ollama API returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var response struct {
		Models []OllamaModel `json:"models"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, err
	}

	return response.Models, nil
}

var (
	menuTitle = color.New(color.FgHiCyan, color.Bold)
	menuItem  = color.New(color.FgGreen)
	menuError = color.New(color.FgRed)
	menuInfo  = color.New(color.FgYellow)
)

// Menu represents an interactive menu system.
type Menu struct {
	Title   string
	Items   []MenuItem
	Config  *utils.Config
}

// MenuItem represents a single menu option.
type MenuItem struct {
	Key     string
	Label   string
	Action  func(*Menu) error
	SubMenu *Menu
}

// NewMenu creates a new menu with the given title and config.
func NewMenu(title string, cfg *utils.Config) *Menu {
	return &Menu{
		Title:  title,
		Config: cfg,
		Items:  make([]MenuItem, 0),
	}
}

// AddItem adds a new menu item.
func (m *Menu) AddItem(key, label string, action func(*Menu) error) *Menu {
	m.Items = append(m.Items, MenuItem{
		Key:    key,
		Label:  label,
		Action: action,
	})
	return m
}

// AddSubMenu adds a new submenu item.
func (m *Menu) AddSubMenu(key, label string, subMenu *Menu) *Menu {
	m.Items = append(m.Items, MenuItem{
		Key:     key,
		Label:  label,
		SubMenu: subMenu,
	})
	return m
}

// Run starts the interactive menu.
func (m *Menu) Run() error {
	for {
		m.Display()
		choice := m.PromptChoice()
		
		if choice == "" || choice == "0" || strings.ToLower(choice) == "exit" || strings.ToLower(choice) == "q" {
			return nil
		}

		item := m.FindItem(choice)
		if item == nil {
			menuError.Println("Ungültige Auswahl. Bitte versuchen Sie es erneut.")
			continue
		}

		if item.SubMenu != nil {
			if err := item.SubMenu.Run(); err != nil {
				return err
			}
			continue
		}

		if item.Action != nil {
			if err := item.Action(m); err != nil {
				menuError.Printf("Fehler: %v\n", err)
			}
		}
	}
}

// Display shows the menu to the user.
func (m *Menu) Display() {
	fmt.Println()
	menuTitle.Printf("=== %s ===\n", m.Title)
	for i, item := range m.Items {
		key := item.Key
		if key == "" {
			key = fmt.Sprintf("%d", i+1)
		}
		menuItem.Printf("%s. %s\n", key, item.Label)
	}
	menuTitle.Println("===========================")
}

// PromptChoice prompts the user for a menu choice.
func (m *Menu) PromptChoice() string {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Wahl: ")
	
	input, err := reader.ReadString('\n')
	if err != nil {
		return ""
	}
	
	input = strings.TrimSpace(input)
	return input
}

// FindItem finds a menu item by key or index.
func (m *Menu) FindItem(choice string) *MenuItem {
	// Try by key first
	for _, item := range m.Items {
		if strings.ToLower(item.Key) == strings.ToLower(choice) {
			return &item
		}
	}
	
	// Try by index
	if idx, err := strconv.Atoi(choice); err == nil && idx > 0 && idx <= len(m.Items) {
		return &m.Items[idx-1]
	}
	
	return nil
}

// buildModelMenu creates the model selection menu.
// If favorite models are configured, only those are shown. Otherwise a default
// list plus available Ollama models is used.
func buildModelMenu(cfg *utils.Config) *Menu {
	modelMenu := NewMenu("Modell auswählen", cfg)

	// If favorites are configured, show only favorites.
	if len(cfg.FavoriteModels) > 0 {
		for i, fav := range cfg.FavoriteModels {
			fav := fav // capture loop variable
			label := fav.Name
			if fav.Provider != "" {
				label += " (" + fav.Provider + ")"
			}
			modelMenu.AddItem(fmt.Sprintf("%d", i+1), label, func(m *Menu) error {
				if fav.Provider != "" {
					cfg.Provider = fav.Provider
				}
				cfg.Model = fav.Name
				if fav.BaseURL != "" {
					cfg.BaseURL = fav.BaseURL
				}
				utils.ApplyProviderDefaults(cfg)
				menuInfo.Printf("Modell gesetzt auf: %s (%s)\n", cfg.Model, cfg.Provider)
				return nil
			})
		}
		modelMenu.AddItem("", "---", func(m *Menu) error { return nil })
	}

	// Check if Ollama is running and get available models
	ollamaModels, err := getOllamaModels()
	if err == nil && len(ollamaModels) > 0 {
		for i, model := range ollamaModels {
			model := model // capture loop variable
			modelMenu.AddItem(fmt.Sprintf("%d", i+1), model.Name, func(m *Menu) error {
				cfg.APIKey = "" // No API key needed for Ollama
				utils.SwitchModel(cfg, model.Name)
				menuInfo.Printf("Modell gesetzt auf: %s (%s)\n", cfg.Model, cfg.Provider)
				return nil
			})
		}
		modelMenu.AddItem("", "---", func(m *Menu) error { return nil })
	} else if err != nil {
		modelMenu.AddItem("", fmt.Sprintf("Ollama nicht verfügbar: %v", err), func(m *Menu) error { return nil })
		modelMenu.AddItem("", "---", func(m *Menu) error { return nil })
	}

	// Default static models when no favorites are configured.
	if len(cfg.FavoriteModels) == 0 {
		availableModels := []string{
			"big-pickle",
			"codestral-latest",
			"qwen2.5-coder:14b",
			"qwen2.5-coder:7b",
			"llama-3.2-11b-vision",
			"llama-3.2-3b",
			"llama-3.2-1b",
		}
		if cfg.Model != "" && !contains(availableModels, cfg.Model) {
			availableModels = append(availableModels, cfg.Model)
		}
		for i, model := range availableModels {
			model := model // capture loop variable
			modelMenu.AddItem(fmt.Sprintf("%d", i+1), model, func(m *Menu) error {
				utils.SwitchModel(cfg, model)
				menuInfo.Printf("Modell gesetzt auf: %s (%s)\n", cfg.Model, cfg.Provider)
				return nil
			})
		}
	}

	// Custom model input
	modelMenu.AddItem("c", "Benutzerdefiniertes Modell eingeben", func(m *Menu) error {
		reader := bufio.NewReader(os.Stdin)
		fmt.Print("Modellname: ")
		model, _ := reader.ReadString('\n')
		model = strings.TrimSpace(model)
		if model != "" {
			utils.SwitchModel(cfg, model)
			menuInfo.Printf("Modell gesetzt auf: %s (%s)\n", cfg.Model, cfg.Provider)
		}
		return nil
	})

	return modelMenu
}

// CreateMainMenu creates the main interactive menu.
func CreateMainMenu(cfg *utils.Config, interp *core.Interpreter, voiceMgr *voice.EngineManager) *Menu {
	mainMenu := NewMenu("GoInterpreter Menü", cfg)

	// Modellauswahl
	modelMenu := buildModelMenu(cfg)
	mainMenu.AddSubMenu("1", "Modell wechseln", modelMenu)

	// Voice-Einstellungen
	voiceMenu := NewMenu("Voice-Einstellungen", cfg)
	
	// Wake Word einstellen
	voiceMenu.AddItem("1", "Wake-Word einstellen (z.B. 'Robert')", func(m *Menu) error {
		reader := bufio.NewReader(os.Stdin)
		fmt.Print("Wake-Word (leer zum Deaktivieren): ")
		word, _ := reader.ReadString('\n')
		word = strings.TrimSpace(word)
		cfg.Voice.WakeWord = word
		menuInfo.Printf("Wake-Word gesetzt auf: %q\n", word)
		return nil
	})
	
	// Race-STT ein/aus
	voiceMenu.AddItem("2", "Race-STT umschalten", func(m *Menu) error {
		cfg.Voice.RaceSTTEnabled = !cfg.Voice.RaceSTTEnabled
		status := "AN"
		if !cfg.Voice.RaceSTTEnabled {
			status = "AUS"
		}
		menuInfo.Printf("Race-STT: %s\n", status)
		return nil
	})
	
	// Voice Mode ein/aus
	voiceMenu.AddItem("3", "Voice-Mode umschalten", func(m *Menu) error {
		cfg.Voice.VoiceModeEnabled = !cfg.Voice.VoiceModeEnabled
		status := "AN"
		if !cfg.Voice.VoiceModeEnabled {
			status = "AUS"
		}
		menuInfo.Printf("Voice-Mode: %s\n", status)
		return nil
	})
	
	// Narrator ein/aus
	voiceMenu.AddItem("4", "Narrator (TTS) umschalten", func(m *Menu) error {
		cfg.Voice.NarratorEnabled = !cfg.Voice.NarratorEnabled
		status := "AN"
		if !cfg.Voice.NarratorEnabled {
			status = "AUS"
		}
		menuInfo.Printf("Narrator: %s\n", status)
		return nil
	})

	mainMenu.AddSubMenu("2", "Voice-Einstellungen", voiceMenu)

	// API-Konfiguration
	apiMenu := NewMenu("API-Konfiguration", cfg)
	
	apiMenu.AddItem("1", "API-Key setzen", func(m *Menu) error {
		reader := bufio.NewReader(os.Stdin)
		fmt.Print("API-Key: ")
		key, _ := reader.ReadString('\n')
		key = strings.TrimSpace(key)
		cfg.APIKey = key
		menuInfo.Println("API-Key gesetzt.")
		return nil
	})
	
	apiMenu.AddItem("2", "Base-URL setzen", func(m *Menu) error {
		reader := bufio.NewReader(os.Stdin)
		fmt.Print("Base-URL: ")
		url, _ := reader.ReadString('\n')
		url = strings.TrimSpace(url)
		cfg.BaseURL = url
		menuInfo.Printf("Base-URL gesetzt auf: %s\n", url)
		return nil
	})
	
	apiMenu.AddItem("3", "Provider setzen", func(m *Menu) error {
		reader := bufio.NewReader(os.Stdin)
		fmt.Print("Provider (z.B. bigpickle, mistral, ollama): ")
		provider, _ := reader.ReadString('\n')
		provider = strings.TrimSpace(provider)
		cfg.Provider = provider
		menuInfo.Printf("Provider gesetzt auf: %s\n", provider)
		return nil
	})

	mainMenu.AddSubMenu("3", "API-Konfiguration", apiMenu)

	// Dashboard
	mainMenu.AddItem("4", "Dashboard (Provider/Keys/Modelle)", func(m *Menu) error {
		dash := dashboard.New(cfg)
		if _, err := tea.NewProgram(dash).Run(); err != nil {
			menuError.Printf("Dashboard-Fehler: %v\n", err)
			return nil
		}
		utils.ApplyProviderDefaults(cfg)
		if interp != nil {
			interp.RebuildClient()
		}
		menuInfo.Printf("Dashboard geschlossen. Aktiv: %s / %s\n", cfg.Provider, cfg.Model)
		return nil
	})

	// System-Prompt
	mainMenu.AddItem("5", "System-Prompt anzeigen/ändern", func(m *Menu) error {
		current := ""
		// Try to get current system prompt
		if len(cfg.SystemPrompt) > 0 {
			current = cfg.SystemPrompt
		} else {
			current = "(Standard)"
		}
		menuInfo.Printf("Aktueller System-Prompt: %s\n", current)
		
		reader := bufio.NewReader(os.Stdin)
		fmt.Print("Neuer System-Prompt (leer für Standard): ")
		prompt, _ := reader.ReadString('\n')
		prompt = strings.TrimSpace(prompt)
		if prompt != "" {
			cfg.SystemPrompt = prompt
			menuInfo.Println("System-Prompt aktualisiert.")
		} else {
			cfg.SystemPrompt = ""
			menuInfo.Println("System-Prompt auf Standard zurückgesetzt.")
		}
		return nil
	})

	// Auto-Run
	mainMenu.AddItem("6", "Auto-Run umschalten", func(m *Menu) error {
		cfg.AutoRun = !cfg.AutoRun
		status := "AN"
		if !cfg.AutoRun {
			status = "AUS"
		}
		menuInfo.Printf("Auto-Run: %s\n", status)
		return nil
	})

	// Verbose
	mainMenu.AddItem("7", "Verbose-Modus umschalten", func(m *Menu) error {
		cfg.Verbose = !cfg.Verbose
		status := "AN"
		if !cfg.Verbose {
			status = "AUS"
		}
		menuInfo.Printf("Verbose: %s\n", status)
		return nil
	})

	// Zurück
	mainMenu.AddItem("0", "Zurück zur Eingabe", func(m *Menu) error {
		return nil // Will exit the menu
	})

	return mainMenu
}

// contains checks if a string slice contains a value.
func contains(slice []string, value string) bool {
	for _, v := range slice {
		if v == value {
			return true
		}
	}
	return false
}

// ShowMainMenu displays the main menu and handles user input.
func ShowMainMenu(cfg *utils.Config, interp *core.Interpreter, voiceMgr *voice.EngineManager) {
	menu := CreateMainMenu(cfg, interp, voiceMgr)
	menu.Run()
}

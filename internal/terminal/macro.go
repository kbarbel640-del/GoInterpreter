// Package terminal provides macro recording and playback functionality.
package terminal

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/fatih/color"
)

var (
	macroColor   = color.New(color.FgHiMagenta)
	macroError   = color.New(color.FgRed)
	macroSuccess = color.New(color.FgGreen)
)

// MacroAction represents a single action in a macro.
type MacroAction struct {
	Type     string  `json:"type"`     // click, keypress, type, move, wait
	X        int     `json:"x,omitempty"`
	Y        int     `json:"y,omitempty"`
	Button   string  `json:"button,omitempty"` // left, right, middle
	Key      string  `json:"key,omitempty"`
	Text     string  `json:"text,omitempty"`
	Duration int     `json:"duration,omitempty"` // in milliseconds
	Path     string  `json:"path,omitempty"`    // for file operations
}

// Macro represents a recorded macro.
type Macro struct {
	Name     string        `json:"name"`
	Actions  []MacroAction `json:"actions"`
	Speed    float64       `json:"speed"` // playback speed multiplier
	Created  time.Time      `json:"created"`
	Modified time.Time      `json:"modified"`
}

// MacroRecorder handles recording and playback of macros.
type MacroRecorder struct {
	macrosDir    string
	currentMacro *Macro
	isRecording  bool
	mu           sync.Mutex
	playbackSpeed float64
}

// NewMacroRecorder creates a new macro recorder.
func NewMacroRecorder(macrosDir string) (*MacroRecorder, error) {
	// Create macros directory if it doesn't exist
	if err := os.MkdirAll(macrosDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create macros directory: %w", err)
	}

	return &MacroRecorder{
		macrosDir:    macrosDir,
		isRecording:  false,
		playbackSpeed: 1.0,
	}, nil
}

// DefaultMacrosDir returns the default directory for macro storage.
func DefaultMacrosDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ".gointerpreter_macros"
	}
	return filepath.Join(home, ".gointerpreter_macros")
}

// StartRecording begins recording a new macro.
func (mr *MacroRecorder) StartRecording(name string) error {
	mr.mu.Lock()
	defer mr.mu.Unlock()

	if mr.isRecording {
		return fmt.Errorf("already recording a macro")
	}

	mr.currentMacro = &Macro{
		Name:     name,
		Actions:  make([]MacroAction, 0),
		Speed:    1.0,
		Created:  time.Now(),
		Modified: time.Now(),
	}
	mr.isRecording = true
	
	macroColor.Printf("Recording macro: %s\n", name)
	macroColor.Println("Press Ctrl+C or type %%macro_stop to finish recording.")
	
	return nil
}

// StopRecording stops recording and saves the macro.
func (mr *MacroRecorder) StopRecording() error {
	mr.mu.Lock()
	defer mr.mu.Unlock()

	if !mr.isRecording || mr.currentMacro == nil {
		return fmt.Errorf("no macro being recorded")
	}

	mr.currentMacro.Modified = time.Now()
	
	// Save the macro
	if err := mr.saveMacro(mr.currentMacro); err != nil {
		return fmt.Errorf("failed to save macro: %w", err)
	}

	macroSuccess.Printf("Macro '%s' saved with %d actions.\n", mr.currentMacro.Name, len(mr.currentMacro.Actions))
	mr.isRecording = false
	mr.currentMacro = nil
	
	return nil
}

// AddAction adds an action to the current recording.
func (mr *MacroRecorder) AddAction(action MacroAction) error {
	mr.mu.Lock()
	defer mr.mu.Unlock()

	if !mr.isRecording || mr.currentMacro == nil {
		return fmt.Errorf("not recording a macro")
	}

	mr.currentMacro.Actions = append(mr.currentMacro.Actions, action)
	return nil
}

// PlayMacro plays a recorded macro.
func (mr *MacroRecorder) PlayMacro(name string) error {
	// Load the macro
	macro, err := mr.loadMacro(name)
	if err != nil {
		return fmt.Errorf("failed to load macro: %w", err)
	}

	if len(macro.Actions) == 0 {
		return fmt.Errorf("macro '%s' has no actions", name)
	}

	macroColor.Printf("Playing macro: %s (%d actions)\n", macro.Name, len(macro.Actions))
	
	// Play each action with the macro's speed
	speed := macro.Speed * mr.playbackSpeed
	for i, action := range macro.Actions {
		macroColor.Printf("  Action %d/%d: %s\n", i+1, len(macro.Actions), action.Type)
		
		// Apply speed to duration
		var duration time.Duration
		if action.Duration > 0 {
			duration = time.Duration(action.Duration) * time.Millisecond / time.Duration(speed)
		} else {
			// Default delay between actions
			duration = 50 * time.Millisecond / time.Duration(speed)
		}
		
		// Execute the action
		if err := mr.executeAction(action); err != nil {
			macroError.Printf("  Error executing action %d: %v\n", i+1, err)
			// Continue with next action
		}
		
		// Wait for the duration
		time.Sleep(duration)
	}

	macroSuccess.Printf("Macro '%s' completed.\n", macro.Name)
	return nil
}

// executeAction executes a single macro action.
func (mr *MacroRecorder) executeAction(action MacroAction) error {
	// This is a placeholder for actual execution
	// In a real implementation, this would use pyautogui or similar
	// For now, we just log the action
	
	// For demonstration, we'll simulate the actions
	switch action.Type {
	case "click":
		macroColor.Printf("  -> Click at (%d, %d) with %s button\n", action.X, action.Y, action.Button)
	case "keypress":
		macroColor.Printf("  -> Press key: %s\n", action.Key)
	case "type":
		macroColor.Printf("  -> Type text: %s\n", action.Text)
	case "move":
		macroColor.Printf("  -> Move to (%d, %d)\n", action.X, action.Y)
	case "wait":
		macroColor.Printf("  -> Wait %dms\n", action.Duration)
	case "run":
		macroColor.Printf("  -> Run command: %s\n", action.Text)
	default:
		macroColor.Printf("  -> Unknown action: %s\n", action.Type)
	}
	
	return nil
}

// ListMacros returns a list of all available macros.
func (mr *MacroRecorder) ListMacros() ([]string, error) {
	files, err := os.ReadDir(mr.macrosDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read macros directory: %w", err)
	}

	var macros []string
	for _, file := range files {
		if !file.IsDir() && strings.HasSuffix(file.Name(), ".json") {
			name := strings.TrimSuffix(file.Name(), ".json")
			macros = append(macros, name)
		}
	}
	
	return macros, nil
}

// DeleteMacro deletes a macro.
func (mr *MacroRecorder) DeleteMacro(name string) error {
	path := filepath.Join(mr.macrosDir, name+".json")
	if err := os.Remove(path); err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("macro '%s' not found", name)
		}
		return fmt.Errorf("failed to delete macro: %w", err)
	}
	
	macroSuccess.Printf("Macro '%s' deleted.\n", name)
	return nil
}

// GetMacro returns a macro by name.
func (mr *MacroRecorder) GetMacro(name string) (*Macro, error) {
	return mr.loadMacro(name)
}

// SetPlaybackSpeed sets the global playback speed multiplier.
func (mr *MacroRecorder) SetPlaybackSpeed(speed float64) {
	mr.mu.Lock()
	defer mr.mu.Unlock()
	mr.playbackSpeed = speed
	macroColor.Printf("Playback speed set to: %.2fx\n", speed)
}

// saveMacro saves a macro to disk.
func (mr *MacroRecorder) saveMacro(macro *Macro) error {
	data, err := json.MarshalIndent(macro, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal macro: %w", err)
	}

	path := filepath.Join(mr.macrosDir, macro.Name+".json")
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write macro file: %w", err)
	}

	return nil
}

// loadMacro loads a macro from disk.
func (mr *MacroRecorder) loadMacro(name string) (*Macro, error) {
	path := filepath.Join(mr.macrosDir, name+".json")
	
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("macro '%s' not found", name)
		}
		return nil, fmt.Errorf("failed to read macro file: %w", err)
	}

	var macro Macro
	if err := json.Unmarshal(data, &macro); err != nil {
		return nil, fmt.Errorf("failed to unmarshal macro: %w", err)
	}

	return &macro, nil
}

// EditMacro allows manual editing of a macro's actions.
func (mr *MacroRecorder) EditMacro(name string, actions []MacroAction) error {
	macro, err := mr.loadMacro(name)
	if err != nil {
		return err
	}

	macro.Actions = actions
	macro.Modified = time.Now()
	
	return mr.saveMacro(macro)
}

// GlobalMacroRecorder is a singleton macro recorder instance.
var GlobalMacroRecorder *MacroRecorder

// InitMacroRecorder initializes the global macro recorder.
func InitMacroRecorder(macrosDir string) error {
	var err error
	GlobalMacroRecorder, err = NewMacroRecorder(macrosDir)
	return err
}

// GetMacroRecorder returns the global macro recorder, initializing it if necessary.
func GetMacroRecorder() (*MacroRecorder, error) {
	if GlobalMacroRecorder == nil {
		if err := InitMacroRecorder(DefaultMacrosDir()); err != nil {
			return nil, err
		}
	}
	return GlobalMacroRecorder, nil
}

// MacroRecord starts recording a new macro.
func MacroRecord(name string) error {
	recorder, err := GetMacroRecorder()
	if err != nil {
		return err
	}
	return recorder.StartRecording(name)
}

// MacroStop stops recording and saves the current macro.
func MacroStop() error {
	recorder, err := GetMacroRecorder()
	if err != nil {
		return err
	}
	return recorder.StopRecording()
}

// MacroPlay plays a recorded macro.
func MacroPlay(name string) error {
	recorder, err := GetMacroRecorder()
	if err != nil {
		return err
	}
	return recorder.PlayMacro(name)
}

// MacroList returns a list of all available macros.
func MacroList() ([]string, error) {
	recorder, err := GetMacroRecorder()
	if err != nil {
		return nil, err
	}
	return recorder.ListMacros()
}

// MacroDelete deletes a macro.
func MacroDelete(name string) error {
	recorder, err := GetMacroRecorder()
	if err != nil {
		return err
	}
	return recorder.DeleteMacro(name)
}

// MacroGet returns a macro by name.
func MacroGet(name string) (*Macro, error) {
	recorder, err := GetMacroRecorder()
	if err != nil {
		return nil, err
	}
	return recorder.GetMacro(name)
}

// MacroSetSpeed sets the global playback speed.
func MacroSetSpeed(speed float64) {
	recorder, err := GetMacroRecorder()
	if err != nil {
		macroError.Printf("Failed to initialize macro recorder: %v\n", err)
		return
	}
	recorder.SetPlaybackSpeed(speed)
}

// MacroEdit edits a macro's actions.
func MacroEdit(name string, actions []MacroAction) error {
	recorder, err := GetMacroRecorder()
	if err != nil {
		return err
	}
	return recorder.EditMacro(name, actions)
}

// PrintMacroInfo displays information about a macro.
func PrintMacroInfo(name string) error {
	macro, err := MacroGet(name)
	if err != nil {
		return err
	}

	macroColor.Printf("Macro: %s\n", macro.Name)
	macroColor.Printf("  Created: %s\n", macro.Created.Format("2006-01-02 15:04:05"))
	macroColor.Printf("  Modified: %s\n", macro.Modified.Format("2006-01-02 15:04:05"))
	macroColor.Printf("  Actions: %d\n", len(macro.Actions))
	macroColor.Printf("  Speed: %.2fx\n", macro.Speed)
	
	if len(macro.Actions) > 0 {
		macroColor.Println("  Actions:")
		for i, action := range macro.Actions {
			macroColor.Printf("    %d. %s\n", i+1, formatAction(action))
		}
	}
	
	return nil
}

// formatAction formats a macro action for display.
func formatAction(action MacroAction) string {
	switch action.Type {
	case "click":
		return fmt.Sprintf("Click at (%d, %d) with %s", action.X, action.Y, action.Button)
	case "keypress":
		return fmt.Sprintf("Press key: %s", action.Key)
	case "type":
		return fmt.Sprintf("Type: %s", action.Text)
	case "move":
		return fmt.Sprintf("Move to (%d, %d)", action.X, action.Y)
	case "wait":
		return fmt.Sprintf("Wait %dms", action.Duration)
	case "run":
		return fmt.Sprintf("Run: %s", action.Text)
	default:
		return fmt.Sprintf("Unknown: %s", action.Type)
	}
}

// AddRecordedAction adds an action to the current recording (for external use).
func AddRecordedAction(actionType, details string) error {
	recorder, err := GetMacroRecorder()
	if err != nil {
		return err
	}
	
	// Parse the details based on action type
	action := MacroAction{Type: actionType}
	
	switch actionType {
	case "click":
		// details format: "x,y,button"
		parts := strings.Split(details, ",")
		if len(parts) >= 3 {
			action.X, _ = strconv.Atoi(parts[0])
			action.Y, _ = strconv.Atoi(parts[1])
			action.Button = parts[2]
		}
	case "keypress":
		action.Key = details
	case "type":
		action.Text = details
	case "move":
		parts := strings.Split(details, ",")
		if len(parts) >= 2 {
			action.X, _ = strconv.Atoi(parts[0])
			action.Y, _ = strconv.Atoi(parts[1])
		}
	case "wait":
		action.Duration, _ = strconv.Atoi(details)
	case "run":
		action.Text = details
	}
	
	return recorder.AddAction(action)
}

// IsRecording returns whether a macro is currently being recorded.
func IsRecording() bool {
	recorder, err := GetMacroRecorder()
	if err != nil {
		return false
	}
	return recorder.IsRecording()
}

// IsRecording returns whether the recorder is currently recording.
func (mr *MacroRecorder) IsRecording() bool {
	mr.mu.Lock()
	defer mr.mu.Unlock()
	return mr.isRecording
}

// GetCurrentMacroName returns the name of the currently recording macro.
func (mr *MacroRecorder) GetCurrentMacroName() string {
	mr.mu.Lock()
	defer mr.mu.Unlock()
	if mr.currentMacro != nil {
		return mr.currentMacro.Name
	}
	return ""
}

// GetCurrentMacroName returns the name of the currently recording macro (global).
func GetCurrentMacroName() string {
	recorder, err := GetMacroRecorder()
	if err != nil {
		return ""
	}
	return recorder.GetCurrentMacroName()
}

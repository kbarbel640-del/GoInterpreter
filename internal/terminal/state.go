// Package terminal provides state management for the REPL.
package terminal

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/fatih/color"
)

var (
	stateColor = color.New(color.FgHiCyan)
	stateError = color.New(color.FgRed)
	stateSuccess = color.New(color.FgGreen)
)

// StateManager handles persistent state storage for the REPL.
type StateManager struct {
	filePath string
	data     map[string]string
}

// NewStateManager creates a new state manager with the given file path.
func NewStateManager(filePath string) (*StateManager, error) {
	sm := &StateManager{
		filePath: filePath,
		data:     make(map[string]string),
	}

	// Load existing state if file exists
	if _, err := os.Stat(filePath); err == nil {
		if err := sm.load(); err != nil {
			return nil, fmt.Errorf("failed to load state: %w", err)
		}
	}

	return sm, nil
}

// DefaultStatePath returns the default path for state storage.
func DefaultStatePath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ".gointerpreter_state.json"
	}
	return filepath.Join(home, ".gointerpreter_state.json")
}

// Save saves a key-value pair to the state.
func (sm *StateManager) Save(key, value string) error {
	sm.data[key] = value
	return sm.persist()
}

// Load retrieves a value by key from the state.
func (sm *StateManager) Load(key string) (string, bool) {
	value, exists := sm.data[key]
	return value, exists
}

// Delete removes a key from the state.
func (sm *StateManager) Delete(key string) error {
	delete(sm.data, key)
	return sm.persist()
}

// List returns all key-value pairs in the state.
func (sm *StateManager) List() map[string]string {
	return sm.data
}

// Clear removes all data from the state.
func (sm *StateManager) Clear() error {
	sm.data = make(map[string]string)
	return sm.persist()
}

// persist saves the state to disk.
func (sm *StateManager) persist() error {
	data, err := json.MarshalIndent(sm.data, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal state: %w", err)
	}

	// Create directory if it doesn't exist
	dir := filepath.Dir(sm.filePath)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create directory: %w", err)
		}
	}

	if err := os.WriteFile(sm.filePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write state file: %w", err)
	}

	return nil
}

// load loads the state from disk.
func (sm *StateManager) load() error {
	data, err := os.ReadFile(sm.filePath)
	if err != nil {
		return fmt.Errorf("failed to read state file: %w", err)
	}

	if err := json.Unmarshal(data, &sm.data); err != nil {
		return fmt.Errorf("failed to unmarshal state: %w", err)
	}

	return nil
}

// GlobalStateManager is a singleton state manager instance.
var GlobalStateManager *StateManager

// InitStateManager initializes the global state manager.
func InitStateManager(filePath string) error {
	var err error
	GlobalStateManager, err = NewStateManager(filePath)
	return err
}

// GetStateManager returns the global state manager, initializing it if necessary.
func GetStateManager() (*StateManager, error) {
	if GlobalStateManager == nil {
		if err := InitStateManager(DefaultStatePath()); err != nil {
			return nil, err
		}
	}
	return GlobalStateManager, nil
}

// StateSave saves a key-value pair to the global state.
func StateSave(key, value string) error {
	sm, err := GetStateManager()
	if err != nil {
		return err
	}
	return sm.Save(key, value)
}

// StateLoad retrieves a value by key from the global state.
func StateLoad(key string) (string, bool, error) {
	sm, err := GetStateManager()
	if err != nil {
		return "", false, err
	}
	value, exists := sm.Load(key)
	return value, exists, nil
}

// StateDelete removes a key from the global state.
func StateDelete(key string) error {
	sm, err := GetStateManager()
	if err != nil {
		return err
	}
	return sm.Delete(key)
}

// StateList returns all key-value pairs in the global state.
func StateList() (map[string]string, error) {
	sm, err := GetStateManager()
	if err != nil {
		return nil, err
	}
	return sm.List(), nil
}

// StateClear removes all data from the global state.
func StateClear() error {
	sm, err := GetStateManager()
	if err != nil {
		return err
	}
	return sm.Clear()
}

// PrintState displays the current state in a formatted way.
func PrintState() error {
	data, err := StateList()
	if err != nil {
		return err
	}

	if len(data) == 0 {
		stateColor.Println("State is empty.")
		return nil
	}

	stateColor.Println("Current State:")
	for key, value := range data {
		stateSuccess.Printf("  %s = %s\n", key, value)
	}
	return nil
}

// NamespaceStateSave saves a value with a namespace prefix.
func NamespaceStateSave(namespace, key, value string) error {
	fullKey := fmt.Sprintf("%s:%s", namespace, key)
	return StateSave(fullKey, value)
}

// NamespaceStateLoad loads a value with a namespace prefix.
func NamespaceStateLoad(namespace, key string) (string, bool, error) {
	fullKey := fmt.Sprintf("%s:%s", namespace, key)
	value, exists, err := StateLoad(fullKey)
	return value, exists, err
}

// NamespaceStateList lists all keys in a namespace.
func NamespaceStateList(namespace string) (map[string]string, error) {
	data, err := StateList()
	if err != nil {
		return nil, err
	}

	result := make(map[string]string)
	prefix := namespace + ":"
	for key, value := range data {
		if strings.HasPrefix(key, prefix) {
			suffix := strings.TrimPrefix(key, prefix)
			result[suffix] = value
		}
	}
	return result, nil
}

// NamespaceStateClear clears all keys in a namespace.
func NamespaceStateClear(namespace string) error {
	data, err := StateList()
	if err != nil {
		return err
	}

	prefix := namespace + ":"
	for key := range data {
		if strings.HasPrefix(key, prefix) {
			if err := StateDelete(key); err != nil {
				return err
			}
		}
	}
	return nil
}

// Package memory provides an embedded SQLite memory system for GoInterpreter.
package memory

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
)

const (
	// Insert or replace a macro.
	insertMacro = `
		INSERT INTO macros (name, description, commands, trigger)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(name) DO UPDATE SET
			description = excluded.description,
			commands = excluded.commands,
			trigger = excluded.trigger
		RETURNING id, name, description, commands, trigger, usage_count, created_at
	`

	// Select a macro by name.
	selectMacroByName = `
		SELECT id, name, description, commands, trigger, usage_count, created_at
		FROM macros
		WHERE name = ?
	`

	// List all macros ordered by usage count.
	listMacros = `
		SELECT id, name, description, commands, trigger, usage_count, created_at
		FROM macros
		ORDER BY usage_count DESC, name ASC
	`

	// Increment macro usage count.
	incrementMacroUsage = `
		UPDATE macros
		SET usage_count = usage_count + 1
		WHERE id = ?
	`
)

// SaveMacro saves a macro. If a macro with the same name exists, it is updated.
func (s *SQLiteStore) SaveMacro(ctx context.Context, name, description string, commands []string, trigger string) (*Macro, error) {
	commandsJSON, err := json.Marshal(commands)
	if err != nil {
		return nil, fmt.Errorf("marshal commands: %w", err)
	}

	var macro Macro
	var descriptionNull, triggerNull sql.NullString
	var commandsStr string

	err = s.db.QueryRowContext(ctx, insertMacro,
		name, description, string(commandsJSON), trigger,
	).Scan(
		&macro.ID, &macro.Name, &descriptionNull,
		&commandsStr, &triggerNull, &macro.UsageCount, &macro.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("save macro: %w", err)
	}

	macro.Description = nullString(descriptionNull)
	macro.Trigger = nullString(triggerNull)

	if err := json.Unmarshal([]byte(commandsStr), &macro.Commands); err != nil {
		return nil, fmt.Errorf("unmarshal commands: %w", err)
	}

	return &macro, nil
}

// GetMacro retrieves a macro by its name.
func (s *SQLiteStore) GetMacro(ctx context.Context, name string) (*Macro, error) {
	var macro Macro
	var descriptionNull, triggerNull sql.NullString
	var commandsStr string

	err := s.db.QueryRowContext(ctx, selectMacroByName, name).Scan(
		&macro.ID, &macro.Name, &descriptionNull,
		&commandsStr, &triggerNull, &macro.UsageCount, &macro.CreatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("macro %q not found", name)
		}
		return nil, fmt.Errorf("get macro: %w", err)
	}

	macro.Description = nullString(descriptionNull)
	macro.Trigger = nullString(triggerNull)

	if err := json.Unmarshal([]byte(commandsStr), &macro.Commands); err != nil {
		return nil, fmt.Errorf("unmarshal commands: %w", err)
	}

	return &macro, nil
}

// ListMacros returns all macros ordered by usage count.
func (s *SQLiteStore) ListMacros(ctx context.Context) ([]Macro, error) {
	rows, err := s.db.QueryContext(ctx, listMacros)
	if err != nil {
		return nil, fmt.Errorf("list macros: %w", err)
	}
	defer rows.Close()

	var macros []Macro
	for rows.Next() {
		var macro Macro
		var descriptionNull, triggerNull sql.NullString
		var commandsStr string

		err := rows.Scan(
			&macro.ID, &macro.Name, &descriptionNull,
			&commandsStr, &triggerNull, &macro.UsageCount, &macro.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan macro: %w", err)
		}

		macro.Description = nullString(descriptionNull)
		macro.Trigger = nullString(triggerNull)

		if err := json.Unmarshal([]byte(commandsStr), &macro.Commands); err != nil {
			return nil, fmt.Errorf("unmarshal commands: %w", err)
		}

		macros = append(macros, macro)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate macros: %w", err)
	}

	return macros, nil
}

// IncrementMacroUsage increments the usage count of a macro.
func (s *SQLiteStore) IncrementMacroUsage(ctx context.Context, macroID int64) error {
	result, err := s.db.ExecContext(ctx, incrementMacroUsage, macroID)
	if err != nil {
		return fmt.Errorf("increment macro usage: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check rows affected: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("macro %d not found", macroID)
	}

	return nil
}

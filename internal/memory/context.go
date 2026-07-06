// Package memory provides an embedded SQLite memory system for GoInterpreter.
package memory

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
)

const (
	// Select top learnings relevant to a context.
	selectRelevantLearnings = `
		SELECT id, decision_id, pattern, context, weight, validated, invalidated, created_at, updated_at
		FROM learnings
		WHERE context LIKE ? OR pattern LIKE ?
		ORDER BY weight DESC
		LIMIT ?
	`

	// Select recent decisions relevant to a context.
	selectRelevantDecisions = `
		SELECT id, turn_id, session_id, decision_type, action, reasoning,
		       outcome, outcome_detail, relevance_score, feedback, created_at
		FROM decisions
		WHERE action LIKE ? OR reasoning LIKE ?
		ORDER BY created_at DESC
		LIMIT ?
	`

	// Select top macros by usage.
	selectTopMacros = `
		SELECT id, name, description, commands, trigger, usage_count, created_at
		FROM macros
		ORDER BY usage_count DESC
		LIMIT ?
	`
)

// GetRelevantContext returns context enrichment data for the LLM based on
// the current prompt. It retrieves top-weighted learnings and recent decisions
// that match keywords from the prompt.
func (s *SQLiteStore) GetRelevantContext(ctx context.Context, currentPrompt string, maxLearnings, maxDecisions int) (*RelevantContext, error) {
	if maxLearnings <= 0 {
		maxLearnings = 5
	}
	if maxDecisions <= 0 {
		maxDecisions = 5
	}

	// Extract keywords from the prompt for matching.
	keywords := extractKeywords(currentPrompt)
	var keywordPattern string
	if len(keywords) > 0 {
		keywordPattern = "%" + strings.Join(keywords, "%") + "%"
	} else {
		keywordPattern = "%" + currentPrompt + "%"
	}

	// Get relevant learnings.
	learnings, err := s.getRelevantLearnings(ctx, keywordPattern, maxLearnings)
	if err != nil {
		return nil, fmt.Errorf("get relevant learnings: %w", err)
	}

	// Get relevant decisions.
	decisions, err := s.getRelevantDecisions(ctx, keywordPattern, maxDecisions)
	if err != nil {
		return nil, fmt.Errorf("get relevant decisions: %w", err)
	}

	// Get top macros (always included, limited by maxDecisions).
	macros, err := s.getTopMacros(ctx, maxDecisions)
	if err != nil {
		return nil, fmt.Errorf("get top macros: %w", err)
	}

	return &RelevantContext{
		Learnings: learnings,
		Decisions: decisions,
		Macros:    macros,
	}, nil
}

// getRelevantLearnings retrieves learnings matching the keyword pattern.
func (s *SQLiteStore) getRelevantLearnings(ctx context.Context, pattern string, limit int) ([]Learning, error) {
	rows, err := s.db.QueryContext(ctx, selectRelevantLearnings, pattern, pattern, limit)
	if err != nil {
		return nil, fmt.Errorf("query relevant learnings: %w", err)
	}
	defer rows.Close()

	return scanLearnings(rows)
}

// getRelevantDecisions retrieves decisions matching the keyword pattern.
func (s *SQLiteStore) getRelevantDecisions(ctx context.Context, pattern string, limit int) ([]Decision, error) {
	rows, err := s.db.QueryContext(ctx, selectRelevantDecisions, pattern, pattern, limit)
	if err != nil {
		return nil, fmt.Errorf("query relevant decisions: %w", err)
	}
	defer rows.Close()

	return scanDecisions(rows)
}

// getTopMacros retrieves the most frequently used macros.
func (s *SQLiteStore) getTopMacros(ctx context.Context, limit int) ([]Macro, error) {
	rows, err := s.db.QueryContext(ctx, selectTopMacros, limit)
	if err != nil {
		return nil, fmt.Errorf("query top macros: %w", err)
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

// Package memory provides an embedded SQLite memory system for GoInterpreter.
package memory

import (
	"context"
	"database/sql"
	"fmt"
)

const (
	// Insert a new learning extracted from a decision.
	insertLearning = `
		INSERT INTO learnings (decision_id, pattern, context)
		VALUES (?, ?, ?)
		RETURNING id, decision_id, pattern, context, weight, validated, invalidated, created_at, updated_at
	`

	// Validate a learning: increment validated count and recalculate weight.
	validateLearning = `
		UPDATE learnings
		SET validated = validated + 1,
		    weight = 1.0 + ((validated + 1) * 0.5) - (invalidated * 0.3),
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`

	// Invalidate a learning: increment invalidated count and recalculate weight.
	invalidateLearning = `
		UPDATE learnings
		SET invalidated = invalidated + 1,
		    weight = 1.0 + (validated * 0.5) - ((invalidated + 1) * 0.3),
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`

	// Select learnings filtered by context (LIKE match).
	selectLearningsByContext = `
		SELECT id, decision_id, pattern, context, weight, validated, invalidated, created_at, updated_at
		FROM learnings
		WHERE context LIKE ?
		ORDER BY weight DESC, updated_at DESC
	`

	// Select top learnings by weight.
	selectTopLearnings = `
		SELECT id, decision_id, pattern, context, weight, validated, invalidated, created_at, updated_at
		FROM learnings
		ORDER BY weight DESC, updated_at DESC
		LIMIT ?
	`

	// Select a single learning by ID.
	selectLearningByID = `
		SELECT id, decision_id, pattern, context, weight, validated, invalidated, created_at, updated_at
		FROM learnings
		WHERE id = ?
	`

	// Insert into FTS5 index for a learning.
	insertLearningFTS = `
		INSERT INTO memory_fts (rowid, learning_pattern)
		VALUES (?, ?)
	`
)

// ExtractLearning extracts a learning pattern from a decision.
func (s *SQLiteStore) ExtractLearning(ctx context.Context, decisionID int64, pattern, context string) (*Learning, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin learning transaction: %w", err)
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	var learning Learning
	var contextNull sql.NullString

	err = tx.QueryRowContext(ctx, insertLearning,
		decisionID, pattern, context,
	).Scan(
		&learning.ID, &learning.DecisionID, &learning.Pattern,
		&contextNull, &learning.Weight, &learning.Validated,
		&learning.Invalidated, &learning.CreatedAt, &learning.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("insert learning: %w", err)
	}

	learning.Context = nullString(contextNull)

	// Index in FTS5 for searchability.
	// Use a large offset for learning rowids to avoid conflicts with decisions.
	ftsRowID := learning.ID + 1000000000
	if _, err = tx.ExecContext(ctx, insertLearningFTS,
		ftsRowID, pattern,
	); err != nil {
		return nil, fmt.Errorf("index learning in FTS5: %w", err)
	}

	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit learning transaction: %w", err)
	}

	return &learning, nil
}

// ValidateLearning increments the validation count and recalculates weight.
// Weight formula: weight = 1.0 + (validated * 0.5) - (invalidated * 0.3)
func (s *SQLiteStore) ValidateLearning(ctx context.Context, learningID int64) error {
	result, err := s.db.ExecContext(ctx, validateLearning, learningID)
	if err != nil {
		return fmt.Errorf("validate learning: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check rows affected: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("learning %d not found", learningID)
	}

	return nil
}

// InvalidateLearning increments the invalidation count and recalculates weight.
func (s *SQLiteStore) InvalidateLearning(ctx context.Context, learningID int64) error {
	result, err := s.db.ExecContext(ctx, invalidateLearning, learningID)
	if err != nil {
		return fmt.Errorf("invalidate learning: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check rows affected: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("learning %d not found", learningID)
	}

	return nil
}

// GetLearnings retrieves learnings filtered by context.
// An empty contextFilter returns all learnings.
func (s *SQLiteStore) GetLearnings(ctx context.Context, contextFilter string) ([]Learning, error) {
	var rows *sql.Rows
	var err error

	if contextFilter != "" {
		rows, err = s.db.QueryContext(ctx, selectLearningsByContext, "%"+contextFilter+"%")
	} else {
		// No filter: select all learnings ordered by weight.
		rows, err = s.db.QueryContext(ctx, selectTopLearnings, 10000)
	}
	if err != nil {
		return nil, fmt.Errorf("get learnings: %w", err)
	}
	defer rows.Close()

	return scanLearnings(rows)
}

// GetTopLearnings returns the top N learnings ordered by weight.
func (s *SQLiteStore) GetTopLearnings(ctx context.Context, limit int) ([]Learning, error) {
	if limit <= 0 {
		limit = 10
	}

	rows, err := s.db.QueryContext(ctx, selectTopLearnings, limit)
	if err != nil {
		return nil, fmt.Errorf("get top learnings: %w", err)
	}
	defer rows.Close()

	return scanLearnings(rows)
}

// GetLearning retrieves a single learning by ID (internal helper).
func (s *SQLiteStore) getLearning(ctx context.Context, learningID int64) (*Learning, error) {
	var learning Learning
	var contextNull sql.NullString

	err := s.db.QueryRowContext(ctx, selectLearningByID, learningID).Scan(
		&learning.ID, &learning.DecisionID, &learning.Pattern,
		&contextNull, &learning.Weight, &learning.Validated,
		&learning.Invalidated, &learning.CreatedAt, &learning.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("learning %d not found", learningID)
		}
		return nil, fmt.Errorf("get learning: %w", err)
	}

	learning.Context = nullString(contextNull)

	return &learning, nil
}

// scanLearnings scans learning rows into a slice of Learning.
func scanLearnings(rows *sql.Rows) ([]Learning, error) {
	var learnings []Learning
	for rows.Next() {
		var learning Learning
		var contextNull sql.NullString

		err := rows.Scan(
			&learning.ID, &learning.DecisionID, &learning.Pattern,
			&contextNull, &learning.Weight, &learning.Validated,
			&learning.Invalidated, &learning.CreatedAt, &learning.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan learning: %w", err)
		}

		learning.Context = nullString(contextNull)
		learnings = append(learnings, learning)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate learnings: %w", err)
	}

	return learnings, nil
}

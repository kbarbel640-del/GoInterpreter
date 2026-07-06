// Package memory provides an embedded SQLite memory system for GoInterpreter.
package memory

import (
	"context"
	"database/sql"
	"fmt"
)

const (
	// Insert a new decision.
	insertDecision = `
		INSERT INTO decisions (turn_id, session_id, decision_type, action, reasoning)
		VALUES (?, ?, ?, ?, ?)
		RETURNING id, turn_id, session_id, decision_type, action, reasoning, relevance_score, created_at
	`

	// Update decision outcome fields.
	updateDecisionOutcome = `
		UPDATE decisions
		SET outcome = ?, outcome_detail = ?, feedback = ?
		WHERE id = ?
	`

	// Update decision relevance score.
	updateDecisionScore = `
		UPDATE decisions
		SET relevance_score = ?
		WHERE id = ?
	`

	// Select all decisions for a session.
	selectDecisionsBySession = `
		SELECT id, turn_id, session_id, decision_type, action, reasoning,
		       outcome, outcome_detail, relevance_score, feedback, created_at
		FROM decisions
		WHERE session_id = ?
		ORDER BY created_at DESC
	`

	// Select a single decision by ID.
	selectDecisionByID = `
		SELECT id, turn_id, session_id, decision_type, action, reasoning,
		       outcome, outcome_detail, relevance_score, feedback, created_at
		FROM decisions
		WHERE id = ?
	`

	// Insert into FTS5 index for a decision.
	insertDecisionFTS = `
		INSERT INTO memory_fts (rowid, reasoning_text, action_text)
		VALUES (?, ?, ?)
	`
)

// RecordDecision records a new decision (the WHY) for a given turn.
func (s *SQLiteStore) RecordDecision(ctx context.Context, turnID, sessionID int64, decisionType, action, reasoning string) (*Decision, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin decision transaction: %w", err)
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	var decision Decision
	err = tx.QueryRowContext(ctx, insertDecision,
		turnID, sessionID, decisionType, action, reasoning,
	).Scan(
		&decision.ID, &decision.TurnID, &decision.SessionID,
		&decision.DecisionType, &decision.Action, &decision.Reasoning,
		&decision.RelevanceScore, &decision.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("insert decision: %w", err)
	}

	// Index in FTS5 for searchability.
	if _, err = tx.ExecContext(ctx, insertDecisionFTS,
		decision.ID, reasoning, action,
	); err != nil {
		return nil, fmt.Errorf("index decision in FTS5: %w", err)
	}

	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit decision transaction: %w", err)
	}

	return &decision, nil
}

// UpdateDecisionOutcome updates the outcome fields of a decision.
func (s *SQLiteStore) UpdateDecisionOutcome(ctx context.Context, decisionID int64, outcome, outcomeDetail, feedback string) error {
	result, err := s.db.ExecContext(ctx, updateDecisionOutcome,
		outcome, outcomeDetail, feedback, decisionID,
	)
	if err != nil {
		return fmt.Errorf("update decision outcome: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check rows affected: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("decision %d not found", decisionID)
	}

	return nil
}

// ScoreDecision updates the relevance score of a decision.
func (s *SQLiteStore) ScoreDecision(ctx context.Context, decisionID int64, relevance float64) error {
	result, err := s.db.ExecContext(ctx, updateDecisionScore, relevance, decisionID)
	if err != nil {
		return fmt.Errorf("score decision: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check rows affected: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("decision %d not found", decisionID)
	}

	return nil
}

// GetDecisions retrieves all decisions for a session.
func (s *SQLiteStore) GetDecisions(ctx context.Context, sessionID int64) ([]Decision, error) {
	rows, err := s.db.QueryContext(ctx, selectDecisionsBySession, sessionID)
	if err != nil {
		return nil, fmt.Errorf("get decisions: %w", err)
	}
	defer rows.Close()

	return scanDecisions(rows)
}

// GetDecision retrieves a single decision by ID.
func (s *SQLiteStore) GetDecision(ctx context.Context, decisionID int64) (*Decision, error) {
	var decision Decision
	var outcome, outcomeDetail, feedback sql.NullString

	err := s.db.QueryRowContext(ctx, selectDecisionByID, decisionID).Scan(
		&decision.ID, &decision.TurnID, &decision.SessionID,
		&decision.DecisionType, &decision.Action, &decision.Reasoning,
		&outcome, &outcomeDetail, &decision.RelevanceScore, &feedback,
		&decision.CreatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("decision %d not found", decisionID)
		}
		return nil, fmt.Errorf("get decision: %w", err)
	}

	decision.Outcome = nullString(outcome)
	decision.OutcomeDetail = nullString(outcomeDetail)
	decision.Feedback = nullString(feedback)

	return &decision, nil
}

// scanDecisions scans decision rows into a slice of Decision.
func scanDecisions(rows *sql.Rows) ([]Decision, error) {
	var decisions []Decision
	for rows.Next() {
		var decision Decision
		var outcome, outcomeDetail, feedback sql.NullString

		err := rows.Scan(
			&decision.ID, &decision.TurnID, &decision.SessionID,
			&decision.DecisionType, &decision.Action, &decision.Reasoning,
			&outcome, &outcomeDetail, &decision.RelevanceScore, &feedback,
			&decision.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan decision: %w", err)
		}

		decision.Outcome = nullString(outcome)
		decision.OutcomeDetail = nullString(outcomeDetail)
		decision.Feedback = nullString(feedback)
		decisions = append(decisions, decision)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate decisions: %w", err)
	}

	return decisions, nil
}

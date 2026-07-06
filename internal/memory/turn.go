// Package memory provides an embedded SQLite memory system for GoInterpreter.
package memory

import (
	"context"
	"database/sql"
	"fmt"
)

const (
	// Get the next turn number for a session.
	selectNextTurnNumber = `
		SELECT COALESCE(MAX(turn_number), 0) + 1
		FROM turns
		WHERE session_id = ?
	`

	// Insert a new turn.
	insertTurn = `
		INSERT INTO turns (session_id, turn_number, role, content, tool_calls, tool_results, tokens_used)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		RETURNING id, session_id, turn_number, role, content, tool_calls, tool_results, tokens_used, created_at
	`

	// Select all turns for a session ordered by turn number.
	selectTurnsBySession = `
		SELECT id, session_id, turn_number, role, content, tool_calls, tool_results, tokens_used, created_at
		FROM turns
		WHERE session_id = ?
		ORDER BY turn_number ASC
	`
)

// RecordTurn records a single turn in a session. The turn_number is
// auto-incremented per session.
func (s *SQLiteStore) RecordTurn(ctx context.Context, sessionID int64, role, content string, toolCalls, toolResults []byte, tokens int) (*Turn, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin turn transaction: %w", err)
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	// Get the next turn number for this session.
	var turnNumber int
	err = tx.QueryRowContext(ctx, selectNextTurnNumber, sessionID).Scan(&turnNumber)
	if err != nil {
		return nil, fmt.Errorf("get next turn number: %w", err)
	}

	// Insert the turn.
	var turn Turn
	var toolCallsNull, toolResultsNull sql.NullString
	var tokensNull sql.NullInt64

	err = tx.QueryRowContext(ctx, insertTurn,
		sessionID, turnNumber, role, content,
		toNullStringBytes(toolCalls), toNullStringBytes(toolResults),
		toNullInt64(tokens),
	).Scan(
		&turn.ID, &turn.SessionID, &turn.TurnNumber, &turn.Role,
		&turn.Content, &toolCallsNull, &toolResultsNull, &tokensNull, &turn.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("insert turn: %w", err)
	}

	turn.ToolCalls = fromNullStringBytes(toolCallsNull)
	turn.ToolResults = fromNullStringBytes(toolResultsNull)
	if tokensNull.Valid {
		turn.TokensUsed = int(tokensNull.Int64)
	}

	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit turn transaction: %w", err)
	}

	return &turn, nil
}

// GetTurns retrieves all turns for a given session ordered by turn number.
func (s *SQLiteStore) GetTurns(ctx context.Context, sessionID int64) ([]Turn, error) {
	rows, err := s.db.QueryContext(ctx, selectTurnsBySession, sessionID)
	if err != nil {
		return nil, fmt.Errorf("get turns: %w", err)
	}
	defer rows.Close()

	var turns []Turn
	for rows.Next() {
		var turn Turn
		var toolCallsNull, toolResultsNull sql.NullString
		var tokensNull sql.NullInt64

		err := rows.Scan(
			&turn.ID, &turn.SessionID, &turn.TurnNumber, &turn.Role,
			&turn.Content, &toolCallsNull, &toolResultsNull, &tokensNull, &turn.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan turn: %w", err)
		}

		turn.ToolCalls = fromNullStringBytes(toolCallsNull)
		turn.ToolResults = fromNullStringBytes(toolResultsNull)
		if tokensNull.Valid {
			turn.TokensUsed = int(tokensNull.Int64)
		}
		turns = append(turns, turn)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate turns: %w", err)
	}

	return turns, nil
}

// toNullStringBytes converts a byte slice to sql.NullString.
func toNullStringBytes(b []byte) sql.NullString {
	if len(b) == 0 {
		return sql.NullString{Valid: false}
	}
	return sql.NullString{String: string(b), Valid: true}
}

// fromNullStringBytes converts a sql.NullString to a byte slice.
func fromNullStringBytes(ns sql.NullString) []byte {
	if ns.Valid {
		return []byte(ns.String)
	}
	return nil
}

// toNullInt64 converts an int to sql.NullInt64.
func toNullInt64(v int) sql.NullInt64 {
	if v == 0 {
		return sql.NullInt64{Valid: false}
	}
	return sql.NullInt64{Int64: int64(v), Valid: true}
}

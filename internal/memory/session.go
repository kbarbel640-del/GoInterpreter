// Package memory provides an embedded SQLite memory system for GoInterpreter.
package memory

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
)

const (
	// Insert a new session and return its ID.
	insertSession = `
		INSERT INTO sessions (uuid, provider, model, project)
		VALUES (?, ?, ?, ?)
		RETURNING id, uuid, started_at, provider, model, project
	`

	// End a session by setting ended_at.
	endSession = `
		UPDATE sessions
		SET ended_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`

	// Select a session by ID.
	selectSessionByID = `
		SELECT id, uuid, started_at, ended_at, provider, model, description, project
		FROM sessions
		WHERE id = ?
	`

	// List recent sessions ordered by start time descending.
	listSessions = `
		SELECT id, uuid, started_at, ended_at, provider, model, description, project
		FROM sessions
		ORDER BY started_at DESC
		LIMIT ?
	`
)

// StartSession creates a new session with a generated UUID.
func (s *SQLiteStore) StartSession(ctx context.Context, provider, model, project string) (*Session, error) {
	sessionUUID := uuid.New().String()

	var sess Session
	var endedAt sql.NullTime
	var description sql.NullString

	err := s.db.QueryRowContext(ctx, insertSession,
		sessionUUID, provider, model, project,
	).Scan(
		&sess.ID, &sess.UUID, &sess.StartedAt,
		&sess.Provider, &sess.Model, &sess.Project,
	)
	if err != nil {
		return nil, fmt.Errorf("insert session: %w", err)
	}

	sess.EndedAt = nullTime(endedAt)
	sess.Description = nullString(description)

	return &sess, nil
}

// EndSession marks a session as ended by setting its ended_at timestamp.
func (s *SQLiteStore) EndSession(ctx context.Context, sessionID int64) error {
	result, err := s.db.ExecContext(ctx, endSession, sessionID)
	if err != nil {
		return fmt.Errorf("end session: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check rows affected: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("session %d not found", sessionID)
	}

	return nil
}

// GetSession retrieves a session by its ID.
func (s *SQLiteStore) GetSession(ctx context.Context, sessionID int64) (*Session, error) {
	var sess Session
	var endedAt sql.NullTime
	var description sql.NullString

	err := s.db.QueryRowContext(ctx, selectSessionByID, sessionID).Scan(
		&sess.ID, &sess.UUID, &sess.StartedAt, &endedAt,
		&sess.Provider, &sess.Model, &description, &sess.Project,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("session %d not found", sessionID)
		}
		return nil, fmt.Errorf("get session: %w", err)
	}

	sess.EndedAt = nullTime(endedAt)
	sess.Description = nullString(description)

	return &sess, nil
}

// ListSessions returns the most recent sessions up to the given limit.
func (s *SQLiteStore) ListSessions(ctx context.Context, limit int) ([]Session, error) {
	if limit <= 0 {
		limit = 100
	}

	rows, err := s.db.QueryContext(ctx, listSessions, limit)
	if err != nil {
		return nil, fmt.Errorf("list sessions: %w", err)
	}
	defer rows.Close()

	var sessions []Session
	for rows.Next() {
		var sess Session
		var endedAt sql.NullTime
		var description sql.NullString

		err := rows.Scan(
			&sess.ID, &sess.UUID, &sess.StartedAt, &endedAt,
			&sess.Provider, &sess.Model, &description, &sess.Project,
		)
		if err != nil {
			return nil, fmt.Errorf("scan session: %w", err)
		}

		sess.EndedAt = nullTime(endedAt)
		sess.Description = nullString(description)
		sessions = append(sessions, sess)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate sessions: %w", err)
	}

	return sessions, nil
}

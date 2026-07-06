// Package memory provides an embedded SQLite memory system for GoInterpreter.
package memory

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
)

const (
	// Insert a context snapshot.
	insertSnapshot = `
		INSERT INTO context_snapshots (session_id, git_branch, git_commit, working_dir, env_vars, active_config)
		VALUES (?, ?, ?, ?, ?, ?)
		RETURNING id, session_id, git_branch, git_commit, working_dir, env_vars, active_config, captured_at
	`

	// Select snapshots for a session.
	selectSnapshotsBySession = `
		SELECT id, session_id, git_branch, git_commit, working_dir, env_vars, active_config, captured_at
		FROM context_snapshots
		WHERE session_id = ?
		ORDER BY captured_at DESC, id DESC
	`
)

// SnapshotContext captures the current project context.
func (s *SQLiteStore) SnapshotContext(ctx context.Context, sessionID int64, gitBranch, gitCommit, workingDir string, envVars, config map[string]string) (*ContextSnapshot, error) {
	envVarsJSON, err := json.Marshal(envVars)
	if err != nil {
		return nil, fmt.Errorf("marshal env vars: %w", err)
	}

	configJSON, err := json.Marshal(config)
	if err != nil {
		return nil, fmt.Errorf("marshal config: %w", err)
	}

	var snapshot ContextSnapshot
	var gitBranchNull, gitCommitNull, workingDirNull sql.NullString
	var envVarsStr, configStr string

	err = s.db.QueryRowContext(ctx, insertSnapshot,
		sessionID, gitBranch, gitCommit, workingDir,
		string(envVarsJSON), string(configJSON),
	).Scan(
		&snapshot.ID, &snapshot.SessionID,
		&gitBranchNull, &gitCommitNull, &workingDirNull,
		&envVarsStr, &configStr, &snapshot.CapturedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("insert snapshot: %w", err)
	}

	snapshot.GitBranch = nullString(gitBranchNull)
	snapshot.GitCommit = nullString(gitCommitNull)
	snapshot.WorkingDir = nullString(workingDirNull)

	if err := json.Unmarshal([]byte(envVarsStr), &snapshot.EnvVars); err != nil {
		return nil, fmt.Errorf("unmarshal env vars: %w", err)
	}
	if err := json.Unmarshal([]byte(configStr), &snapshot.ActiveConfig); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}

	return &snapshot, nil
}

// GetSnapshots retrieves all context snapshots for a session.
func (s *SQLiteStore) GetSnapshots(ctx context.Context, sessionID int64) ([]ContextSnapshot, error) {
	rows, err := s.db.QueryContext(ctx, selectSnapshotsBySession, sessionID)
	if err != nil {
		return nil, fmt.Errorf("get snapshots: %w", err)
	}
	defer rows.Close()

	var snapshots []ContextSnapshot
	for rows.Next() {
		var snapshot ContextSnapshot
		var gitBranchNull, gitCommitNull, workingDirNull sql.NullString
		var envVarsStr, configStr string

		err := rows.Scan(
			&snapshot.ID, &snapshot.SessionID,
			&gitBranchNull, &gitCommitNull, &workingDirNull,
			&envVarsStr, &configStr, &snapshot.CapturedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan snapshot: %w", err)
		}

		snapshot.GitBranch = nullString(gitBranchNull)
		snapshot.GitCommit = nullString(gitCommitNull)
		snapshot.WorkingDir = nullString(workingDirNull)

		if err := json.Unmarshal([]byte(envVarsStr), &snapshot.EnvVars); err != nil {
			return nil, fmt.Errorf("unmarshal env vars: %w", err)
		}
		if err := json.Unmarshal([]byte(configStr), &snapshot.ActiveConfig); err != nil {
			return nil, fmt.Errorf("unmarshal config: %w", err)
		}

		snapshots = append(snapshots, snapshot)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate snapshots: %w", err)
	}

	return snapshots, nil
}

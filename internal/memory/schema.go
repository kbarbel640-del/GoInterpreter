// Package memory provides an embedded SQLite memory system for GoInterpreter.
// It stores what happened, why it happened, and what was learned.
package memory

import (
	"context"
	"database/sql"
	"fmt"
)

// SchemaVersion is the current database schema version.
// Increment this when making breaking schema changes.
const SchemaVersion = 1

// SQL statements for creating the database schema.
const (
	createSchemaMigrationsTable = `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version INTEGER PRIMARY KEY,
			applied_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);
	`

	createSessionsTable = `
		CREATE TABLE IF NOT EXISTS sessions (
			id          INTEGER PRIMARY KEY AUTOINCREMENT,
			uuid        TEXT UNIQUE NOT NULL,
			started_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
			ended_at    DATETIME,
			provider    TEXT,
			model       TEXT,
			description TEXT,
			project     TEXT
		);
	`

	createTurnsTable = `
		CREATE TABLE IF NOT EXISTS turns (
			id           INTEGER PRIMARY KEY AUTOINCREMENT,
			session_id   INTEGER NOT NULL REFERENCES sessions(id),
			turn_number  INTEGER NOT NULL,
			role         TEXT NOT NULL CHECK(role IN ('user','assistant','system','tool')),
			content      TEXT NOT NULL,
			tool_calls   TEXT,
			tool_results TEXT,
			tokens_used  INTEGER,
			created_at   DATETIME DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(session_id, turn_number)
		);
	`

	createDecisionsTable = `
		CREATE TABLE IF NOT EXISTS decisions (
			id              INTEGER PRIMARY KEY AUTOINCREMENT,
			turn_id         INTEGER NOT NULL REFERENCES turns(id),
			session_id      INTEGER NOT NULL REFERENCES sessions(id),
			decision_type   TEXT NOT NULL CHECK(decision_type IN ('tool_call','code_execution','model_switch','config_change','strategy','other')),
			action          TEXT NOT NULL,
			reasoning       TEXT NOT NULL,
			outcome         TEXT,
			outcome_detail  TEXT,
			relevance_score REAL DEFAULT 0.5,
			feedback        TEXT,
			created_at      DATETIME DEFAULT CURRENT_TIMESTAMP
		);
	`

	createLearningsTable = `
		CREATE TABLE IF NOT EXISTS learnings (
			id           INTEGER PRIMARY KEY AUTOINCREMENT,
			decision_id  INTEGER REFERENCES decisions(id),
			pattern      TEXT NOT NULL,
			context      TEXT,
			weight       REAL DEFAULT 1.0,
			validated    INTEGER DEFAULT 0,
			invalidated  INTEGER DEFAULT 0,
			created_at   DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at   DATETIME DEFAULT CURRENT_TIMESTAMP
		);
	`

	createMacrosTable = `
		CREATE TABLE IF NOT EXISTS macros (
			id          INTEGER PRIMARY KEY AUTOINCREMENT,
			name        TEXT UNIQUE NOT NULL,
			description TEXT,
			commands    TEXT NOT NULL,
			trigger     TEXT,
			usage_count INTEGER DEFAULT 0,
			created_at  DATETIME DEFAULT CURRENT_TIMESTAMP
		);
	`

	createContextSnapshotsTable = `
		CREATE TABLE IF NOT EXISTS context_snapshots (
			id           INTEGER PRIMARY KEY AUTOINCREMENT,
			session_id   INTEGER NOT NULL REFERENCES sessions(id),
			git_branch   TEXT,
			git_commit   TEXT,
			working_dir  TEXT,
			env_vars     TEXT,
			active_config TEXT,
			captured_at  DATETIME DEFAULT CURRENT_TIMESTAMP
		);
	`

	createFTS5Table = `
		CREATE VIRTUAL TABLE IF NOT EXISTS memory_fts USING fts5(
			content = '',
			reasoning_text,
			learning_pattern,
			action_text
		);
	`

	// Index for faster queries.
	createTurnsIndex = `
		CREATE INDEX IF NOT EXISTS idx_turns_session ON turns(session_id);
	`

	createDecisionsIndex = `
		CREATE INDEX IF NOT EXISTS idx_decisions_session ON decisions(session_id);
	`

	createDecisionsTurnIndex = `
		CREATE INDEX IF NOT EXISTS idx_decisions_turn ON decisions(turn_id);
	`

	createLearningsDecisionIndex = `
		CREATE INDEX IF NOT EXISTS idx_learnings_decision ON learnings(decision_id);
	`

	createLearningsWeightIndex = `
		CREATE INDEX IF NOT EXISTS idx_learnings_weight ON learnings(weight);
	`

	// Query to check current schema version.
	selectSchemaVersion = `SELECT version FROM schema_migrations ORDER BY version DESC LIMIT 1`

	// Insert schema version.
	insertSchemaVersion = `INSERT INTO schema_migrations (version) VALUES (?)`
)

// Migrate creates all tables, indexes, and the FTS5 virtual table if they
// do not already exist. It tracks schema versions in schema_migrations.
// All operations are performed within a single transaction.
func Migrate(db *sql.DB) error {
	ctx := context.Background()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin migration transaction: %w", err)
	}

	// Defer rollback in case of error. Commit will override this on success.
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	// Create schema_migrations table first (unversioned, always created).
	if _, err = tx.ExecContext(ctx, createSchemaMigrationsTable); err != nil {
		return fmt.Errorf("create schema_migrations table: %w", err)
	}

	// Check current schema version.
	var currentVersion int
	err = tx.QueryRowContext(ctx, selectSchemaVersion).Scan(&currentVersion)
	if err != nil && err != sql.ErrNoRows {
		return fmt.Errorf("check schema version: %w", err)
	}

	// If already at or above target version, nothing to do.
	if currentVersion >= SchemaVersion {
		if commitErr := tx.Commit(); commitErr != nil {
			return fmt.Errorf("commit migration (already current): %w", commitErr)
		}
		return nil
	}

	// Create all tables.
	tables := []string{
		createSessionsTable,
		createTurnsTable,
		createDecisionsTable,
		createLearningsTable,
		createMacrosTable,
		createContextSnapshotsTable,
	}
	for _, ddl := range tables {
		if _, err = tx.ExecContext(ctx, ddl); err != nil {
			return fmt.Errorf("create table: %w", err)
		}
	}

	// Create FTS5 virtual table.
	if _, err = tx.ExecContext(ctx, createFTS5Table); err != nil {
		return fmt.Errorf("create FTS5 virtual table: %w", err)
	}

	// Create indexes.
	indexes := []string{
		createTurnsIndex,
		createDecisionsIndex,
		createDecisionsTurnIndex,
		createLearningsDecisionIndex,
		createLearningsWeightIndex,
	}
	for _, ddl := range indexes {
		if _, err = tx.ExecContext(ctx, ddl); err != nil {
			return fmt.Errorf("create index: %w", err)
		}
	}

	// Record schema version.
	if _, err = tx.ExecContext(ctx, insertSchemaVersion, SchemaVersion); err != nil {
		return fmt.Errorf("record schema version: %w", err)
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("commit migration: %w", err)
	}

	return nil
}

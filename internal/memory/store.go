// Package memory provides an embedded SQLite memory system for GoInterpreter.
package memory

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	_ "modernc.org/sqlite" // Register sqlite driver
)

// Store is the main memory store interface.
type Store interface {
	// Sessions
	StartSession(ctx context.Context, provider, model, project string) (*Session, error)
	EndSession(ctx context.Context, sessionID int64) error
	GetSession(ctx context.Context, sessionID int64) (*Session, error)
	ListSessions(ctx context.Context, limit int) ([]Session, error)

	// Turns
	RecordTurn(ctx context.Context, sessionID int64, role, content string, toolCalls, toolResults []byte, tokens int) (*Turn, error)
	GetTurns(ctx context.Context, sessionID int64) ([]Turn, error)

	// Decisions (the WHY)
	RecordDecision(ctx context.Context, turnID, sessionID int64, decisionType, action, reasoning string) (*Decision, error)
	UpdateDecisionOutcome(ctx context.Context, decisionID int64, outcome, outcomeDetail, feedback string) error
	ScoreDecision(ctx context.Context, decisionID int64, relevance float64) error
	GetDecisions(ctx context.Context, sessionID int64) ([]Decision, error)
	GetDecision(ctx context.Context, decisionID int64) (*Decision, error)

	// Learnings (the muscle)
	ExtractLearning(ctx context.Context, decisionID int64, pattern, context string) (*Learning, error)
	ValidateLearning(ctx context.Context, learningID int64) error
	InvalidateLearning(ctx context.Context, learningID int64) error
	GetLearnings(ctx context.Context, contextFilter string) ([]Learning, error)
	GetTopLearnings(ctx context.Context, limit int) ([]Learning, error)

	// Macros
	SaveMacro(ctx context.Context, name, description string, commands []string, trigger string) (*Macro, error)
	GetMacro(ctx context.Context, name string) (*Macro, error)
	ListMacros(ctx context.Context) ([]Macro, error)
	IncrementMacroUsage(ctx context.Context, macroID int64) error

	// Context Snapshots
	SnapshotContext(ctx context.Context, sessionID int64, gitBranch, gitCommit, workingDir string, envVars, config map[string]string) (*ContextSnapshot, error)

	// Search
	Search(ctx context.Context, query string, limit int) ([]SearchResult, error)
	FindSimilarDecisions(ctx context.Context, action string, limit int) ([]Decision, error)

	// Context enrichment for LLM
	GetRelevantContext(ctx context.Context, currentPrompt string, maxLearnings, maxDecisions int) (*RelevantContext, error)

	// Lifecycle
	Close() error
	Migrate() error
}

// Data structures.

// Session represents a conversation session.
type Session struct {
	ID          int64
	UUID        string
	StartedAt   time.Time
	EndedAt     *time.Time
	Provider    string
	Model       string
	Description string
	Project     string
}

// Turn represents a single interaction (user input + agent response).
type Turn struct {
	ID          int64
	SessionID   int64
	TurnNumber  int
	Role        string
	Content     string
	ToolCalls   []byte
	ToolResults []byte
	TokensUsed  int
	CreatedAt   time.Time
}

// Decision represents a single decision (the WHY).
type Decision struct {
	ID             int64
	TurnID         int64
	SessionID      int64
	DecisionType   string
	Action         string
	Reasoning      string
	Outcome        string
	OutcomeDetail  string
	RelevanceScore float64
	Feedback       string
	CreatedAt      time.Time
}

// Learning represents an extracted pattern from decisions (the muscle).
type Learning struct {
	ID          int64
	DecisionID  int64
	Pattern     string
	Context     string
	Weight      float64
	Validated   int
	Invalidated int
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Macro represents a reusable command sequence.
type Macro struct {
	ID          int64
	Name        string
	Description string
	Commands    []string
	Trigger     string
	UsageCount  int
	CreatedAt   time.Time
}

// ContextSnapshot represents project state at a point in time.
type ContextSnapshot struct {
	ID           int64
	SessionID    int64
	GitBranch    string
	GitCommit    string
	WorkingDir   string
	EnvVars      map[string]string
	ActiveConfig map[string]string
	CapturedAt   time.Time
}

// SearchResult represents a single search result.
type SearchResult struct {
	Type      string
	ID        int64
	Title     string
	Content   string
	Score     float64
	CreatedAt time.Time
}

// RelevantContext holds context enrichment data for the LLM.
type RelevantContext struct {
	Learnings []Learning
	Decisions []Decision
	Macros    []Macro
}

// SQLiteStore is the SQLite implementation of the Store interface.
type SQLiteStore struct {
	db     *sql.DB
	dbPath string
}

// Open opens or creates a SQLite database at the given path and runs
// migrations. Use ":memory:" for an in-memory database.
func Open(dbPath string) (*SQLiteStore, error) {
	// Use the modernc.org/sqlite driver.
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite database: %w", err)
	}

	// Set connection pool settings for SQLite.
	db.SetMaxOpenConns(1) // SQLite handles one writer at a time
	db.SetMaxIdleConns(1)

	// Verify connection.
	if err = db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping sqlite database: %w", err)
	}

	// Enable WAL mode for better concurrency.
	if _, err = db.Exec("PRAGMA journal_mode=WAL;"); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("enable WAL mode: %w", err)
	}

	// Enable foreign keys.
	if _, err = db.Exec("PRAGMA foreign_keys=ON;"); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("enable foreign keys: %w", err)
	}

	store := &SQLiteStore{
		db:     db,
		dbPath: dbPath,
	}

	// Run migrations.
	if err = store.Migrate(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("migrate database: %w", err)
	}

	return store, nil
}

// Close closes the database connection.
func (s *SQLiteStore) Close() error {
	if s.db != nil {
		return s.db.Close()
	}
	return nil
}

// Migrate runs the database migrations.
func (s *SQLiteStore) Migrate() error {
	return Migrate(s.db)
}

// NullString helper converts a sql.NullString to a plain string.
func nullString(ns sql.NullString) string {
	if ns.Valid {
		return ns.String
	}
	return ""
}

// NullFloat64 helper converts a sql.NullFloat64 to a plain float64.
func nullFloat64(nf sql.NullFloat64) float64 {
	if nf.Valid {
		return nf.Float64
	}
	return 0
}

// NullInt64 helper converts a sql.NullInt64 to a plain int64.
func nullInt64(ni sql.NullInt64) int64 {
	if ni.Valid {
		return ni.Int64
	}
	return 0
}

// NullTime helper converts a sql.NullTime to a *time.Time.
func nullTime(nt sql.NullTime) *time.Time {
	if nt.Valid {
		return &nt.Time
	}
	return nil
}

// toJSON marshals a value to JSON bytes, returning nil on error.
func toJSON(v interface{}) []byte {
	b, _ := json.Marshal(v)
	return b
}

// fromJSON unmarshals JSON bytes into a value, ignoring errors.
func fromJSON(data []byte, v interface{}) {
	_ = json.Unmarshal(data, v)
}


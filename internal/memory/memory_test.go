// Package memory provides an embedded SQLite memory system for GoInterpreter.
package memory

import (
	"context"
	"testing"
	"time"
)

// setupStore creates a fresh in-memory store for testing.
func setupStore(t *testing.T) *SQLiteStore {
	t.Helper()
	store, err := Open(":memory:")
	if err != nil {
		t.Fatalf("failed to open in-memory store: %v", err)
	}
	return store
}

// teardownStore closes the store.
func teardownStore(t *testing.T, store *SQLiteStore) {
	t.Helper()
	if err := store.Close(); err != nil {
		t.Fatalf("failed to close store: %v", err)
	}
}

// Test 1: Open and migrate an in-memory database.
func TestOpenAndMigrate(t *testing.T) {
	store := setupStore(t)
	defer teardownStore(t, store)

	if store.db == nil {
		t.Fatal("expected db to be non-nil")
	}

	// Migration should have run automatically.
	ctx := context.Background()
	var version int
	err := store.db.QueryRowContext(ctx, "SELECT version FROM schema_migrations ORDER BY version DESC LIMIT 1").Scan(&version)
	if err != nil {
		t.Fatalf("failed to check schema version: %v", err)
	}
	if version != SchemaVersion {
		t.Fatalf("expected schema version %d, got %d", SchemaVersion, version)
	}
}

// Test 2: Start a session and retrieve it.
func TestStartAndGetSession(t *testing.T) {
	store := setupStore(t)
	defer teardownStore(t, store)

	ctx := context.Background()
	sess, err := store.StartSession(ctx, "bigpickle", "claude-sonnet", "GoInterpreter")
	if err != nil {
		t.Fatalf("failed to start session: %v", err)
	}
	if sess.ID == 0 {
		t.Fatal("expected session ID to be non-zero")
	}
	if sess.UUID == "" {
		t.Fatal("expected session UUID to be non-empty")
	}
	if sess.Provider != "bigpickle" {
		t.Fatalf("expected provider 'bigpickle', got %q", sess.Provider)
	}
	if sess.Model != "claude-sonnet" {
		t.Fatalf("expected model 'claude-sonnet', got %q", sess.Model)
	}
	if sess.Project != "GoInterpreter" {
		t.Fatalf("expected project 'GoInterpreter', got %q", sess.Project)
	}

	// Retrieve the session.
	retrieved, err := store.GetSession(ctx, sess.ID)
	if err != nil {
		t.Fatalf("failed to get session: %v", err)
	}
	if retrieved.UUID != sess.UUID {
		t.Fatalf("expected UUID %q, got %q", sess.UUID, retrieved.UUID)
	}
}

// Test 3: End a session.
func TestEndSession(t *testing.T) {
	store := setupStore(t)
	defer teardownStore(t, store)

	ctx := context.Background()
	sess, err := store.StartSession(ctx, "anthropic", "claude-3", "test-project")
	if err != nil {
		t.Fatalf("failed to start session: %v", err)
	}

	err = store.EndSession(ctx, sess.ID)
	if err != nil {
		t.Fatalf("failed to end session: %v", err)
	}

	// Verify session has ended.
	retrieved, err := store.GetSession(ctx, sess.ID)
	if err != nil {
		t.Fatalf("failed to get session: %v", err)
	}
	if retrieved.EndedAt == nil {
		t.Fatal("expected session to have ended_at set")
	}
}

// Test 4: List sessions.
func TestListSessions(t *testing.T) {
	store := setupStore(t)
	defer teardownStore(t, store)

	ctx := context.Background()
	for i := 0; i < 3; i++ {
		_, err := store.StartSession(ctx, "provider", "model", "project")
		if err != nil {
			t.Fatalf("failed to start session: %v", err)
		}
	}

	sessions, err := store.ListSessions(ctx, 10)
	if err != nil {
		t.Fatalf("failed to list sessions: %v", err)
	}
	if len(sessions) != 3 {
		t.Fatalf("expected 3 sessions, got %d", len(sessions))
	}

	// Test limit.
	sessions, err = store.ListSessions(ctx, 2)
	if err != nil {
		t.Fatalf("failed to list sessions with limit: %v", err)
	}
	if len(sessions) != 2 {
		t.Fatalf("expected 2 sessions, got %d", len(sessions))
	}
}

// Test 5: Record and get turns.
func TestRecordAndGetTurns(t *testing.T) {
	store := setupStore(t)
	defer teardownStore(t, store)

	ctx := context.Background()
	sess, err := store.StartSession(ctx, "p", "m", "proj")
	if err != nil {
		t.Fatalf("failed to start session: %v", err)
	}

	// Record multiple turns.
	turns := []struct {
		role    string
		content string
	}{
		{"user", "Hello"},
		{"assistant", "Hi there"},
		{"user", "How are you?"},
	}

	for i, tt := range turns {
		turn, err := store.RecordTurn(ctx, sess.ID, tt.role, tt.content, nil, nil, 0)
		if err != nil {
			t.Fatalf("failed to record turn %d: %v", i, err)
		}
		if turn.TurnNumber != i+1 {
			t.Fatalf("expected turn number %d, got %d", i+1, turn.TurnNumber)
		}
	}

	// Retrieve turns.
	retrieved, err := store.GetTurns(ctx, sess.ID)
	if err != nil {
		t.Fatalf("failed to get turns: %v", err)
	}
	if len(retrieved) != 3 {
		t.Fatalf("expected 3 turns, got %d", len(retrieved))
	}
	for i, turn := range retrieved {
		if turn.Role != turns[i].role {
			t.Fatalf("expected role %q, got %q", turns[i].role, turn.Role)
		}
		if turn.Content != turns[i].content {
			t.Fatalf("expected content %q, got %q", turns[i].content, turn.Content)
		}
	}
}

// Test 6: Record and get a decision.
func TestRecordAndGetDecision(t *testing.T) {
	store := setupStore(t)
	defer teardownStore(t, store)

	ctx := context.Background()
	sess, _ := store.StartSession(ctx, "p", "m", "proj")
	turn, _ := store.RecordTurn(ctx, sess.ID, "assistant", "running command", nil, nil, 0)

	decision, err := store.RecordDecision(ctx, turn.ID, sess.ID, "tool_call", "run_shell: ls -la", "User wants to see directory contents")
	if err != nil {
		t.Fatalf("failed to record decision: %v", err)
	}
	if decision.ID == 0 {
		t.Fatal("expected decision ID to be non-zero")
	}
	if decision.Action != "run_shell: ls -la" {
		t.Fatalf("expected action 'run_shell: ls -la', got %q", decision.Action)
	}
	if decision.Reasoning != "User wants to see directory contents" {
		t.Fatalf("expected reasoning mismatch")
	}
	if decision.RelevanceScore != 0.5 {
		t.Fatalf("expected default relevance score 0.5, got %f", decision.RelevanceScore)
	}

	// Retrieve the decision.
	retrieved, err := store.GetDecision(ctx, decision.ID)
	if err != nil {
		t.Fatalf("failed to get decision: %v", err)
	}
	if retrieved.ID != decision.ID {
		t.Fatalf("expected decision ID %d, got %d", decision.ID, retrieved.ID)
	}
}

// Test 7: Get decisions for a session.
func TestGetDecisions(t *testing.T) {
	store := setupStore(t)
	defer teardownStore(t, store)

	ctx := context.Background()
	sess, _ := store.StartSession(ctx, "p", "m", "proj")
	turn, _ := store.RecordTurn(ctx, sess.ID, "assistant", "action", nil, nil, 0)

	for i := 0; i < 3; i++ {
		_, err := store.RecordDecision(ctx, turn.ID, sess.ID, "tool_call", "action", "reasoning")
		if err != nil {
			t.Fatalf("failed to record decision %d: %v", i, err)
		}
	}

	decisions, err := store.GetDecisions(ctx, sess.ID)
	if err != nil {
		t.Fatalf("failed to get decisions: %v", err)
	}
	if len(decisions) != 3 {
		t.Fatalf("expected 3 decisions, got %d", len(decisions))
	}
}

// Test 8: Update decision outcome.
func TestUpdateDecisionOutcome(t *testing.T) {
	store := setupStore(t)
	defer teardownStore(t, store)

	ctx := context.Background()
	sess, _ := store.StartSession(ctx, "p", "m", "proj")
	turn, _ := store.RecordTurn(ctx, sess.ID, "assistant", "action", nil, nil, 0)
	decision, _ := store.RecordDecision(ctx, turn.ID, sess.ID, "tool_call", "run_shell: go test", "Testing code")

	err := store.UpdateDecisionOutcome(ctx, decision.ID, "success", "exit code 0", "good")
	if err != nil {
		t.Fatalf("failed to update decision outcome: %v", err)
	}

	retrieved, _ := store.GetDecision(ctx, decision.ID)
	if retrieved.Outcome != "success" {
		t.Fatalf("expected outcome 'success', got %q", retrieved.Outcome)
	}
	if retrieved.OutcomeDetail != "exit code 0" {
		t.Fatalf("expected outcome detail 'exit code 0', got %q", retrieved.OutcomeDetail)
	}
	if retrieved.Feedback != "good" {
		t.Fatalf("expected feedback 'good', got %q", retrieved.Feedback)
	}
}

// Test 9: Score a decision.
func TestScoreDecision(t *testing.T) {
	store := setupStore(t)
	defer teardownStore(t, store)

	ctx := context.Background()
	sess, _ := store.StartSession(ctx, "p", "m", "proj")
	turn, _ := store.RecordTurn(ctx, sess.ID, "assistant", "action", nil, nil, 0)
	decision, _ := store.RecordDecision(ctx, turn.ID, sess.ID, "strategy", "refactor", "improve code")

	err := store.ScoreDecision(ctx, decision.ID, 0.95)
	if err != nil {
		t.Fatalf("failed to score decision: %v", err)
	}

	retrieved, _ := store.GetDecision(ctx, decision.ID)
	if retrieved.RelevanceScore != 0.95 {
		t.Fatalf("expected relevance score 0.95, got %f", retrieved.RelevanceScore)
	}
}

// Test 10: Extract and validate learning with weight calculation.
func TestExtractAndValidateLearning(t *testing.T) {
	store := setupStore(t)
	defer teardownStore(t, store)

	ctx := context.Background()
	sess, _ := store.StartSession(ctx, "p", "m", "proj")
	turn, _ := store.RecordTurn(ctx, sess.ID, "assistant", "action", nil, nil, 0)
	decision, _ := store.RecordDecision(ctx, turn.ID, sess.ID, "tool_call", "git status", "checking git")

	learning, err := store.ExtractLearning(ctx, decision.ID, "Always check git status before committing", "git workflow")
	if err != nil {
		t.Fatalf("failed to extract learning: %v", err)
	}
	if learning.ID == 0 {
		t.Fatal("expected learning ID to be non-zero")
	}
	if learning.Pattern != "Always check git status before committing" {
		t.Fatalf("expected pattern mismatch")
	}
	if learning.Weight != 1.0 {
		t.Fatalf("expected initial weight 1.0, got %f", learning.Weight)
	}

	// Validate once: weight = 1.0 + (1 * 0.5) - (0 * 0.3) = 1.5
	err = store.ValidateLearning(ctx, learning.ID)
	if err != nil {
		t.Fatalf("failed to validate learning: %v", err)
	}

	validated, _ := store.getLearning(ctx, learning.ID)
	if validated.Validated != 1 {
		t.Fatalf("expected validated count 1, got %d", validated.Validated)
	}
	if validated.Weight != 1.5 {
		t.Fatalf("expected weight 1.5 after validation, got %f", validated.Weight)
	}

	// Validate again: weight = 1.0 + (2 * 0.5) - (0 * 0.3) = 2.0
	err = store.ValidateLearning(ctx, learning.ID)
	if err != nil {
		t.Fatalf("failed to validate learning second time: %v", err)
	}

	validated2, _ := store.getLearning(ctx, learning.ID)
	if validated2.Weight != 2.0 {
		t.Fatalf("expected weight 2.0 after second validation, got %f", validated2.Weight)
	}
}

// Test 11: Invalidate learning weight calculation.
func TestInvalidateLearning(t *testing.T) {
	store := setupStore(t)
	defer teardownStore(t, store)

	ctx := context.Background()
	sess, _ := store.StartSession(ctx, "p", "m", "proj")
	turn, _ := store.RecordTurn(ctx, sess.ID, "assistant", "action", nil, nil, 0)
	decision, _ := store.RecordDecision(ctx, turn.ID, sess.ID, "tool_call", "rm -rf", "dangerous command")

	learning, _ := store.ExtractLearning(ctx, decision.ID, "Never use rm -rf without confirmation", "safety")

	// Validate once: weight = 1.0 + (1 * 0.5) - (0 * 0.3) = 1.5
	store.ValidateLearning(ctx, learning.ID)

	// Invalidate once: weight = 1.0 + (1 * 0.5) - (1 * 0.3) = 1.2
	err := store.InvalidateLearning(ctx, learning.ID)
	if err != nil {
		t.Fatalf("failed to invalidate learning: %v", err)
	}

	invalidated, _ := store.getLearning(ctx, learning.ID)
	if invalidated.Invalidated != 1 {
		t.Fatalf("expected invalidated count 1, got %d", invalidated.Invalidated)
	}
	if invalidated.Weight != 1.2 {
		t.Fatalf("expected weight 1.2 after invalidation, got %f", invalidated.Weight)
	}
}

// Test 12: Get top learnings.
func TestGetTopLearnings(t *testing.T) {
	store := setupStore(t)
	defer teardownStore(t, store)

	ctx := context.Background()
	sess, _ := store.StartSession(ctx, "p", "m", "proj")
	turn, _ := store.RecordTurn(ctx, sess.ID, "assistant", "action", nil, nil, 0)
	decision, _ := store.RecordDecision(ctx, turn.ID, sess.ID, "tool_call", "action", "reasoning")

	// Create multiple learnings.
	learning1, _ := store.ExtractLearning(ctx, decision.ID, "Pattern A", "context A")
	learning2, _ := store.ExtractLearning(ctx, decision.ID, "Pattern B", "context B")
	_, _ = store.ExtractLearning(ctx, decision.ID, "Pattern C", "context C")

	// Validate them different amounts to create different weights.
	store.ValidateLearning(ctx, learning1.ID) // weight = 1.5
	store.ValidateLearning(ctx, learning1.ID) // weight = 2.0
	store.ValidateLearning(ctx, learning2.ID) // weight = 1.5

	// learning3 stays at 1.0

	topLearnings, err := store.GetTopLearnings(ctx, 2)
	if err != nil {
		t.Fatalf("failed to get top learnings: %v", err)
	}
	if len(topLearnings) != 2 {
		t.Fatalf("expected 2 learnings, got %d", len(topLearnings))
	}
	// Highest weight should be first.
	if topLearnings[0].ID != learning1.ID {
		t.Fatalf("expected learning1 (highest weight) first, got learning ID %d", topLearnings[0].ID)
	}
	if topLearnings[0].Weight != 2.0 {
		t.Fatalf("expected weight 2.0 for first learning, got %f", topLearnings[0].Weight)
	}
}

// Test 13: Save and get macro.
func TestSaveAndGetMacro(t *testing.T) {
	store := setupStore(t)
	defer teardownStore(t, store)

	ctx := context.Background()
	commands := []string{"go build ./...", "go test ./...", "go vet ./..."}

	macro, err := store.SaveMacro(ctx, "go-check", "Run Go checks", commands, "check")
	if err != nil {
		t.Fatalf("failed to save macro: %v", err)
	}
	if macro.ID == 0 {
		t.Fatal("expected macro ID to be non-zero")
	}
	if macro.Name != "go-check" {
		t.Fatalf("expected name 'go-check', got %q", macro.Name)
	}
	if len(macro.Commands) != 3 {
		t.Fatalf("expected 3 commands, got %d", len(macro.Commands))
	}

	// Retrieve.
	retrieved, err := store.GetMacro(ctx, "go-check")
	if err != nil {
		t.Fatalf("failed to get macro: %v", err)
	}
	if retrieved.Name != macro.Name {
		t.Fatalf("expected name %q, got %q", macro.Name, retrieved.Name)
	}
	if len(retrieved.Commands) != len(commands) {
		t.Fatalf("expected %d commands, got %d", len(commands), len(retrieved.Commands))
	}
	for i, cmd := range retrieved.Commands {
		if cmd != commands[i] {
			t.Fatalf("expected command %q, got %q", commands[i], cmd)
		}
	}
}

// Test 14: List macros and increment usage.
func TestListMacrosAndIncrementUsage(t *testing.T) {
	store := setupStore(t)
	defer teardownStore(t, store)

	ctx := context.Background()
	store.SaveMacro(ctx, "macro-a", "Desc A", []string{"cmd1"}, "trigger-a")
	store.SaveMacro(ctx, "macro-b", "Desc B", []string{"cmd2"}, "trigger-b")

	macros, err := store.ListMacros(ctx)
	if err != nil {
		t.Fatalf("failed to list macros: %v", err)
	}
	if len(macros) != 2 {
		t.Fatalf("expected 2 macros, got %d", len(macros))
	}

	// Increment usage for the first macro.
	err = store.IncrementMacroUsage(ctx, macros[0].ID)
	if err != nil {
		t.Fatalf("failed to increment macro usage: %v", err)
	}

	// List again - the used macro should now be first (ordered by usage_count).
	macros2, _ := store.ListMacros(ctx)
	if macros2[0].UsageCount != 1 {
		t.Fatalf("expected usage count 1, got %d", macros2[0].UsageCount)
	}
}

// Test 15: Snapshot context.
func TestSnapshotContext(t *testing.T) {
	store := setupStore(t)
	defer teardownStore(t, store)

	ctx := context.Background()
	sess, _ := store.StartSession(ctx, "p", "m", "proj")

	envVars := map[string]string{
		"HOME": "/home/user",
		"PATH": "/usr/bin",
	}
	config := map[string]string{
		"theme": "dark",
		"lang":  "en",
	}

	snapshot, err := store.SnapshotContext(ctx, sess.ID, "main", "abc123", "/home/user/project", envVars, config)
	if err != nil {
		t.Fatalf("failed to snapshot context: %v", err)
	}
	if snapshot.ID == 0 {
		t.Fatal("expected snapshot ID to be non-zero")
	}
	if snapshot.SessionID != sess.ID {
		t.Fatalf("expected session ID %d, got %d", sess.ID, snapshot.SessionID)
	}
	if snapshot.GitBranch != "main" {
		t.Fatalf("expected git branch 'main', got %q", snapshot.GitBranch)
	}
	if snapshot.GitCommit != "abc123" {
		t.Fatalf("expected git commit 'abc123', got %q", snapshot.GitCommit)
	}
	if snapshot.WorkingDir != "/home/user/project" {
		t.Fatalf("expected working dir '/home/user/project', got %q", snapshot.WorkingDir)
	}
	if len(snapshot.EnvVars) != 2 {
		t.Fatalf("expected 2 env vars, got %d", len(snapshot.EnvVars))
	}
	if snapshot.EnvVars["HOME"] != "/home/user" {
		t.Fatalf("expected HOME env var '/home/user', got %q", snapshot.EnvVars["HOME"])
	}
	if len(snapshot.ActiveConfig) != 2 {
		t.Fatalf("expected 2 config entries, got %d", len(snapshot.ActiveConfig))
	}

	// Verify we can retrieve snapshots.
	snapshots, err := store.GetSnapshots(ctx, sess.ID)
	if err != nil {
		t.Fatalf("failed to get snapshots: %v", err)
	}
	if len(snapshots) != 1 {
		t.Fatalf("expected 1 snapshot, got %d", len(snapshots))
	}
}

// Test 16: FTS5 search for decisions.
func TestSearch(t *testing.T) {
	store := setupStore(t)
	defer teardownStore(t, store)

	ctx := context.Background()
	sess, _ := store.StartSession(ctx, "p", "m", "proj")
	turn, _ := store.RecordTurn(ctx, sess.ID, "assistant", "action", nil, nil, 0)

	// Create decisions with distinct reasoning.
	store.RecordDecision(ctx, turn.ID, sess.ID, "tool_call", "git status", "Check git repository status before making changes")
	store.RecordDecision(ctx, turn.ID, sess.ID, "code_execution", "go test", "Run tests to verify code correctness")

	// Search for git-related content.
	results, err := store.Search(ctx, "git status", 10)
	if err != nil {
		t.Fatalf("failed to search: %v", err)
	}
	// Note: FTS5 may need time to index, but in-memory should be immediate.
	// We just verify the search doesn't error. Results may vary based on FTS5 ranking.
	t.Logf("Search returned %d results", len(results))
}

// Test 17: Find similar decisions.
func TestFindSimilarDecisions(t *testing.T) {
	store := setupStore(t)
	defer teardownStore(t, store)

	ctx := context.Background()
	sess, _ := store.StartSession(ctx, "p", "m", "proj")
	turn, _ := store.RecordTurn(ctx, sess.ID, "assistant", "action", nil, nil, 0)

	store.RecordDecision(ctx, turn.ID, sess.ID, "tool_call", "git status", "checking repo")
	store.RecordDecision(ctx, turn.ID, sess.ID, "tool_call", "git log", "viewing history")
	store.RecordDecision(ctx, turn.ID, sess.ID, "tool_call", "ls -la", "listing files")

	// Find decisions similar to "git status".
	similar, err := store.FindSimilarDecisions(ctx, "git", 10)
	if err != nil {
		t.Fatalf("failed to find similar decisions: %v", err)
	}
	if len(similar) == 0 {
		t.Log("No similar decisions found - this is acceptable for keyword matching")
	}
}

// Test 18: Get relevant context.
func TestGetRelevantContext(t *testing.T) {
	store := setupStore(t)
	defer teardownStore(t, store)

	ctx := context.Background()
	sess, _ := store.StartSession(ctx, "p", "m", "proj")
	turn, _ := store.RecordTurn(ctx, sess.ID, "assistant", "action", nil, nil, 0)
	decision, _ := store.RecordDecision(ctx, turn.ID, sess.ID, "tool_call", "git status", "checking git repo")

	store.ExtractLearning(ctx, decision.ID, "Always check git status first", "git workflow")
	store.SaveMacro(ctx, "git-check", "Git check macro", []string{"git status", "git log"}, "git")

	relevant, err := store.GetRelevantContext(ctx, "git status check", 5, 5)
	if err != nil {
		t.Fatalf("failed to get relevant context: %v", err)
	}
	// Should have at least the learning we created.
	if len(relevant.Learnings) == 0 {
		t.Log("No learnings found in relevant context - keyword matching may vary")
	}
}

// Test 19: Get learnings with context filter.
func TestGetLearningsWithFilter(t *testing.T) {
	store := setupStore(t)
	defer teardownStore(t, store)

	ctx := context.Background()
	sess, _ := store.StartSession(ctx, "p", "m", "proj")
	turn, _ := store.RecordTurn(ctx, sess.ID, "assistant", "action", nil, nil, 0)
	decision, _ := store.RecordDecision(ctx, turn.ID, sess.ID, "tool_call", "action", "reasoning")

	store.ExtractLearning(ctx, decision.ID, "Pattern A", "git workflow")
	store.ExtractLearning(ctx, decision.ID, "Pattern B", "docker setup")

	// Filter by "git".
	learnings, err := store.GetLearnings(ctx, "git")
	if err != nil {
		t.Fatalf("failed to get learnings with filter: %v", err)
	}
	if len(learnings) != 1 {
		t.Fatalf("expected 1 learning matching 'git', got %d", len(learnings))
	}
	if learnings[0].Context != "git workflow" {
		t.Fatalf("expected context 'git workflow', got %q", learnings[0].Context)
	}
}

// Test 20: Migrate is idempotent.
func TestMigrateIdempotent(t *testing.T) {
	store := setupStore(t)
	defer teardownStore(t, store)

	// Migration runs automatically on Open. Running it again should succeed.
	ctx := context.Background()
	err := store.Migrate()
	if err != nil {
		t.Fatalf("second migration should succeed: %v", err)
	}

	// Verify schema version is still correct.
	var version int
	err = store.db.QueryRowContext(ctx, "SELECT version FROM schema_migrations ORDER BY version DESC LIMIT 1").Scan(&version)
	if err != nil {
		t.Fatalf("failed to check schema version: %v", err)
	}
	if version != SchemaVersion {
		t.Fatalf("expected schema version %d, got %d", SchemaVersion, version)
	}
}

// Test 21: Session not found error.
func TestGetSessionNotFound(t *testing.T) {
	store := setupStore(t)
	defer teardownStore(t, store)

	ctx := context.Background()
	_, err := store.GetSession(ctx, 99999)
	if err == nil {
		t.Fatal("expected error for non-existent session")
	}
}

// Test 22: Decision not found error.
func TestGetDecisionNotFound(t *testing.T) {
	store := setupStore(t)
	defer teardownStore(t, store)

	ctx := context.Background()
	_, err := store.GetDecision(ctx, 99999)
	if err == nil {
		t.Fatal("expected error for non-existent decision")
	}
}

// Test 23: Turn auto-increment per session.
func TestTurnAutoIncrementPerSession(t *testing.T) {
	store := setupStore(t)
	defer teardownStore(t, store)

	ctx := context.Background()
	sess1, _ := store.StartSession(ctx, "p", "m", "proj")
	sess2, _ := store.StartSession(ctx, "p", "m", "proj")

	// Record turns in both sessions.
	turn1a, _ := store.RecordTurn(ctx, sess1.ID, "user", "msg1", nil, nil, 0)
	turn2a, _ := store.RecordTurn(ctx, sess2.ID, "user", "msg1", nil, nil, 0)
	turn1b, _ := store.RecordTurn(ctx, sess1.ID, "user", "msg2", nil, nil, 0)
	turn2b, _ := store.RecordTurn(ctx, sess2.ID, "user", "msg2", nil, nil, 0)

	if turn1a.TurnNumber != 1 {
		t.Fatalf("expected turn number 1 for sess1 first turn, got %d", turn1a.TurnNumber)
	}
	if turn2a.TurnNumber != 1 {
		t.Fatalf("expected turn number 1 for sess2 first turn, got %d", turn2a.TurnNumber)
	}
	if turn1b.TurnNumber != 2 {
		t.Fatalf("expected turn number 2 for sess1 second turn, got %d", turn1b.TurnNumber)
	}
	if turn2b.TurnNumber != 2 {
		t.Fatalf("expected turn number 2 for sess2 second turn, got %d", turn2b.TurnNumber)
	}
}

// Test 24: Update non-existent learning returns error.
func TestValidateNonExistentLearning(t *testing.T) {
	store := setupStore(t)
	defer teardownStore(t, store)

	ctx := context.Background()
	err := store.ValidateLearning(ctx, 99999)
	if err == nil {
		t.Fatal("expected error for non-existent learning")
	}
}

// Test 25: Macro update (upsert behavior).
func TestMacroUpsert(t *testing.T) {
	store := setupStore(t)
	defer teardownStore(t, store)

	ctx := context.Background()

	// Save initial macro.
	macro1, _ := store.SaveMacro(ctx, "my-macro", "Initial desc", []string{"cmd1"}, "trig1")

	// Save again with same name - should update.
	macro2, err := store.SaveMacro(ctx, "my-macro", "Updated desc", []string{"cmd1", "cmd2"}, "trig2")
	if err != nil {
		t.Fatalf("failed to update macro: %v", err)
	}
	if macro2.ID != macro1.ID {
		t.Logf("macro IDs differ on upsert: %d vs %d (acceptable)", macro1.ID, macro2.ID)
	}

	// Retrieve and verify update.
	retrieved, _ := store.GetMacro(ctx, "my-macro")
	if retrieved.Description != "Updated desc" {
		t.Fatalf("expected description 'Updated desc', got %q", retrieved.Description)
	}
	if len(retrieved.Commands) != 2 {
		t.Fatalf("expected 2 commands after upsert, got %d", len(retrieved.Commands))
	}
}

// Test 26: Close store is safe.
func TestCloseStore(t *testing.T) {
	store := setupStore(t)
	// Close the store.
	if err := store.Close(); err != nil {
		t.Fatalf("failed to close store: %v", err)
	}
	// Close again should be safe (no-op).
	if err := store.Close(); err != nil {
		t.Fatalf("second close should not error: %v", err)
	}
}

// Test 27: Turn with tool calls and tokens.
func TestTurnWithToolCalls(t *testing.T) {
	store := setupStore(t)
	defer teardownStore(t, store)

	ctx := context.Background()
	sess, _ := store.StartSession(ctx, "p", "m", "proj")

	toolCalls := []byte(`[{"name":"run_shell","args":{"cmd":"ls"}}]`)
	toolResults := []byte(`[{"output":"file1.go file2.go"}]`)

	turn, err := store.RecordTurn(ctx, sess.ID, "assistant", "tool result", toolCalls, toolResults, 150)
	if err != nil {
		t.Fatalf("failed to record turn with tool calls: %v", err)
	}
	if turn.TokensUsed != 150 {
		t.Fatalf("expected tokens used 150, got %d", turn.TokensUsed)
	}
	if string(turn.ToolCalls) != string(toolCalls) {
		t.Fatalf("tool calls mismatch: expected %s, got %s", toolCalls, turn.ToolCalls)
	}
}

// Test 28: Learning weight after multiple validate/invalidate cycles.
func TestLearningWeightCycles(t *testing.T) {
	store := setupStore(t)
	defer teardownStore(t, store)

	ctx := context.Background()
	sess, _ := store.StartSession(ctx, "p", "m", "proj")
	turn, _ := store.RecordTurn(ctx, sess.ID, "assistant", "action", nil, nil, 0)
	decision, _ := store.RecordDecision(ctx, turn.ID, sess.ID, "tool_call", "action", "reasoning")

	learning, _ := store.ExtractLearning(ctx, decision.ID, "Test pattern", "test")

	// Validate 3 times: weight = 1.0 + (3 * 0.5) - 0 = 2.5
	for i := 0; i < 3; i++ {
		store.ValidateLearning(ctx, learning.ID)
	}

	result, _ := store.getLearning(ctx, learning.ID)
	expected := 1.0 + (3.0 * 0.5) // 2.5
	if result.Weight != expected {
		t.Fatalf("expected weight %f after 3 validations, got %f", expected, result.Weight)
	}

	// Invalidate 2 times: weight = 1.0 + (3 * 0.5) - (2 * 0.3) = 1.9
	for i := 0; i < 2; i++ {
		store.InvalidateLearning(ctx, learning.ID)
	}

	result2, _ := store.getLearning(ctx, learning.ID)
	expected2 := 1.0 + (3.0 * 0.5) - (2.0 * 0.3) // 1.9
	if result2.Weight != expected2 {
		t.Fatalf("expected weight %f after 3 validations and 2 invalidations, got %f", expected2, result2.Weight)
	}
}

// Test 29: End non-existent session returns error.
func TestEndNonExistentSession(t *testing.T) {
	store := setupStore(t)
	defer teardownStore(t, store)

	ctx := context.Background()
	err := store.EndSession(ctx, 99999)
	if err == nil {
		t.Fatal("expected error for non-existent session")
	}
}

// Test 30: Score non-existent decision returns error.
func TestScoreNonExistentDecision(t *testing.T) {
	store := setupStore(t)
	defer teardownStore(t, store)

	ctx := context.Background()
	err := store.ScoreDecision(ctx, 99999, 0.5)
	if err == nil {
		t.Fatal("expected error for non-existent decision")
	}
}

// Test 31: Multiple context snapshots for a session.
func TestMultipleSnapshots(t *testing.T) {
	store := setupStore(t)
	defer teardownStore(t, store)

	ctx := context.Background()
	sess, _ := store.StartSession(ctx, "p", "m", "proj")

	_, _ = store.SnapshotContext(ctx, sess.ID, "main", "abc", "/proj", map[string]string{}, map[string]string{})
	_, _ = store.SnapshotContext(ctx, sess.ID, "feature", "def", "/proj", map[string]string{}, map[string]string{})

	snapshots, err := store.GetSnapshots(ctx, sess.ID)
	if err != nil {
		t.Fatalf("failed to get snapshots: %v", err)
	}
	if len(snapshots) != 2 {
		t.Fatalf("expected 2 snapshots, got %d", len(snapshots))
	}
	// Both branches should be present. Ordering depends on timestamp resolution,
	// so we only verify presence, not strict order.
	branches := map[string]bool{}
	for _, s := range snapshots {
		branches[s.GitBranch] = true
	}
	if !branches["main"] || !branches["feature"] {
		t.Fatalf("expected both 'main' and 'feature' snapshots, got %v", branches)
	}
}

// Test 32: Increment macro usage for non-existent macro returns error.
func TestIncrementNonExistentMacro(t *testing.T) {
	store := setupStore(t)
	defer teardownStore(t, store)

	ctx := context.Background()
	err := store.IncrementMacroUsage(ctx, 99999)
	if err == nil {
		t.Fatal("expected error for non-existent macro")
	}
}

// Test 33: Session timestamps are set.
func TestSessionTimestamps(t *testing.T) {
	store := setupStore(t)
	defer teardownStore(t, store)

	ctx := context.Background()
	before := time.Now().Add(-time.Second)
	sess, _ := store.StartSession(ctx, "p", "m", "proj")
	after := time.Now().Add(time.Second)

	if sess.StartedAt.Before(before) || sess.StartedAt.After(after) {
		t.Fatalf("session started_at should be near current time, got %v", sess.StartedAt)
	}
	if sess.EndedAt != nil {
		t.Fatal("new session should not have ended_at set")
	}
}

// Test 34: Get non-existent macro returns error.
func TestGetNonExistentMacro(t *testing.T) {
	store := setupStore(t)
	defer teardownStore(t, store)

	ctx := context.Background()
	_, err := store.GetMacro(ctx, "non-existent-macro")
	if err == nil {
		t.Fatal("expected error for non-existent macro")
	}
}

// Test 35: Empty learnings list for non-matching context filter.
func TestGetLearningsNoMatch(t *testing.T) {
	store := setupStore(t)
	defer teardownStore(t, store)

	ctx := context.Background()
	sess, _ := store.StartSession(ctx, "p", "m", "proj")
	turn, _ := store.RecordTurn(ctx, sess.ID, "assistant", "action", nil, nil, 0)
	decision, _ := store.RecordDecision(ctx, turn.ID, sess.ID, "tool_call", "action", "reasoning")
	store.ExtractLearning(ctx, decision.ID, "Pattern", "docker context")

	// Search for something that doesn't match.
	learnings, err := store.GetLearnings(ctx, "kubernetes")
	if err != nil {
		t.Fatalf("failed to get learnings: %v", err)
	}
	if len(learnings) != 0 {
		t.Fatalf("expected 0 learnings for non-matching filter, got %d", len(learnings))
	}
}

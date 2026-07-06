package webdashboard

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kbarbel640-del/GoInterpreter/internal/memory"
	"github.com/kbarbel640-del/GoInterpreter/internal/utils"
)

func newTestServer(t *testing.T) (*Server, memory.Store, func()) {
	t.Helper()

	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")
	store, err := memory.Open(dbPath)
	if err != nil {
		t.Fatalf("open memory store: %v", err)
	}

	cfg := utils.DefaultConfig()
	server := New(store, cfg, 0)
	server.router = http.NewServeMux()
	server.registerAPIRoutes()

	cleanup := func() {
		_ = store.Close()
	}
	return server, store, cleanup
}

func makeRequest(t *testing.T, handler http.Handler, method, path string, body interface{}) *httptest.ResponseRecorder {
	t.Helper()

	var bodyReader *strings.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		bodyReader = strings.NewReader(string(data))
	} else {
		bodyReader = strings.NewReader("")
	}

	req := httptest.NewRequest(method, path, bodyReader)
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	return rr
}

func TestProvidersEndpoint(t *testing.T) {
	server, _, cleanup := newTestServer(t)
	defer cleanup()

	rr := makeRequest(t, server.router, http.MethodGet, "/api/providers", nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rr.Code, rr.Body.String())
	}

	var resp providersResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if len(resp.Providers) == 0 {
		t.Fatal("expected providers")
	}
	if resp.ActiveProvider == "" {
		t.Fatal("expected active provider")
	}
}

func TestSetActiveProvider(t *testing.T) {
	server, _, cleanup := newTestServer(t)
	defer cleanup()

	rr := makeRequest(t, server.router, http.MethodPut, "/api/providers/active", map[string]string{
		"provider": "mistral",
		"model":    "codestral-latest",
	})
	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rr.Code, rr.Body.String())
	}

	var resp map[string]string
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp["provider"] != "mistral" {
		t.Fatalf("expected provider mistral, got %s", resp["provider"])
	}
}

func TestSessionsEndpoint(t *testing.T) {
	server, store, cleanup := newTestServer(t)
	defer cleanup()

	ctx := context.Background()
	_, err := store.StartSession(ctx, "bigpickle", "big-pickle", "test")
	if err != nil {
		t.Fatalf("start session: %v", err)
	}

	rr := makeRequest(t, server.router, http.MethodGet, "/api/sessions", nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rr.Code, rr.Body.String())
	}

	var resp map[string][]sessionResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(resp["sessions"]) != 1 {
		t.Fatalf("expected 1 session, got %d", len(resp["sessions"]))
	}
}

func TestDecisionsEndpoint(t *testing.T) {
	server, store, cleanup := newTestServer(t)
	defer cleanup()

	ctx := context.Background()
	sess, err := store.StartSession(ctx, "bigpickle", "big-pickle", "test")
	if err != nil {
		t.Fatalf("start session: %v", err)
	}
	turn, err := store.RecordTurn(ctx, sess.ID, "user", "hello", nil, nil, 10)
	if err != nil {
		t.Fatalf("record turn: %v", err)
	}
	_, err = store.RecordDecision(ctx, turn.ID, sess.ID, "tool_call", "run_shell: ls", "list files")
	if err != nil {
		t.Fatalf("record decision: %v", err)
	}

	rr := makeRequest(t, server.router, http.MethodGet, fmt.Sprintf("/api/decisions?session_id=%d", sess.ID), nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rr.Code, rr.Body.String())
	}

	var resp map[string][]decisionResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(resp["decisions"]) != 1 {
		t.Fatalf("expected 1 decision, got %d", len(resp["decisions"]))
	}
}

func TestDecisionFeedback(t *testing.T) {
	server, store, cleanup := newTestServer(t)
	defer cleanup()

	ctx := context.Background()
	sess, _ := store.StartSession(ctx, "bigpickle", "big-pickle", "test")
	turn, _ := store.RecordTurn(ctx, sess.ID, "user", "hello", nil, nil, 10)
	decision, _ := store.RecordDecision(ctx, turn.ID, sess.ID, "tool_call", "run_shell: ls", "list files")

	rr := makeRequest(t, server.router, http.MethodPost, fmt.Sprintf("/api/decisions/%d/feedback", decision.ID), map[string]string{
		"feedback": "good",
		"outcome":  "success",
	})
	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rr.Code, rr.Body.String())
	}

	d, err := store.GetDecision(ctx, decision.ID)
	if err != nil {
		t.Fatalf("get decision: %v", err)
	}
	if d.Feedback != "good" {
		t.Fatalf("expected feedback good, got %s", d.Feedback)
	}
	if d.Outcome != "success" {
		t.Fatalf("expected outcome success, got %s", d.Outcome)
	}
}

func TestLearningsEndpoint(t *testing.T) {
	server, store, cleanup := newTestServer(t)
	defer cleanup()

	ctx := context.Background()
	sess, _ := store.StartSession(ctx, "bigpickle", "big-pickle", "test")
	turn, _ := store.RecordTurn(ctx, sess.ID, "user", "hello", nil, nil, 10)
	decision, _ := store.RecordDecision(ctx, turn.ID, sess.ID, "tool_call", "run_shell: ls", "list files")
	_, err := store.ExtractLearning(ctx, decision.ID, "always list files first", "all")
	if err != nil {
		t.Fatalf("extract learning: %v", err)
	}

	rr := makeRequest(t, server.router, http.MethodGet, "/api/learnings", nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rr.Code, rr.Body.String())
	}

	var resp map[string][]learningResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(resp["learnings"]) != 1 {
		t.Fatalf("expected 1 learning, got %d", len(resp["learnings"]))
	}
}

func TestMacrosEndpoint(t *testing.T) {
	server, _, cleanup := newTestServer(t)
	defer cleanup()

	rr := makeRequest(t, server.router, http.MethodPost, "/api/macros", map[string]interface{}{
		"name":        "test-macro",
		"description": "A test macro",
		"commands":    []string{"echo hello"},
		"trigger":     "hello",
	})
	if rr.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d: %s", rr.Code, rr.Body.String())
	}

	var created macroResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if created.Name != "test-macro" {
		t.Fatalf("expected macro name test-macro, got %s", created.Name)
	}

	rr = makeRequest(t, server.router, http.MethodGet, "/api/macros", nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rr.Code, rr.Body.String())
	}

	var resp map[string][]macroResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(resp["macros"]) != 1 {
		t.Fatalf("expected 1 macro, got %d", len(resp["macros"]))
	}

	// Increment usage.
	rr = makeRequest(t, server.router, http.MethodPost, fmt.Sprintf("/api/macros/%s/run", created.ID), nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rr.Code, rr.Body.String())
	}
}

func TestSearchEndpoint(t *testing.T) {
	server, store, cleanup := newTestServer(t)
	defer cleanup()

	ctx := context.Background()
	sess, _ := store.StartSession(ctx, "bigpickle", "big-pickle", "test")
	turn, _ := store.RecordTurn(ctx, sess.ID, "user", "hello", nil, nil, 10)
	decision, _ := store.RecordDecision(ctx, turn.ID, sess.ID, "tool_call", "run_shell: ls", "list files before editing")
	_, _ = store.ExtractLearning(ctx, decision.ID, "list files before editing", "all")

	// Give FTS a moment to index.
	time.Sleep(50 * time.Millisecond)

	rr := makeRequest(t, server.router, http.MethodGet, "/api/search?q=list+files", nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rr.Code, rr.Body.String())
	}

	var resp map[string][]searchResultResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(resp["results"]) == 0 {
		t.Fatal("expected search results")
	}
}

func TestStatsEndpoint(t *testing.T) {
	server, store, cleanup := newTestServer(t)
	defer cleanup()

	ctx := context.Background()
	sess, _ := store.StartSession(ctx, "bigpickle", "big-pickle", "test")
	turn, _ := store.RecordTurn(ctx, sess.ID, "user", "hello", nil, nil, 10)
	_, _ = store.RecordDecision(ctx, turn.ID, sess.ID, "tool_call", "run_shell: ls", "list files")
	_, _ = store.ExtractLearning(ctx, 0, "test pattern", "all")

	rr := makeRequest(t, server.router, http.MethodGet, "/api/stats", nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rr.Code, rr.Body.String())
	}

	var resp statsResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.TotalSessions < 1 {
		t.Fatalf("expected at least 1 session, got %d", resp.TotalSessions)
	}
}

func TestSettingsEndpoint(t *testing.T) {
	dir := t.TempDir()
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("chdir: %v", err)
	}

	store, err := memory.Open(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("open memory store: %v", err)
	}
	defer store.Close()

	cfg := utils.DefaultConfig()
	server := New(store, cfg, 0)
	server.router = http.NewServeMux()
	server.registerAPIRoutes()

	// GET settings
	rr := makeRequest(t, server.router, http.MethodGet, "/api/settings", nil)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rr.Code, rr.Body.String())
	}

	var initial settingsResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &initial); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if initial.DefaultProvider != cfg.Provider {
		t.Fatalf("expected provider %s, got %s", cfg.Provider, initial.DefaultProvider)
	}

	// PUT settings
	rr = makeRequest(t, server.router, http.MethodPut, "/api/settings", map[string]interface{}{
		"defaultProvider": "mistral",
		"defaultModel":    "codestral-latest",
		"maxTokens":       2048,
		"safeMode":        "off",
	})
	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rr.Code, rr.Body.String())
	}

	var updated settingsResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &updated); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if updated.DefaultProvider != "mistral" {
		t.Fatalf("expected provider mistral, got %s", updated.DefaultProvider)
	}
	if updated.MaxTokens != 2048 {
		t.Fatalf("expected maxTokens 2048, got %d", updated.MaxTokens)
	}

	// Verify config.yaml was written.
	data, err := os.ReadFile("config.yaml")
	if err != nil {
		t.Fatalf("read config.yaml: %v", err)
	}
	if !bytes.Contains(data, []byte("mistral")) {
		t.Fatalf("config.yaml should contain mistral, got:\n%s", string(data))
	}
}

func TestStaticFallback(t *testing.T) {
	server, _, cleanup := newTestServer(t)
	defer cleanup()

	// Register static routes using the embedded placeholder dist.
	server.registerStaticRoutes()

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()
	server.router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200 for SPA fallback, got %d", rr.Code)
	}
	if !strings.Contains(rr.Body.String(), "Dashboard") {
		t.Fatalf("expected index.html content, got %s", rr.Body.String())
	}
}

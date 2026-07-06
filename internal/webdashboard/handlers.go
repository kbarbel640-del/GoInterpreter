package webdashboard

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode"

	"gopkg.in/yaml.v3"

	"github.com/kbarbel640-del/GoInterpreter/internal/memory"
	"github.com/kbarbel640-del/GoInterpreter/internal/utils"
)

// titleCase capitalizes the first letter of a string.
func titleCase(s string) string {
	if s == "" {
		return ""
	}
	r := []rune(s)
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}

// ---------------------------------------------------------------------------
// Shared helpers
// ---------------------------------------------------------------------------

func writeJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		// Log but don't modify headers after WriteHeader.
		_ = err
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func parseID(path, prefix string) (int64, bool) {
	s := strings.TrimPrefix(path, prefix)
	s = strings.Trim(s, "/")
	parts := strings.Split(s, "/")
	if len(parts) == 0 || parts[0] == "" {
		return 0, false
	}
	id, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return 0, false
	}
	return id, true
}

func queryInt(r *http.Request, key string, defaultVal int) int {
	v := r.URL.Query().Get(key)
	if v == "" {
		return defaultVal
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return defaultVal
	}
	return n
}

// formatTime formats a time as RFC3339; nil times become empty string.
func formatTime(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format(time.RFC3339)
}

// ---------------------------------------------------------------------------
// Providers
// ---------------------------------------------------------------------------

type providerResponse struct {
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	CanonicalName   string   `json:"canonicalName"`
	Status          string   `json:"status"`
	APIKey          string   `json:"apiKey"`
	Model           string   `json:"model"`
	AvailableModels []string `json:"availableModels"`
	BaseURL         string   `json:"baseURL"`
	NeedsAPIKey     bool     `json:"needsAPIKey"`
	IsActive        bool     `json:"isActive"`
}

type providersResponse struct {
	Providers      []providerResponse `json:"providers"`
	ActiveProvider string             `json:"activeProvider"`
	ActiveModel    string             `json:"activeModel"`
}

func (s *Server) handleProviders() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}

		providers := utils.AllProviders()
		active := strings.ToLower(s.cfg.Provider)

		var resp []providerResponse
		for _, p := range providers {
			status := "inactive"
			if strings.ToLower(p.Name) == active {
				status = "active"
			}
			key := ""
			if v := os.Getenv(p.APIKeyEnv); v != "" {
				key = utils.MaskAPIKey(v)
			}

			available := []string{}
			if p.DefaultModel != "" {
				available = append(available, p.DefaultModel)
			}

			resp = append(resp, providerResponse{
				ID:              p.Name,
				Name:            titleCase(p.Name),
				CanonicalName:   p.Name,
				Status:          status,
				APIKey:          key,
				Model:           p.DefaultModel,
				AvailableModels: available,
				BaseURL:         p.BaseURL,
				NeedsAPIKey:     p.NeedsAPIKey,
				IsActive:        strings.ToLower(p.Name) == active,
			})
		}

		writeJSON(w, http.StatusOK, providersResponse{
			Providers:      resp,
			ActiveProvider: s.cfg.Provider,
			ActiveModel:    s.cfg.Model,
		})
	}
}

type setActiveProviderRequest struct {
	Provider string `json:"provider"`
	Model    string `json:"model"`
}

func (s *Server) handleSetActiveProvider() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}

		var req setActiveProviderRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid JSON")
			return
		}

		if req.Provider == "" {
			writeError(w, http.StatusBadRequest, "provider is required")
			return
		}

		s.cfg.Provider = req.Provider
		if req.Model != "" {
			s.cfg.Model = req.Model
		}
		utils.ApplyProviderDefaults(s.cfg)

		writeJSON(w, http.StatusOK, map[string]string{
			"provider": s.cfg.Provider,
			"model":    s.cfg.Model,
		})
	}
}

// ---------------------------------------------------------------------------
// Sessions
// ---------------------------------------------------------------------------

type sessionResponse struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Provider    string `json:"provider"`
	Model       string `json:"model"`
	Project     string `json:"project"`
	Status      string `json:"status"`
	StartedAt   string `json:"startedAt"`
	EndedAt     string `json:"endedAt"`
	Turns       int    `json:"turns"`
	TokensTotal int    `json:"tokensTotal"`
	Cost        int    `json:"cost"`
}

func sessionToResponse(sess memory.Session) sessionResponse {
	status := "active"
	if sess.EndedAt != nil {
		status = "completed"
	}
	return sessionResponse{
		ID:          fmt.Sprintf("%d", sess.ID),
		Title:       sess.Description,
		Provider:    sess.Provider,
		Model:       sess.Model,
		Project:     sess.Project,
		Status:      status,
		StartedAt:   sess.StartedAt.Format(time.RFC3339),
		EndedAt:     formatTime(sess.EndedAt),
		Turns:       0,
		TokensTotal: 0,
		Cost:        0,
	}
}

func (s *Server) handleSessions() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}

		limit := queryInt(r, "limit", 100)
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()

		var sessions []memory.Session
		var err error
		if s.store != nil {
			sessions, err = s.store.ListSessions(ctx, limit)
			if err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
		}

		resp := make([]sessionResponse, 0, len(sessions))
		for _, sess := range sessions {
			resp = append(resp, sessionToResponse(sess))
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"sessions": resp})
	}
}

func (s *Server) handleSessionDetail() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}

		id, ok := parseID(r.URL.Path, "/api/sessions/")
		if !ok {
			writeError(w, http.StatusBadRequest, "invalid session id")
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()

		if s.store == nil {
			writeError(w, http.StatusNotFound, "session not found")
			return
		}

		sess, err := s.store.GetSession(ctx, id)
		if err != nil {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}

		turns, err := s.store.GetTurns(ctx, id)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}

		resp := sessionToResponse(*sess)
		resp.Turns = len(turns)

		// Count total tokens from turns.
		for _, t := range turns {
			resp.TokensTotal += t.TokensUsed
		}

		writeJSON(w, http.StatusOK, resp)
	}
}

// ---------------------------------------------------------------------------
// Turns
// ---------------------------------------------------------------------------

type turnResponse struct {
	ID        string `json:"id"`
	SessionID string `json:"sessionId"`
	Type      string `json:"type"`
	Role      string `json:"role"`
	Content   string `json:"content"`
	Timestamp string `json:"timestamp"`
	Tokens    int    `json:"tokens"`
}

// ---------------------------------------------------------------------------
// Decisions
// ---------------------------------------------------------------------------

type decisionResponse struct {
	ID        string  `json:"id"`
	SessionID string  `json:"sessionId"`
	Type      string  `json:"type"`
	Action    string  `json:"action"`
	Reasoning string  `json:"reasoning"`
	Outcome   string  `json:"outcome"`
	Score     float64 `json:"score"`
	Confidence float64 `json:"confidence"`
	Feedback  string  `json:"feedback"`
	Timestamp string  `json:"timestamp"`
	ToolUsed  string  `json:"toolUsed"`
}

func decisionToResponse(d memory.Decision) decisionResponse {
	outcome := d.Outcome
	if outcome == "" {
		outcome = "pending"
	}
	decisionType := d.DecisionType
	if decisionType == "" {
		decisionType = "other"
	}
	return decisionResponse{
		ID:         fmt.Sprintf("%d", d.ID),
		SessionID:  fmt.Sprintf("%d", d.SessionID),
		Type:       decisionType,
		Action:     d.Action,
		Reasoning:  d.Reasoning,
		Outcome:    outcome,
		Score:      d.RelevanceScore,
		Confidence: d.RelevanceScore,
		Feedback:   d.Feedback,
		Timestamp:  d.CreatedAt.Format(time.RFC3339),
		ToolUsed:   d.Action,
	}
}

func (s *Server) handleDecisions() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()

		var decisions []memory.Decision
		if s.store != nil {
			if sessionIDStr := r.URL.Query().Get("session_id"); sessionIDStr != "" {
				sessionID, parseErr := strconv.ParseInt(sessionIDStr, 10, 64)
				if parseErr == nil {
					var listErr error
					decisions, listErr = s.store.GetDecisions(ctx, sessionID)
					if listErr != nil {
						writeError(w, http.StatusInternalServerError, listErr.Error())
						return
					}
				}
			}
		}

		resp := make([]decisionResponse, 0, len(decisions))
		for _, d := range decisions {
			resp = append(resp, decisionToResponse(d))
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"decisions": resp})
	}
}

func (s *Server) handleDecisionDetail() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			s.getDecision(w, r)
		case http.MethodPost:
			s.postDecisionFeedback(w, r)
		default:
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	}
}

func (s *Server) getDecision(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r.URL.Path, "/api/decisions/")
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid decision id")
		return
	}

	if s.store == nil {
		writeError(w, http.StatusNotFound, "decision not found")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	d, err := s.store.GetDecision(ctx, id)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, decisionToResponse(*d))
}

type decisionFeedbackRequest struct {
	Outcome  string `json:"outcome"`
	Detail   string `json:"detail"`
	Feedback string `json:"feedback"`
}

func (s *Server) postDecisionFeedback(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r.URL.Path, "/api/decisions/")
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid decision id")
		return
	}

	var req decisionFeedbackRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	if s.store == nil {
		writeError(w, http.StatusServiceUnavailable, "memory store unavailable")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	if err := s.store.UpdateDecisionOutcome(ctx, id, req.Outcome, req.Detail, req.Feedback); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// ---------------------------------------------------------------------------
// Learnings
// ---------------------------------------------------------------------------

type learningResponse struct {
	ID           string  `json:"id"`
	DecisionID   string  `json:"decisionId"`
	Category     string  `json:"category"`
	Description  string  `json:"description"`
	Context      string  `json:"context"`
	Weight       float64 `json:"weight"`
	Validated    bool    `json:"validated"`
	Invalidated  bool    `json:"invalidated"`
	TimesApplied int     `json:"timesApplied"`
	CreatedAt    string  `json:"createdAt"`
	UpdatedAt    string  `json:"updatedAt"`
}

func learningToResponse(l memory.Learning) learningResponse {
	return learningResponse{
		ID:           fmt.Sprintf("%d", l.ID),
		DecisionID:   fmt.Sprintf("%d", l.DecisionID),
		Category:     "pattern",
		Description:  l.Pattern,
		Context:      l.Context,
		Weight:       l.Weight,
		Validated:    l.Validated > 0,
		Invalidated:  l.Invalidated > 0,
		TimesApplied: l.Validated + l.Invalidated,
		CreatedAt:    l.CreatedAt.Format(time.RFC3339),
		UpdatedAt:    l.UpdatedAt.Format(time.RFC3339),
	}
}

func (s *Server) handleLearnings() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}

		limit := queryInt(r, "limit", 50)
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()

		var learnings []memory.Learning
		if s.store != nil {
			var err error
			learnings, err = s.store.GetTopLearnings(ctx, limit)
			if err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
		}

		resp := make([]learningResponse, 0, len(learnings))
		for _, l := range learnings {
			resp = append(resp, learningToResponse(l))
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"learnings": resp})
	}
}

func (s *Server) handleLearningDetail() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}

		id, ok := parseID(r.URL.Path, "/api/learnings/")
		if !ok {
			writeError(w, http.StatusBadRequest, "invalid learning id")
			return
		}

		suffix := strings.TrimPrefix(r.URL.Path, fmt.Sprintf("/api/learnings/%d", id))
		suffix = strings.Trim(suffix, "/")

		if s.store == nil {
			writeError(w, http.StatusServiceUnavailable, "memory store unavailable")
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()

		var err error
		switch suffix {
		case "validate":
			err = s.store.ValidateLearning(ctx, id)
		case "invalidate":
			err = s.store.InvalidateLearning(ctx, id)
		default:
			writeError(w, http.StatusBadRequest, "unknown action")
			return
		}

		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}
}

// ---------------------------------------------------------------------------
// Macros
// ---------------------------------------------------------------------------

type macroResponse struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Commands    []string `json:"commands"`
	Trigger     string   `json:"trigger"`
	Usage       int      `json:"usage"`
	CreatedAt   string   `json:"createdAt"`
}

func macroToResponse(m memory.Macro) macroResponse {
	return macroResponse{
		ID:          fmt.Sprintf("%d", m.ID),
		Name:        m.Name,
		Description: m.Description,
		Commands:    m.Commands,
		Trigger:     m.Trigger,
		Usage:       m.UsageCount,
		CreatedAt:   m.CreatedAt.Format(time.RFC3339),
	}
}

type createMacroRequest struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Commands    []string `json:"commands"`
	Trigger     string   `json:"trigger"`
}

func (s *Server) handleMacros() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			s.listMacros(w, r)
		case http.MethodPost:
			s.createMacro(w, r)
		default:
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	}
}

func (s *Server) listMacros(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	var macros []memory.Macro
	if s.store != nil {
		var err error
		macros, err = s.store.ListMacros(ctx)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
	}

	resp := make([]macroResponse, 0, len(macros))
	for _, m := range macros {
		resp = append(resp, macroToResponse(m))
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"macros": resp})
}

func (s *Server) createMacro(w http.ResponseWriter, r *http.Request) {
	var req createMacroRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if req.Name == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}

	if s.store == nil {
		writeError(w, http.StatusServiceUnavailable, "memory store unavailable")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	m, err := s.store.SaveMacro(ctx, req.Name, req.Description, req.Commands, req.Trigger)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, macroToResponse(*m))
}

func (s *Server) handleMacroDetail() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}

		id, ok := parseID(r.URL.Path, "/api/macros/")
		if !ok {
			writeError(w, http.StatusBadRequest, "invalid macro id")
			return
		}

		suffix := strings.TrimPrefix(r.URL.Path, fmt.Sprintf("/api/macros/%d", id))
		suffix = strings.Trim(suffix, "/")
		if suffix != "run" {
			writeError(w, http.StatusBadRequest, "unknown action")
			return
		}

		if s.store == nil {
			writeError(w, http.StatusServiceUnavailable, "memory store unavailable")
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()

		if err := s.store.IncrementMacroUsage(ctx, id); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}
}

// ---------------------------------------------------------------------------
// Search
// ---------------------------------------------------------------------------

type searchResultResponse struct {
	Type      string  `json:"type"`
	ID        string  `json:"id"`
	Title     string  `json:"title"`
	Content   string  `json:"content"`
	Score     float64 `json:"score"`
	CreatedAt string  `json:"createdAt"`
}

func (s *Server) handleSearch() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}

		q := r.URL.Query().Get("q")
		if q == "" {
			writeJSON(w, http.StatusOK, map[string]interface{}{"results": []searchResultResponse{}})
			return
		}

		limit := queryInt(r, "limit", 20)
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()

		var results []memory.SearchResult
		if s.store != nil {
			var err error
			results, err = s.store.Search(ctx, q, limit)
			if err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
		}

		resp := make([]searchResultResponse, 0, len(results))
		for _, res := range results {
			resp = append(resp, searchResultResponse{
				Type:      res.Type,
				ID:        fmt.Sprintf("%d", res.ID),
				Title:     res.Title,
				Content:   res.Content,
				Score:     res.Score,
				CreatedAt: res.CreatedAt.Format(time.RFC3339),
			})
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"results": resp})
	}
}

// ---------------------------------------------------------------------------
// Stats
// ---------------------------------------------------------------------------

type statsResponse struct {
	ActiveSessions   int     `json:"activeSessions"`
	TotalSessions    int     `json:"totalSessions"`
	TotalDecisions   int     `json:"totalDecisions"`
	SuccessDecisions int     `json:"successDecisions"`
	SuccessRate      int     `json:"successRate"`
	TotalLearnings   int     `json:"totalLearnings"`
	ValidatedLearnings int   `json:"validatedLearnings"`
	ActiveProviders  int     `json:"activeProviders"`
	TotalProviders   int     `json:"totalProviders"`
	TotalTurns       int     `json:"totalTurns"`
	TotalTokens      int     `json:"totalTokens"`
	TotalCost        float64 `json:"totalCost"`
}

func (s *Server) handleStats() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()

		stats := statsResponse{
			ActiveProviders: 1,
			TotalProviders:  len(utils.AllProviders()),
		}

		if s.store == nil {
			writeJSON(w, http.StatusOK, stats)
			return
		}

		sessions, err := s.store.ListSessions(ctx, 10000)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}

		stats.TotalSessions = len(sessions)
		for _, sess := range sessions {
			if sess.EndedAt == nil {
				stats.ActiveSessions++
			}
			turns, err := s.store.GetTurns(ctx, sess.ID)
			if err == nil {
				stats.TotalTurns += len(turns)
				for _, t := range turns {
					stats.TotalTokens += t.TokensUsed
				}
			}
		}

		// Count decisions across all sessions.
		for _, sess := range sessions {
			decisions, err := s.store.GetDecisions(ctx, sess.ID)
			if err != nil {
				continue
			}
			stats.TotalDecisions += len(decisions)
			for _, d := range decisions {
				if d.Outcome == "success" {
					stats.SuccessDecisions++
				}
			}
		}

		if stats.TotalDecisions > 0 {
			stats.SuccessRate = (stats.SuccessDecisions * 100) / stats.TotalDecisions
		}

		learnings, err := s.store.GetTopLearnings(ctx, 10000)
		if err == nil {
			stats.TotalLearnings = len(learnings)
			for _, l := range learnings {
				if l.Validated > 0 {
					stats.ValidatedLearnings++
				}
			}
		}

		// Cost is not tracked precisely yet.
		stats.TotalCost = 0

		writeJSON(w, http.StatusOK, stats)
	}
}

// ---------------------------------------------------------------------------
// Settings
// ---------------------------------------------------------------------------

type settingsResponse struct {
	DefaultProvider    string `json:"defaultProvider"`
	DefaultModel       string `json:"defaultModel"`
	SafeMode           string `json:"safeMode"`
	MaxTokens          int    `json:"maxTokens"`
	MaxContextTokens   int    `json:"maxContextTokens"`
	ContextWindow      int    `json:"contextWindow"`
	VoiceEnabled       bool   `json:"voiceEnabled"`
	VoiceInputDevice   string `json:"voiceInputDevice"`
	VoiceOutputDevice  string `json:"voiceOutputDevice"`
	InputVolume        float64 `json:"inputVolume"`
	OutputVolume       float64 `json:"outputVolume"`
	AutoCommit         bool   `json:"autoCommit"`
	Theme              string `json:"theme"`
	APIKey             string `json:"apiKey"`
	BaseURL            string `json:"baseURL"`
	Verbose            bool   `json:"verbose"`
	AutoRun            bool   `json:"autoRun"`
}

func (s *Server) handleSettings() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			s.getSettings(w, r)
		case http.MethodPut:
			s.updateSettings(w, r)
		default:
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	}
}

func (s *Server) getSettings(w http.ResponseWriter, r *http.Request) {
	resp := settingsResponse{
		DefaultProvider:  s.cfg.Provider,
		DefaultModel:     s.cfg.Model,
		SafeMode:         s.cfg.SafeMode,
		MaxTokens:        s.cfg.MaxTokens,
		MaxContextTokens: s.cfg.MaxContextTokens,
		ContextWindow:    s.cfg.MaxContextTokens,
		VoiceEnabled:     s.cfg.Voice.NarratorEnabled,
		VoiceInputDevice: s.cfg.Voice.Audio.InputDevice,
		VoiceOutputDevice: s.cfg.Voice.Audio.OutputDevice,
		InputVolume:      s.cfg.Voice.Audio.InputVolume,
		OutputVolume:     s.cfg.Voice.Audio.OutputVolume,
		AutoCommit:       false,
		Theme:            "dark",
		APIKey:           utils.MaskAPIKey(s.cfg.APIKey),
		BaseURL:          s.cfg.BaseURL,
		Verbose:          s.cfg.Verbose,
		AutoRun:          s.cfg.AutoRun,
	}
	writeJSON(w, http.StatusOK, resp)
}

type updateSettingsRequest struct {
	DefaultProvider   string  `json:"defaultProvider"`
	DefaultModel      string  `json:"defaultModel"`
	SafeMode          string  `json:"safeMode"`
	MaxTokens         int     `json:"maxTokens"`
	MaxContextTokens  int     `json:"maxContextTokens"`
	ContextWindow     int     `json:"contextWindow"`
	VoiceEnabled      bool    `json:"voiceEnabled"`
	VoiceInputDevice  string  `json:"voiceInputDevice"`
	VoiceOutputDevice string  `json:"voiceOutputDevice"`
	InputVolume       float64 `json:"inputVolume"`
	OutputVolume      float64 `json:"outputVolume"`
	AutoCommit        bool    `json:"autoCommit"`
	Theme             string  `json:"theme"`
	APIKey            string  `json:"apiKey"`
	BaseURL           string  `json:"baseURL"`
	Verbose           bool    `json:"verbose"`
	AutoRun           bool    `json:"autoRun"`
}

func (s *Server) updateSettings(w http.ResponseWriter, r *http.Request) {
	var req updateSettingsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	if req.DefaultProvider != "" {
		s.cfg.Provider = req.DefaultProvider
	}
	if req.DefaultModel != "" {
		s.cfg.Model = req.DefaultModel
	}
	if req.SafeMode != "" {
		s.cfg.SafeMode = req.SafeMode
	}
	if req.MaxTokens > 0 {
		s.cfg.MaxTokens = req.MaxTokens
	}
	if req.MaxContextTokens > 0 {
		s.cfg.MaxContextTokens = req.MaxContextTokens
	}
	if req.ContextWindow > 0 {
		s.cfg.MaxContextTokens = req.ContextWindow
	}
	if req.BaseURL != "" {
		s.cfg.BaseURL = req.BaseURL
	}
	s.cfg.Voice.NarratorEnabled = req.VoiceEnabled
	s.cfg.Voice.Audio.InputDevice = req.VoiceInputDevice
	s.cfg.Voice.Audio.OutputDevice = req.VoiceOutputDevice
	s.cfg.Voice.Audio.InputVolume = req.InputVolume
	s.cfg.Voice.Audio.OutputVolume = req.OutputVolume
	s.cfg.Verbose = req.Verbose
	s.cfg.AutoRun = req.AutoRun

	// Only update API key if a new non-masked value was provided.
	if req.APIKey != "" && !strings.Contains(req.APIKey, "•") && !strings.Contains(req.APIKey, "*") {
		s.cfg.APIKey = req.APIKey
	}

	utils.ApplyProviderDefaults(s.cfg)

	data, err := yaml.Marshal(s.cfg)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to marshal config")
		return
	}

	if err := os.WriteFile("config.yaml", data, 0o600); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to write config.yaml")
		return
	}

	s.getSettings(w, r)
}

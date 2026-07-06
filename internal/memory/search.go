// Package memory provides an embedded SQLite memory system for GoInterpreter.
package memory

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

const (
	// FTS5 search query over reasoning, learning patterns, and actions.
	searchFTS = `
		SELECT 'decision' as type, d.id, d.action as title, d.reasoning as content, rank as score, d.created_at
		FROM memory_fts fts
		JOIN decisions d ON fts.rowid = d.id
		WHERE memory_fts MATCH ?
		UNION ALL
		SELECT 'learning' as type, l.id, l.pattern as title, l.context as content, rank as score, l.created_at
		FROM memory_fts fts2
		JOIN learnings l ON fts2.rowid = l.id + 1000000000
		WHERE memory_fts MATCH ?
		ORDER BY score ASC
		LIMIT ?
	`

	// Find similar decisions by keyword matching on action.
	findSimilarDecisions = `
		SELECT id, turn_id, session_id, decision_type, action, reasoning,
		       outcome, outcome_detail, relevance_score, feedback, created_at
		FROM decisions
		WHERE action LIKE ?
		ORDER BY relevance_score DESC, created_at DESC
		LIMIT ?
	`
)

// Search performs a full-text search over reasoning, learning patterns, and actions.
func (s *SQLiteStore) Search(ctx context.Context, query string, limit int) ([]SearchResult, error) {
	if limit <= 0 {
		limit = 10
	}

	// Escape FTS5 special characters and wrap terms.
	escaped := escapeFTS5(query)

	rows, err := s.db.QueryContext(ctx, searchFTS, escaped, escaped, limit)
	if err != nil {
		// FTS5 may error on empty database or malformed queries.
		if isFTSError(err) {
			return []SearchResult{}, nil
		}
		return nil, fmt.Errorf("search: %w", err)
	}
	defer rows.Close()

	var results []SearchResult
	for rows.Next() {
		var result SearchResult
		var contentNull sql.NullString

		err := rows.Scan(
			&result.Type, &result.ID, &result.Title,
			&contentNull, &result.Score, &result.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan search result: %w", err)
		}

		result.Content = nullString(contentNull)
		results = append(results, result)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate search results: %w", err)
	}

	return results, nil
}

// FindSimilarDecisions finds decisions with similar actions using keyword matching.
func (s *SQLiteStore) FindSimilarDecisions(ctx context.Context, action string, limit int) ([]Decision, error) {
	if limit <= 0 {
		limit = 10
	}

	// Build a LIKE pattern from the action string.
	// Extract significant words (longer than 2 characters) and build OR-like patterns.
	keywords := extractKeywords(action)
	if len(keywords) == 0 {
		return []Decision{}, nil
	}

	// Use the most significant keyword for LIKE matching.
	pattern := "%" + keywords[0] + "%"

	rows, err := s.db.QueryContext(ctx, findSimilarDecisions, pattern, limit)
	if err != nil {
		return nil, fmt.Errorf("find similar decisions: %w", err)
	}
	defer rows.Close()

	return scanDecisions(rows)
}

// escapeFTS5 escapes special characters for FTS5 MATCH queries.
// FTS5 special chars: " * ( ) AND OR NOT
func escapeFTS5(query string) string {
	// Remove or escape FTS5 special characters.
	replacer := strings.NewReplacer(
		"\"", " ",
		"*", " ",
		"(", " ",
		")", " ",
	)
	cleaned := replacer.Replace(query)

	// Replace multiple spaces with single space.
	cleaned = strings.Join(strings.Fields(cleaned), " ")

	// Quote the entire query to handle special characters.
	if cleaned == "" {
		return ""
	}

	// Prefix each term with * for partial matching.
	terms := strings.Fields(cleaned)
	for i, term := range terms {
		terms[i] = term + "*"
	}

	return strings.Join(terms, " ")
}

// extractKeywords extracts significant words from a string.
func extractKeywords(text string) []string {
	words := strings.FieldsFunc(text, func(r rune) bool {
		return r == ' ' || r == '\t' || r == '\n' || r == '\r' ||
			r == ',' || r == '.' || r == ';' || r == ':' ||
			r == '(' || r == ')' || r == '[' || r == ']' ||
			r == '{' || r == '}' || r == '"' || r == '\''
	})

	var keywords []string
	for _, w := range words {
		w = strings.ToLower(strings.TrimSpace(w))
		if len(w) > 2 {
			keywords = append(keywords, w)
		}
	}

	return keywords
}

// isFTSError checks if an error is related to FTS5.
func isFTSError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "fts") ||
		strings.Contains(msg, "no such table")
}

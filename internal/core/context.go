// context.go — token estimation and conversation history trimming.
package core

import (
	"github.com/kbarbel640-del/GoInterpreter/internal/messages"
)

// EstimateTokens returns a rough estimate of the total tokens in the conversation.
// Uses the heuristic: 1 token ≈ 4 characters (works for English/code).
func (i *Interpreter) EstimateTokens() int {
	total := 0
	for _, m := range i.Messages {
		total += (len(m.Content) + 3) / 4
		for _, tc := range m.ToolCalls {
			total += (len(tc.Function.Arguments) + 3) / 4
		}
	}
	return total
}

// ContextStats returns message counts by role.
func (i *Interpreter) ContextStats() (user, assistant, tool int) {
	for _, m := range i.Messages {
		switch m.Role {
		case messages.RoleUser:
			user++
		case messages.RoleAssistant:
			assistant++
		case messages.RoleTool:
			tool++
		}
	}
	return
}

// TrimHistory removes the oldest messages until at most `keep` messages remain.
// System messages are never removed. At minimum 2 messages are always kept
// (the most recent user + assistant pair) regardless of `keep`.
func (i *Interpreter) TrimHistory(keep int) int {
	if keep < 2 {
		keep = 2
	}
	if len(i.Messages) <= keep {
		return 0
	}

	// Find and preserve system messages at the start.
	systemEnd := 0
	for systemEnd < len(i.Messages) && i.Messages[systemEnd].Role == messages.RoleSystem {
		systemEnd++
	}

	nonSystem := i.Messages[systemEnd:]
	if len(nonSystem) <= keep {
		return 0
	}

	// Drop the oldest non-system messages.
	drop := len(nonSystem) - keep
	i.Messages = append(i.Messages[:systemEnd], nonSystem[drop:]...)
	return drop
}

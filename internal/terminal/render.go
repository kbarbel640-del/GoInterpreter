// render.go handles terminal output rendering using glamour for markdown.
package terminal

import (
	"github.com/charmbracelet/glamour"
)

// Renderer renders markdown text for terminal display.
// When disabled it returns the input unchanged (plain text fallback).
type Renderer struct {
	gr      *glamour.TermRenderer
	enabled bool
}

// NewRenderer creates a glamour-backed renderer with auto-detected terminal style.
// Falls back gracefully if glamour initialization fails.
func NewRenderer() *Renderer {
	gr, err := glamour.NewTermRenderer(
		glamour.WithAutoStyle(),
		glamour.WithWordWrap(100),
	)
	if err != nil {
		return &Renderer{enabled: false}
	}
	return &Renderer{gr: gr, enabled: true}
}

// Render formats text as markdown for the terminal.
// If disabled or glamour fails, returns the original text.
func (r *Renderer) Render(text string) string {
	if !r.enabled || r.gr == nil {
		return text
	}
	out, err := r.gr.Render(text)
	if err != nil {
		return text
	}
	return out
}

// Toggle switches rendering on/off and returns the new state.
func (r *Renderer) Toggle() bool {
	r.enabled = !r.enabled
	return r.enabled
}

// Enabled returns whether markdown rendering is currently active.
func (r *Renderer) Enabled() bool {
	return r.enabled
}

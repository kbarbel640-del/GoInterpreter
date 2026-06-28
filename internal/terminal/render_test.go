package terminal

import (
	"strings"
	"testing"
)

func TestNewRenderer_NotNil(t *testing.T) {
	r := NewRenderer()
	if r == nil {
		t.Fatal("NewRenderer() returned nil")
	}
}

func TestRenderer_EnabledByDefault(t *testing.T) {
	r := NewRenderer()
	if !r.Enabled() {
		t.Error("renderer should be enabled by default")
	}
}

func TestRenderer_Toggle(t *testing.T) {
	r := NewRenderer()
	on := r.Toggle()
	if on {
		t.Error("Toggle() after enabled should return false")
	}
	if r.Enabled() {
		t.Error("renderer should be disabled after toggle")
	}
	on = r.Toggle()
	if !on {
		t.Error("Toggle() again should return true")
	}
}

func TestRenderer_PlainFallback(t *testing.T) {
	r := NewRenderer()
	r.Toggle() // disable
	text := "hello world"
	got := r.Render(text)
	if got != text {
		t.Errorf("disabled renderer should return input unchanged; got %q", got)
	}
}

func TestRenderer_RendersCodeBlock(t *testing.T) {
	r := NewRenderer()
	if !r.Enabled() {
		t.Skip("glamour not available")
	}
	md := "```bash\necho hello\n```"
	out := r.Render(md)
	// Glamour adds ANSI escape codes — just check the raw code is present.
	if !strings.Contains(out, "echo hello") {
		t.Errorf("rendered output missing code content; got %q", out)
	}
}

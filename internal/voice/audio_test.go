package voice

import (
	"strings"
	"testing"
)

func TestHasAudioHardwareDoesNotPanic(t *testing.T) {
	// On CI/VPS environments this should return false; on dev machines true.
	// The important part is that it does not panic and runs quickly.
	_ = HasAudioHardware()
}

func TestCheckAudioTools(t *testing.T) {
	err := CheckAudioTools()
	// In container/VPS environments arecord/aplay may be missing.
	// We only assert that the error message is helpful when it fails.
	if err != nil && !strings.Contains(err.Error(), "not found") {
		t.Fatalf("unexpected error message: %v", err)
	}
}

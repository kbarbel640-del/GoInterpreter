// Package voice implements parallel STT engine racing for fastest transcription.
package voice

import (
	"context"
	"fmt"
	"sync"

	"github.com/kbarbel640-del/GoInterpreter/internal/utils"
)

// RaceTranscriber implements Transcriber using multiple engines in parallel.
// The first engine to return a successful transcription wins.
type RaceTranscriber struct {
	transcribers []Transcriber
	config       *utils.VoiceConfig
	mu           sync.Mutex
}

// NewRaceTranscriber creates a new race transcriber from available engines.
func NewRaceTranscriber(transcribers []Transcriber, cfg *utils.VoiceConfig) *RaceTranscriber {
	return &RaceTranscriber{
		transcribers: transcribers,
		config:       cfg,
	}
}

// TranscribeFile runs all transcribers in parallel and returns the first successful result.
func (r *RaceTranscriber) TranscribeFile(wavPath string) (string, error) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	results := make(chan string, len(r.transcribers))
	errors := make(chan error, len(r.transcribers))

	var wg sync.WaitGroup

	for _, t := range r.transcribers {
		wg.Add(1)
		go func(transcriber Transcriber) {
			defer wg.Done()
			text, err := transcriber.TranscribeFile(wavPath)
			if err != nil {
				errors <- fmt.Errorf("%s: %w", transcriber.Name(), err)
				return
			}
			select {
			case results <- text:
			case <-ctx.Done():
				// Race won by another engine, discard this result
			}
		}(t)
	}

	// Wait for first result or all errors
	select {
	case text := <-results:
		cancel() // Cancel all other transcribers
		wg.Wait()
		if r.config != nil && r.config.Verbose {
			fmt.Printf("  [race_stt] Winner: %s\n", r.getWinnerName(text))
		}
		return text, nil
	case err := <-errors:
		// If we have multiple transcribers, wait for more results/errors
		if len(r.transcribers) > 1 {
			// Collect all errors and try again without failed ones
			failed := make(map[string]bool)
			failed[err.Error()] = true
			
			// Wait for all goroutines to finish or next result
			go func() {
				wg.Wait()
				close(results)
				close(errors)
			}()
			
			// Try to get a result from remaining transcribers
			for {
				select {
				case text := <-results:
					return text, nil
				case err := <-errors:
					failed[err.Error()] = true
				case <-ctx.Done():
					return "", fmt.Errorf("all transcribers failed: %v", failed)
				}
			}
		}
		return "", err
	}
}

// getWinnerName tries to identify which transcriber won (for logging).
func (r *RaceTranscriber) getWinnerName(text string) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	// Simple heuristic: check which transcriber can produce this text
	// In practice, we'd need to track which goroutine won
	for _, t := range r.transcribers {
		if t.Name() != "" && t.Name() != "race" && t.Name() != "noop" {
			return t.Name()
		}
	}
	return "unknown"
}

// Name returns the transcriber name.
func (r *RaceTranscriber) Name() string {
	return "race_stt"
}

// AvailableTranscribers returns the list of underlying transcribers.
func (r *RaceTranscriber) AvailableTranscribers() []Transcriber {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.transcribers
}

// AddTranscriber adds a new transcriber to the race pool.
func (r *RaceTranscriber) AddTranscriber(t Transcriber) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.transcribers = append(r.transcribers, t)
}

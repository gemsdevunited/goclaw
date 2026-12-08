package cmd

import "testing"

func TestShouldIgnoreKGMemoryPath(t *testing.T) {
	// Default patterns ignore daily-notes and curator-run logs
	if !shouldIgnoreKGMemoryPath("memory/daily-notes/2026-12-08.md", nil) {
		t.Fatal("expected default patterns to ignore memory/daily-notes/*")
	}
	if !shouldIgnoreKGMemoryPath("memory/2026-12-08-curator-run.md", nil) {
		t.Fatal("expected default patterns to ignore *curator-run*")
	}
	if shouldIgnoreKGMemoryPath("MEMORY.md", nil) {
		t.Fatal("did not expect default patterns to ignore MEMORY.md")
	}
	// Explicit empty slice disables ignore patterns
	if shouldIgnoreKGMemoryPath("memory/daily-notes/2026-12-08.md", []string{}) {
		t.Fatal("expected explicit empty slice to allow all memory paths")
	}
}

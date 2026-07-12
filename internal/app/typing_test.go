package app

import (
	"testing"
	"time"
)

func TestPrepareLines(t *testing.T) {
	text := "the quick brown fox jumps over the lazy dog"
	maxLen := 20
	lines := PrepareLines(text, maxLen)

	if len(lines) == 0 {
		t.Fatalf("Expected lines to be generated, got empty slice")
	}

	// Verify words wrap correctly and don't exceed maxLen
	for i, l := range lines {
		lineLen := 0
		for _, w := range l.Words {
			lineLen += len(w.Text)
		}
		// Add spaces between words
		lineLen += len(l.Words) - 1
		if lineLen > maxLen {
			t.Errorf("Line %d exceeds max length of %d: got %d", i, maxLen, lineLen)
		}
	}
}

func TestGetCurrentLineIndex(t *testing.T) {
	lines := []Line{
		{
			Words: []Word{
				{Text: "the", StartIdx: 0},
				{Text: "quick", StartIdx: 4},
			},
		},
		{
			Words: []Word{
				{Text: "brown", StartIdx: 10},
				{Text: "fox", StartIdx: 16},
			},
		},
	}

	// Cursor at index 0 (inside first line, word "the")
	if idx := GetCurrentLineIndex(lines, 0); idx != 0 {
		t.Errorf("Expected current line to be 0 for cursor index 0, got %d", idx)
	}

	// Cursor at index 8 (inside first line, after "quick")
	if idx := GetCurrentLineIndex(lines, 8); idx != 0 {
		t.Errorf("Expected current line to be 0 for cursor index 8, got %d", idx)
	}

	// Cursor at index 10 (start of second line, word "brown")
	if idx := GetCurrentLineIndex(lines, 10); idx != 1 {
		t.Errorf("Expected current line to be 1 for cursor index 10, got %d", idx)
	}

	// Cursor beyond text (should return last line index)
	if idx := GetCurrentLineIndex(lines, 30); idx != 1 {
		t.Errorf("Expected current line to be last line (1) for out of bounds cursor, got %d", idx)
	}
}

func TestCalculateStats(t *testing.T) {
	now := time.Now()
	m := AppModel{
		Test: TypingTest{
			Active:       false,
			Finished:     true,
			TargetText:   "hello world",
			InputBuffer:  []rune("hello world"),
			RawKeyPress:  11,
			CorrectPress: 11,
			StartTime:    now,
			EndTime:      now.Add(12 * time.Second), // exactly 12s = 0.2 min
		},
		Skipped: make(map[int]bool),
	}

	wpm, raw, acc := m.CalculateStats()

	// 11 correct characters = 2.2 standard words
	// 2.2 words / 0.2 minutes = 11.0 WPM
	if wpm != 11.0 {
		t.Errorf("Expected WPM to be 11.0, got %.1f", wpm)
	}

	if raw != 11.0 {
		t.Errorf("Expected Raw WPM to be 11.0, got %.1f", raw)
	}

	if acc != 100.0 {
		t.Errorf("Expected Accuracy to be 100.0, got %.1f", acc)
	}
}

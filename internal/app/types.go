package app

import (
	"time"
)

type ViewState int

const (
	ViewMenu ViewState = iota
	ViewTyping
	ViewTips
	ViewStats
	ViewTheme
)

type Language int

const (
	LangPortuguese Language = iota
	LangEnglish
)

func (l Language) String() string {
	switch l {
	case LangPortuguese:
		return "portugues"
	case LangEnglish:
		return "english"
	default:
		return "unknown"
	}
}

type PracticeMode int

const (
	ModeTime PracticeMode = iota
	ModeWords
)

type TypingTest struct {
	Mode         PracticeMode
	Language     Language
	Duration     time.Duration // for ModeTime (15s, 30s, 60s)
	WordCount    int           // for ModeWords (10, 25, 50, 100)
	IsDaily      bool          // true if it is the daily challenge
	TargetText   string        // The full string to be typed
	InputBuffer  []rune        // Characters typed so far (raw)
	RawKeyPress  int           // Total keys pressed (including mistakes and backspaces)
	CorrectPress int           // Correct keys pressed (overall)
	StartTime    time.Time     // When typing first started
	EndTime      time.Time     // When typing ended
	Active       bool          // Test is running
	Finished     bool          // Test completed
	HistorySaved bool          // Whether this run has been recorded
}

type HistoryEntry struct {
	Date      time.Time `json:"date"`
	WPM       float64   `json:"wpm"`
	RawWPM    float64   `json:"raw_wpm"`
	Accuracy  float64   `json:"accuracy"`
	Duration  float64   `json:"duration"` // in seconds
	IsDaily   bool      `json:"is_daily"`
	WordCount int       `json:"word_count"`
	Language  string    `json:"language"`
}

type UserConfig struct {
	ThemeIndex  int            `json:"theme_index"`
	History     []HistoryEntry `json:"history"`
	DailyStreak int            `json:"daily_streak"`
	LastDaily   string         `json:"last_daily"` // "YYYY-MM-DD" format
}

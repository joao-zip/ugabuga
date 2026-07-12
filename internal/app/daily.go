package app

import (
	"math/rand"
	"strings"
	"time"
)

// GenerateDailyText produces a deterministic text prompt for the daily challenge based on today's date
func (m *AppModel) GenerateDailyText(lang Language) string {
	now := time.Now()
	// Create a date-based seed, e.g., 20260711
	dateSeed := int64(now.Year()*10000 + int(now.Month())*100 + now.Day())

	var pool []string
	if lang == LangPortuguese {
		pool = PortugueseWords
	} else {
		pool = EnglishWords
	}

	// Create a local PRNG with our date seed
	r := rand.New(rand.NewSource(dateSeed))

	count := 25
	words := make([]string, count)
	for i := 0; i < count; i++ {
		words[i] = pool[r.Intn(len(pool))]
	}

	return strings.Join(words, " ")
}

// CheckAndResetDailyStreak inspects historical entries to see if we should increment/keep the streak or if it has broken
func (m *AppModel) CheckAndResetDailyStreak() {
	if m.Config.LastDaily == "" {
		m.Config.DailyStreak = 0
		return
	}

	todayStr := time.Now().Format("2006-01-02")
	if m.Config.LastDaily == todayStr {
		// Streak is active and daily has already been completed today
		return
	}

	lastDailyTime, err := time.Parse("2006-01-02", m.Config.LastDaily)
	if err != nil {
		m.Config.DailyStreak = 0
		return
	}

	yesterdayStr := time.Now().AddDate(0, 0, -1).Format("2006-01-02")
	yesterdayTime, _ := time.Parse("2006-01-02", yesterdayStr)

	// If the last completion was before yesterday, the streak is broken
	if lastDailyTime.Before(yesterdayTime) {
		m.Config.DailyStreak = 0
	}
}

// CompleteDailyChallenge records the daily completion and increments the streak
func (m *AppModel) CompleteDailyChallenge() {
	todayStr := time.Now().Format("2006-01-02")

	// If already completed today, don't increment streak again
	if m.Config.LastDaily == todayStr {
		return
	}

	m.CheckAndResetDailyStreak()
	m.Config.DailyStreak++
	m.Config.LastDaily = todayStr
	m.SaveConfig()
}

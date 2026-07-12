package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// GetConfigPath locates and prepares the OS-appropriate config directory
func (m *AppModel) GetConfigPath() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	appDir := filepath.Join(configDir, "ugabuga")
	if err := os.MkdirAll(appDir, 0755); err != nil {
		return "", err
	}
	return filepath.Join(appDir, "history.json"), nil
}

// LoadConfig reads the configuration and history file
func (m *AppModel) LoadConfig() {
	// Set default configuration state
	m.Config = UserConfig{
		ThemeIndex:  0,
		History:     []HistoryEntry{},
		DailyStreak: 0,
		LastDaily:   "",
	}

	path, err := m.GetConfigPath()
	if err != nil {
		return
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return // File doesn't exist, we'll use defaults
	}

	var loaded UserConfig
	if err := json.Unmarshal(data, &loaded); err == nil {
		m.Config = loaded
		m.ThemeIndex = m.Config.ThemeIndex
		if m.ThemeIndex >= 0 && m.ThemeIndex < len(Themes) {
			m.Theme = Themes[m.ThemeIndex]
		}
	}
}

// SaveConfig writes the current state back to the configuration file
func (m *AppModel) SaveConfig() {
	path, err := m.GetConfigPath()
	if err != nil {
		return
	}

	m.Config.ThemeIndex = m.ThemeIndex
	data, err := json.MarshalIndent(m.Config, "", "  ")
	if err != nil {
		return
	}

	_ = os.WriteFile(path, data, 0644)
}

// SaveCurrentRunToHistory commits the finished typing test to local database
func (m *AppModel) SaveCurrentRunToHistory() {
	if m.Test.HistorySaved {
		return
	}

	wpm, rawWpm, acc := m.CalculateStats()
	elapsed := m.Test.EndTime.Sub(m.Test.StartTime).Seconds()

	entry := HistoryEntry{
		Date:      time.Now(),
		WPM:       wpm,
		RawWPM:    rawWpm,
		Accuracy:  acc,
		Duration:  elapsed,
		IsDaily:   m.Test.IsDaily,
		WordCount: len(strings.Split(m.Test.TargetText, " ")),
		Language:  m.Test.Language.String(),
	}

	m.Config.History = append(m.Config.History, entry)

	if m.Test.IsDaily {
		m.CompleteDailyChallenge()
	} else {
		m.SaveConfig()
	}

	m.Test.HistorySaved = true
}

// UpdateStats handles menu keyboard actions in the history page
func (m *AppModel) UpdateStats(msg tea.KeyMsg) (tea.Cmd, bool) {
	switch msg.Type {
	case tea.KeyEsc, tea.KeyLeft, tea.KeyCtrlH:
		m.State = ViewMenu
		return nil, true

	case tea.KeyRunes:
		switch string(msg.Runes) {
		case "c": // Clear history option
			m.Config.History = []HistoryEntry{}
			m.Config.DailyStreak = 0
			m.Config.LastDaily = ""
			m.SaveConfig()
			return nil, true
		}
	}
	return nil, true
}

// GenerateASCIIChart builds a beautiful custom unicode graph showing performance trends
func GenerateASCIIChart(data []float64, height int, lang Language) string {
	if len(data) == 0 {
		if lang == LangPortuguese {
			return "Sem tentativas registradas para exibir o grafico."
		}
		return "No attempts recorded to display the chart."
	}

	maxVal := 1.0
	for _, v := range data {
		if v > maxVal {
			maxVal = v
		}
	}

	var sb strings.Builder
	// Render chart row by row from top down
	for r := height - 1; r >= 0; r-- {
		valAtRow := maxVal * float64(r+1) / float64(height)
		sb.WriteString(fmt.Sprintf("%4.0f ┤", valAtRow)) 

		for _, v := range data {
			vFraction := (v / maxVal) * float64(height)
			if vFraction >= float64(r)+0.5 {
				sb.WriteString(" █ ") 
			} else if vFraction >= float64(r) {
				sb.WriteString(" ▄ ") 
			} else {
				sb.WriteString("   ")
			}
		}
		sb.WriteString("\n")
	}

	// Bottom axis line
	sb.WriteString("     └")
	for i := 0; i < len(data); i++ {
		sb.WriteString("───")
	}
	sb.WriteString("▶\n")

	// X-axis index labels
	sb.WriteString("       ")
	for i := 1; i <= len(data); i++ {
		sb.WriteString(fmt.Sprintf("%2d ", i))
	}

	return sb.String()
}

// RenderStatsView displays historical charts, personal records, and completion lists
func (m *AppModel) RenderStatsView() string {
	styles := m.Theme.GetStyles()

	var (
		headerLabel     string
		streakSuffix    string
		widgetTemplate  string
		graphTitleTpl   string
		tableTitle      string
		tableHeader     string
		emptyHistoryMsg string
		navHint         string
	)

	if m.SelectedLanguage == LangPortuguese {
		headerLabel = "ugabuga • ESTATÍSTICAS & HISTÓRICO"
		streakSuffix = " dias"
		widgetTemplate = "Melhor WPM: %s  |  Média WPM: %s  |  Média Prec: %s  |  Treinos: %s  |  Streak: %s"
		graphTitleTpl = "Gráfico de WPM (Últimos %d treinos)"
		tableTitle = "Últimas Tentativas"
		tableHeader = " #  DATA          IDIOMA       WPM     PREC     TEMPO"
		emptyHistoryMsg = "    Nenhum treino encontrado no histórico."
		navHint = "esc: voltar  •  c: limpar histórico"
	} else {
		headerLabel = "ugabuga • STATS & HISTORY"
		streakSuffix = " days"
		widgetTemplate = "Best WPM: %s  |  Avg WPM: %s  |  Avg Acc: %s  |  Tests: %s  |  Streak: %s"
		graphTitleTpl = "WPM Chart (Last %d tests)"
		tableTitle = "Last Attempts"
		tableHeader = " #  DATE          LANGUAGE     WPM     ACC      TIME"
		emptyHistoryMsg = "    No tests found in history."
		navHint = "esc: back  •  c: clear history"
	}

	headerText := styles.Header.Render(headerLabel)

	// 1. Calculate general stats
	totalRuns := len(m.Config.History)
	bestWpm := 0.0
	avgWpm := 0.0
	avgAcc := 0.0
	totalWpmSum := 0.0
	totalAccSum := 0.0

	for _, entry := range m.Config.History {
		if entry.WPM > bestWpm {
			bestWpm = entry.WPM
		}
		totalWpmSum += entry.WPM
		totalAccSum += entry.Accuracy
	}

	if totalRuns > 0 {
		avgWpm = totalWpmSum / float64(totalRuns)
		avgAcc = totalAccSum / float64(totalRuns)
	}

	// Draw stats widgets
	widgets := fmt.Sprintf(
		widgetTemplate,
		styles.StatsVal.Render(fmt.Sprintf("%.1f", bestWpm)),
		styles.StatsVal.Render(fmt.Sprintf("%.1f", avgWpm)),
		styles.StatsVal.Render(fmt.Sprintf("%.1f%%", avgAcc)),
		styles.StatsVal.Render(fmt.Sprintf("%d", totalRuns)),
		styles.StatsVal.Render(fmt.Sprintf("%d%s", m.Config.DailyStreak, streakSuffix)),
	)

	// 2. Generate graph for the last 15 runs
	graphRunsCount := 15
	if totalRuns < graphRunsCount {
		graphRunsCount = totalRuns
	}

	var graphData []float64
	startIndex := totalRuns - graphRunsCount
	for i := startIndex; i < totalRuns; i++ {
		graphData = append(graphData, m.Config.History[i].WPM)
	}

	graphTitle := styles.MenuTitle.Render(fmt.Sprintf(graphTitleTpl, graphRunsCount))
	graphASCII := styles.MenuItem.Render(GenerateASCIIChart(graphData, 6, m.SelectedLanguage))

	// 3. Last 5 runs details table
	tableTitleText := styles.MenuTitle.Render(tableTitle)
	var tableLines []string
	tableLines = append(tableLines, styles.StatsLabel.Render(tableHeader))

	listRunsCount := 5
	if totalRuns < listRunsCount {
		listRunsCount = totalRuns
	}

	for i := 0; i < listRunsCount; i++ {
		entryIdx := totalRuns - 1 - i
		entry := m.Config.History[entryIdx]

		dateStr := entry.Date.Format("02/01 15:04")
		lang := entry.Language
		if len(lang) > 10 {
			lang = lang[:10]
		}
		paddedLang := fmt.Sprintf("%-10s", lang)

		dailyTag := ""
		if entry.IsDaily {
			dailyTag = " [D]"
		}

		line := fmt.Sprintf(
			" %d  %s  %s  %s  %s  %s%s",
			i+1,
			dateStr,
			paddedLang,
			styles.StatsVal.Render(fmt.Sprintf("%5.1f", entry.WPM)),
			styles.StatsVal.Render(fmt.Sprintf("%5.1f%%", entry.Accuracy)),
			fmt.Sprintf("%5.1fs", entry.Duration),
			styles.Header.Render(dailyTag),
		)
		tableLines = append(tableLines, line)
	}

	if listRunsCount == 0 {
		tableLines = append(tableLines, emptyHistoryMsg)
	}

	tableBlock := lipgloss.JoinVertical(lipgloss.Left, tableLines...)

	navigationHint := styles.Footer.Render(navHint)

	return lipgloss.JoinVertical(
		lipgloss.Center,
		headerText,
		"",
		widgets,
		"",
		graphTitle,
		graphASCII,
		"",
		tableTitleText,
		tableBlock,
		"",
		navigationHint,
	)
}

package app

import (
	"fmt"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const MenuItemsCount = 10

// UpdateMenu handles keyboard inputs in the Main Menu
func (m *AppModel) UpdateMenu(msg tea.KeyMsg) (tea.Cmd, bool) {
	switch msg.Type {
	case tea.KeyUp, tea.KeyCtrlK:
		m.MenuCursor--
		if m.MenuCursor < 0 {
			m.MenuCursor = MenuItemsCount - 1
		}
		// Skip duration if in words mode, skip words if in duration mode
		if m.MenuCursor == 3 && m.SelectedMode == ModeWords {
			m.MenuCursor = 2 // Skip duration upwards
		} else if m.MenuCursor == 4 && m.SelectedMode == ModeTime {
			m.MenuCursor = 3 // Skip words upwards
		}

	case tea.KeyDown, tea.KeyCtrlJ:
		m.MenuCursor++
		if m.MenuCursor >= MenuItemsCount {
			m.MenuCursor = 0
		}
		// Skip duration if in words mode, skip words if in duration mode
		if m.MenuCursor == 3 && m.SelectedMode == ModeWords {
			m.MenuCursor = 4 // Skip duration downwards
		} else if m.MenuCursor == 4 && m.SelectedMode == ModeTime {
			m.MenuCursor = 5 // Skip words downwards
		}

	case tea.KeyLeft, tea.KeyCtrlH:
		m.handleMenuLeftRight(-1)

	case tea.KeyRight, tea.KeyCtrlL:
		m.handleMenuLeftRight(1)

	case tea.KeyEnter:
		return m.handleMenuSelect()
	}

	return nil, true
}

func (m *AppModel) handleMenuLeftRight(dir int) {
	switch m.MenuCursor {
	case 1: // Idioma (Language)
		if m.SelectedLanguage == LangPortuguese {
			m.SelectedLanguage = LangEnglish
		} else {
			m.SelectedLanguage = LangPortuguese
		}
	case 2: // Modo (Mode)
		if m.SelectedMode == ModeTime {
			m.SelectedMode = ModeWords
		} else {
			m.SelectedMode = ModeTime
		}
	case 3: // Duração (Duration)
		durations := []time.Duration{15 * time.Second, 30 * time.Second, 60 * time.Second, 120 * time.Second}
		currIdx := 1 // default 30s
		for i, d := range durations {
			if d == m.SelectedDuration {
				currIdx = i
				break
			}
		}
		currIdx = (currIdx + dir + len(durations)) % len(durations)
		m.SelectedDuration = durations[currIdx]
	case 4: // Palavras (Words)
		wordCounts := []int{10, 25, 50, 100}
		currIdx := 1 // default 25
		for i, c := range wordCounts {
			if c == m.SelectedWordCount {
				currIdx = i
				break
			}
		}
		currIdx = (currIdx + dir + len(wordCounts)) % len(wordCounts)
		m.SelectedWordCount = wordCounts[currIdx]
	case 8: // Tema (Theme)
		m.ThemeIndex = (m.ThemeIndex + dir + len(Themes)) % len(Themes)
		m.Theme = Themes[m.ThemeIndex]
		m.Config.ThemeIndex = m.ThemeIndex
		m.SaveConfig()
	}
}

func (m *AppModel) handleMenuSelect() (tea.Cmd, bool) {
	switch m.MenuCursor {
	case 0: // INICIAR PRATICA
		m.StartNewTest(m.SelectedMode, m.SelectedLanguage, false)
		return nil, true
	case 5: // EXERCICIO DIARIO
		m.StartNewTest(ModeWords, m.SelectedLanguage, true)
		return nil, true
	case 6: // DICAS DE DIGITACAO
		m.State = ViewTips
		m.TipsIndex = 0
		return nil, true
	case 7: // ESTATISTICAS & HISTORICO
		m.State = ViewStats
		m.StatsCursor = 0
		return nil, true
	case 9: // SAIR
		return tea.Quit, true
	}
	return nil, true
}

// RenderMenuView outputs the visual Main Menu view
func (m *AppModel) RenderMenuView() string {
	styles := m.Theme.GetStyles()

	banner := `
 __   __  _______  _______  _______  __   __  _______  _______ 
|  | |  ||       ||   _   ||  _    ||  | |  ||       ||   _   |
|  | |  ||    ___||  |_|  || |_|   ||  | |  ||    ___||  |_|  |
|  |_|  ||   | __ |       ||       ||  |_|  ||   | __ |       |
|       ||   ||  ||       ||  _    ||       ||   ||  ||       |
|       ||   |_| ||   _   || |_|   ||       ||   |_| ||   _   |
|_______||_______||__| |__||_______||_______||_______||__| |__|
                        [ give me a banana ]
`
	renderedBanner := styles.Header.Render(banner)

	// Create styled rows
	var rows []string

	renderItem := func(rowIdx int, label string, content string) string {
		isSelected := rowIdx == m.MenuCursor
		var prefix string
		if isSelected {
			prefix = " > "
		} else {
			prefix = "   "
		}

		var rowStr string
		if isSelected {
			rowStr = styles.MenuItemSelected.Render(prefix + label + content)
		} else {
			rowStr = styles.MenuItem.Render(prefix + label + content)
		}

		return rowStr
	}

	var (
		labelStart     string
		labelLanguage  string
		labelMode      string
		labelDuration  string
		labelWords     string
		labelDaily     string
		labelTips      string
		labelStats     string
		labelTheme     string
		labelExit      string
		labelHelp      string
		labelPt        string
		labelEn        string
		descDurDisable string
		descWrdDisable string
		streakSuffix   string
	)

	if m.SelectedLanguage == LangPortuguese {
		labelStart = "INICIAR PRÁTICA"
		labelLanguage = "Idioma:          "
		labelMode = "Modo:            "
		labelDuration = "Duração:         "
		labelWords = "Palavras:        "
		labelDaily = "Exercício Diário "
		labelTips = "Dicas de Digitação"
		labelStats = "Estatísticas & Histórico"
		labelTheme = "Tema:            "
		labelExit = "Sair"
		labelHelp = "setas: navegar  •  enter: selecionar / iniciar"
		labelPt = "[ português ]"
		labelEn = "english"
		descDurDisable = "   Duração:         15s  30s  60s  120s (desabilitado em modo palavras)"
		descWrdDisable = "   Palavras:        10  25  50  100 (desabilitado em modo tempo)"
		streakSuffix = " dias"
	} else {
		labelStart = "START PRACTICE"
		labelLanguage = "Language:        "
		labelMode = "Mode:            "
		labelDuration = "Duration:        "
		labelWords = "Words:           "
		labelDaily = "Daily Challenge  "
		labelTips = "Typing Tips"
		labelStats = "Stats & History"
		labelTheme = "Theme:           "
		labelExit = "Exit"
		labelHelp = "arrows: navigate  •  enter: select / start"
		labelPt = "portugues"
		labelEn = "[ english ]"
		descDurDisable = "   Duration:        15s  30s  60s  120s (disabled in words mode)"
		descWrdDisable = "   Words:           10  25  50  100 (disabled in time mode)"
		streakSuffix = " days"
	}

	// Row 0: START/INICIAR PRACTICE
	rows = append(rows, renderItem(0, labelStart, ""))

	// Row 1: Language
	var langPt, langEn string
	if m.SelectedLanguage == LangPortuguese {
		langPt = styles.StatsVal.Render(labelPt)
		langEn = labelEn
	} else {
		langPt = labelPt
		langEn = styles.StatsVal.Render(labelEn)
	}
	rows = append(rows, renderItem(1, labelLanguage, fmt.Sprintf("%s  %s", langPt, langEn)))

	// Row 2: Mode
	var modeTime, modeWords string
	if m.SelectedMode == ModeTime {
		if m.SelectedLanguage == LangPortuguese {
			modeTime = styles.StatsVal.Render("[ tempo ]")
			modeWords = "palavras"
		} else {
			modeTime = styles.StatsVal.Render("[ time ]")
			modeWords = "words"
		}
	} else {
		if m.SelectedLanguage == LangPortuguese {
			modeTime = "tempo"
			modeWords = styles.StatsVal.Render("[ palavras ]")
		} else {
			modeTime = "time"
			modeWords = styles.StatsVal.Render("[ words ]")
		}
	}
	rows = append(rows, renderItem(2, labelMode, fmt.Sprintf("%s  %s", modeTime, modeWords)))

	// Row 3: Duration
	if m.SelectedMode == ModeWords {
		rows = append(rows, styles.UnreachedChar.Render(descDurDisable))
	} else {
		durs := []int{15, 30, 60, 120}
		durStrs := make([]string, len(durs))
		for i, d := range durs {
			dStr := fmt.Sprintf("%ds", d)
			if m.SelectedDuration == time.Duration(d)*time.Second {
				durStrs[i] = styles.StatsVal.Render(fmt.Sprintf("[ %s ]", dStr))
			} else {
				durStrs[i] = dStr
			}
		}
		rows = append(rows, renderItem(3, labelDuration, fmt.Sprintf("%s  %s  %s  %s", durStrs[0], durStrs[1], durStrs[2], durStrs[3])))
	}

	// Row 4: Words
	if m.SelectedMode == ModeTime {
		rows = append(rows, styles.UnreachedChar.Render(descWrdDisable))
	} else {
		counts := []int{10, 25, 50, 100}
		countStrs := make([]string, len(counts))
		for i, c := range counts {
			cStr := fmt.Sprintf("%d", c)
			if m.SelectedWordCount == c {
				countStrs[i] = styles.StatsVal.Render(fmt.Sprintf("[ %s ]", cStr))
			} else {
				countStrs[i] = cStr
			}
		}
		rows = append(rows, renderItem(4, labelWords, fmt.Sprintf("%s  %s  %s  %s", countStrs[0], countStrs[1], countStrs[2], countStrs[3])))
	}

	// Spacer
	rows = append(rows, "")

	// Row 5: Daily Challenge
	streakStr := ""
	if m.Config.DailyStreak > 0 {
		streakStr = fmt.Sprintf(" %d%s", m.Config.DailyStreak, streakSuffix)
	}
	rows = append(rows, renderItem(5, labelDaily, streakStr))

	// Row 6: Typing Tips
	rows = append(rows, renderItem(6, labelTips, ""))

	// Row 7: Stats & History
	rows = append(rows, renderItem(7, labelStats, ""))

	// Row 8: Theme
	rows = append(rows, renderItem(8, labelTheme, fmt.Sprintf("< %s >", m.Theme.Name)))

	// Row 9: Exit
	rows = append(rows, renderItem(9, labelExit, ""))

	menuBlock := lipgloss.JoinVertical(lipgloss.Left, rows...)

	helpFooter := styles.Footer.Render(labelHelp)

	return lipgloss.JoinVertical(
		lipgloss.Center,
		renderedBanner,
		"",
		menuBlock,
		"",
		helpFooter,
	)
}

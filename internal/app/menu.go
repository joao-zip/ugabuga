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
  _  _  ___   _   ___  _  _  ___   _  
 | | | | __  /_\ | _ )| | | | __  /_\ 
 | |_| | (_|/ _ \| _ \| |_| | (_|/ _ \
  \___/ \___/_/ \_\___/\___/ \___/_/ \_\
             [ monkey mode ]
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

	// Row 0: INICIAR PRATICA
	rows = append(rows, renderItem(0, "INICIAR PRATICA", ""))

	// Row 1: Idioma
	var langPt, langEn string
	if m.SelectedLanguage == LangPortuguese {
		langPt = styles.StatsVal.Render("[ portugues ]")
		langEn = "english"
	} else {
		langPt = "portugues"
		langEn = styles.StatsVal.Render("[ english ]")
	}
	rows = append(rows, renderItem(1, "Idioma:          ", fmt.Sprintf("%s  %s", langPt, langEn)))

	// Row 2: Modo
	var modeTime, modeWords string
	if m.SelectedMode == ModeTime {
		modeTime = styles.StatsVal.Render("[ tempo ]")
		modeWords = "palavras"
	} else {
		modeTime = "tempo"
		modeWords = styles.StatsVal.Render("[ palavras ]")
	}
	rows = append(rows, renderItem(2, "Modo:            ", fmt.Sprintf("%s  %s", modeTime, modeWords)))

	// Row 3: Duração
	var dur15, dur30, dur60, dur120 string
	durLabel := "Duracao:         "
	if m.SelectedMode == ModeWords {
		dur15, dur30, dur60, dur120 = "15s", "30s", "60s", "120s"
		rows = append(rows, styles.UnreachedChar.Render("   Duracao:         15s  30s  60s  120s (desabilitado em modo palavras)"))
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
		dur15, dur30, dur60, dur120 = durStrs[0], durStrs[1], durStrs[2], durStrs[3]
		rows = append(rows, renderItem(3, durLabel, fmt.Sprintf("%s  %s  %s  %s", dur15, dur30, dur60, dur120)))
	}

	// Row 4: Palavras
	wordLabel := "Palavras:        "
	if m.SelectedMode == ModeTime {
		rows = append(rows, styles.UnreachedChar.Render("   Palavras:        10  25  50  100 (desabilitado em modo tempo)"))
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
		rows = append(rows, renderItem(4, wordLabel, fmt.Sprintf("%s  %s  %s  %s", countStrs[0], countStrs[1], countStrs[2], countStrs[3])))
	}

	// Spacer
	rows = append(rows, "")

	// Row 5: Exercício Diário
	streakStr := ""
	if m.Config.DailyStreak > 0 {
		streakStr = fmt.Sprintf(" %d dias", m.Config.DailyStreak)
	}
	rows = append(rows, renderItem(5, "Exercicio Diario ", streakStr))

	// Row 6: Dicas de Digitação
	rows = append(rows, renderItem(6, "Dicas de Digitacao", ""))

	// Row 7: Histórico & Estatísticas
	rows = append(rows, renderItem(7, "Estatisticas & Historico", ""))

	// Row 8: Tema
	rows = append(rows, renderItem(8, "Tema:            ", fmt.Sprintf("< %s >", m.Theme.Name)))

	// Row 9: Sair
	rows = append(rows, renderItem(9, "Sair", ""))

	menuBlock := lipgloss.JoinVertical(lipgloss.Left, rows...)

	helpFooter := styles.Footer.Render(
		"setas: navegar  •  enter: selecionar / iniciar",
	)

	return lipgloss.JoinVertical(
		lipgloss.Center,
		renderedBanner,
		"",
		menuBlock,
		"",
		helpFooter,
	)
}

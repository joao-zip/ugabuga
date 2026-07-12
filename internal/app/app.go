package app

import (
	"fmt"
	"os"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type AppModel struct {
	State      ViewState
	Theme      Theme
	ThemeIndex int
	Config     UserConfig

	// Menu state
	MenuCursor int

	// Selections for custom test
	SelectedLanguage  Language
	SelectedMode      PracticeMode
	SelectedDuration  time.Duration
	SelectedWordCount int

	// Typing test state
	TestActive   bool
	TestFinished bool
	Test         TypingTest
	Lines        []Line
	CurrentLine  int
	Skipped      map[int]bool

	// Sub-view models/states
	TipsIndex   int
	StatsCursor int

	// Terminal size
	Width  int
	Height int
}

type TickMsg struct{}

func tickCmd() tea.Cmd {
	return tea.Tick(100*time.Millisecond, func(t time.Time) tea.Msg {
		return TickMsg{}
	})
}

func (m AppModel) Init() tea.Cmd {
	return nil
}

func (m AppModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		return m, nil

	case TickMsg:
		if m.Test.Active {
			if m.Test.Mode == ModeTime {
				timeLeft := m.Test.Duration - time.Since(m.Test.StartTime)
				if timeLeft <= 0 {
					m.FinishTest()
					return m, nil
				}
			}
			return m, tickCmd()
		}
		return m, nil

	case tea.KeyMsg:
		// Global exit shortcut
		if msg.Type == tea.KeyCtrlC {
			return m, tea.Quit
		}

		// Delegate update based on view state
		var cmd tea.Cmd
		var handled bool

		switch m.State {
		case ViewMenu:
			cmd, handled = m.UpdateMenu(msg)
		case ViewTyping:
			wasActive := m.Test.Active
			cmd, handled = m.UpdateTyping(msg)
			// If test just became active on first keystroke, kick off the tick timer
			if !wasActive && m.Test.Active {
				return m, tea.Batch(cmd, tickCmd())
			}
		case ViewTips:
			cmd, handled = m.UpdateTips(msg)
		case ViewStats:
			cmd, handled = m.UpdateStats(msg)
		}

		if handled {
			return m, cmd
		}
	}

	return m, nil
}

func (m AppModel) View() string {
	var content string

	switch m.State {
	case ViewMenu:
		content = m.RenderMenuView()
	case ViewTyping:
		content = m.RenderTypingView()
	case ViewTips:
		content = m.RenderTipsView()
	case ViewStats:
		content = m.RenderStatsView()
	default:
		content = "ugabuga"
	}

	styles := m.Theme.GetStyles()

	// Handle centering and full-screen color fill
	centeredContent := styles.Main.
		Width(m.Width).
		Height(m.Height).
		Align(lipgloss.Center, lipgloss.Center).
		Render(content)

	return centeredContent
}

// Run starts the Bubble Tea TUI program
func Run() {
	// 1. Instanciate initial model state with defaults
	model := AppModel{
		State:             ViewMenu,
		Theme:             Themes[0], // Carbon classic default
		ThemeIndex:        0,
		SelectedLanguage:  LangPortuguese,
		SelectedMode:      ModeTime,
		SelectedDuration:  30 * time.Second,
		SelectedWordCount: 25,
	}

	// 2. Load and verify user configuration
	model.LoadConfig()
	model.CheckAndResetDailyStreak()

	// 3. Launch TUI using the AltScreen buffer
	p := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Ocorreu um erro crítico no TUI: %v\n", err)
		os.Exit(1)
	}
}

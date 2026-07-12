package app

import "github.com/charmbracelet/lipgloss"

type Theme struct {
	Name      string
	Bg        string
	Unreached string
	Correct   string
	Incorrect string
	Accent    string
}

var Themes = []Theme{
	{
		Name:      "Carbon (Classic)",
		Bg:        "#161616",
		Unreached: "#525252",
		Correct:   "#f2f2f2",
		Incorrect: "#ca4754",
		Accent:    "#e2b714",
	},
	{
		Name:      "Dracula",
		Bg:        "#282a36",
		Unreached: "#6272a4",
		Correct:   "#f8f8f2",
		Incorrect: "#ff5555",
		Accent:    "#8be9fd",
	},
	{
		Name:      "Nord",
		Bg:        "#2e3440",
		Unreached: "#4c566a",
		Correct:   "#d8dee9",
		Incorrect: "#bf616a",
		Accent:    "#88c0d0",
	},
	{
		Name:      "Sakura",
		Bg:        "#1f1619",
		Unreached: "#5e4a50",
		Correct:   "#f5b0bd",
		Incorrect: "#df5b5b",
		Accent:    "#d16b80",
	},
}

// GetStyles returns lipgloss styles initialized with the current theme colors
func (t Theme) GetStyles() Styles {
	bgCol := lipgloss.Color(t.Bg)
	unreachedCol := lipgloss.Color(t.Unreached)
	correctCol := lipgloss.Color(t.Correct)
	incorrectCol := lipgloss.Color(t.Incorrect)
	accentCol := lipgloss.Color(t.Accent)

	return Styles{
		Main: lipgloss.NewStyle().
			Foreground(unreachedCol),

		Header: lipgloss.NewStyle().
			Foreground(accentCol).
			Bold(true),

		MenuTitle: lipgloss.NewStyle().
			Foreground(accentCol).
			Bold(true).
			MarginBottom(1),

		MenuItem: lipgloss.NewStyle().
			Foreground(unreachedCol),

		MenuItemSelected: lipgloss.NewStyle().
			Foreground(accentCol).
			Bold(true),

		UnreachedChar: lipgloss.NewStyle().
			Foreground(unreachedCol),

		CorrectChar: lipgloss.NewStyle().
			Foreground(correctCol),

		IncorrectChar: lipgloss.NewStyle().
			Foreground(incorrectCol),

		ExtraChar: lipgloss.NewStyle().
			Foreground(incorrectCol).
			Underline(true),

		CursorChar: lipgloss.NewStyle().
			Foreground(bgCol).
			Background(accentCol),

		StatsLabel: lipgloss.NewStyle().
			Foreground(unreachedCol),

		StatsVal: lipgloss.NewStyle().
			Foreground(accentCol).
			Bold(true),

		Border: lipgloss.NewStyle().
			BorderForeground(accentCol).
			Border(lipgloss.RoundedBorder()),

		Footer: lipgloss.NewStyle().
			Foreground(unreachedCol).
			Italic(true),
	}
}

type Styles struct {
	Main             lipgloss.Style
	Header           lipgloss.Style
	MenuTitle        lipgloss.Style
	MenuItem         lipgloss.Style
	MenuItemSelected lipgloss.Style
	UnreachedChar    lipgloss.Style
	CorrectChar      lipgloss.Style
	IncorrectChar    lipgloss.Style
	ExtraChar        lipgloss.Style
	CursorChar       lipgloss.Style
	StatsLabel       lipgloss.Style
	StatsVal         lipgloss.Style
	Border           lipgloss.Style
	Footer           lipgloss.Style
}

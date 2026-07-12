package app

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type Word struct {
	Text     string
	StartIdx int // Global start index in TargetText
}

type Line struct {
	Words []Word
}

// PrepareLines splits the target text into words and organizes them into lines of maxLen characters
func PrepareLines(targetText string, maxLen int) []Line {
	words := strings.Split(targetText, " ")
	var lines []Line
	var currentLine Line
	currentLen := 0
	globalIdx := 0

	for _, wStr := range words {
		// Calculate if we need to wrap
		// currentLen + len(wStr) + 1 (for space)
		spacePadding := 0
		if len(currentLine.Words) > 0 {
			spacePadding = 1
		}

		if currentLen+len(wStr)+spacePadding > maxLen && len(currentLine.Words) > 0 {
			lines = append(lines, currentLine)
			currentLine = Line{}
			currentLen = 0
		}

		currentLine.Words = append(currentLine.Words, Word{
			Text:     wStr,
			StartIdx: globalIdx,
		})

		wordLen := len(wStr)
		currentLen += wordLen + spacePadding
		globalIdx += wordLen + 1 // +1 accounts for the space after this word
	}

	if len(currentLine.Words) > 0 {
		lines = append(lines, currentLine)
	}

	return lines
}

// GetCurrentLineIndex returns which line contains the cursor position
func GetCurrentLineIndex(lines []Line, cursor int) int {
	for idx, line := range lines {
		if len(line.Words) == 0 {
			continue
		}
		firstWord := line.Words[0]
		lastWord := line.Words[len(line.Words)-1]
		startOfLine := firstWord.StartIdx
		endOfLine := lastWord.StartIdx + len(lastWord.Text) + 1

		if cursor >= startOfLine && cursor < endOfLine {
			return idx
		}
	}
	if len(lines) > 0 {
		return len(lines) - 1
	}
	return 0
}

// StartNewTest initializes a new typing test session
func (m *AppModel) StartNewTest(mode PracticeMode, lang Language, isDaily bool) {
	var text string
	var duration time.Duration
	var wordCount int

	if isDaily {
		text = m.GenerateDailyText(lang)
		mode = ModeWords
		wordCount = len(strings.Split(text, " "))
	} else {
		if mode == ModeTime {
			duration = m.SelectedDuration
			// Generate plenty of words so they don't run out of text during the timed test
			text = GenerateText(lang, 150)
		} else {
			wordCount = m.SelectedWordCount
			text = GenerateText(lang, wordCount)
		}
	}

	m.Test = TypingTest{
		Mode:         mode,
		Language:     lang,
		Duration:     duration,
		WordCount:    wordCount,
		IsDaily:      isDaily,
		TargetText:   text,
		InputBuffer:  []rune{},
		RawKeyPress:  0,
		CorrectPress: 0,
		Active:       false,
		Finished:     false,
		HistorySaved: false,
	}

	m.Lines = PrepareLines(text, 65)
	m.CurrentLine = 0
	m.Skipped = make(map[int]bool)
	m.TestActive = true
	m.TestFinished = false
	m.State = ViewTyping
}

// CalculateStats returns (WPM, RawWPM, Accuracy)
func (m *AppModel) CalculateStats() (float64, float64, float64) {
	if m.Test.RawKeyPress == 0 {
		return 0, 0, 0
	}

	var elapsed time.Duration
	if m.Test.Active {
		elapsed = time.Since(m.Test.StartTime)
	} else if m.Test.Finished {
		elapsed = m.Test.EndTime.Sub(m.Test.StartTime)
	} else {
		return 0, 0, 0
	}

	if elapsed <= 0 {
		elapsed = time.Millisecond // avoid division by zero
	}

	minutes := elapsed.Minutes()

	// Calculate correct characters in final input
	correctCount := 0
	for i := 0; i < len(m.Test.InputBuffer) && i < len(m.Test.TargetText); i++ {
		if !m.Skipped[i] && m.Test.InputBuffer[i] == rune(m.Test.TargetText[i]) {
			correctCount++
		}
	}

	// WPM = (correct chars / 5) / elapsed minutes
	wpm := (float64(correctCount) / 5.0) / minutes

	// Raw WPM = (raw key presses / 5) / elapsed minutes
	rawWpm := (float64(m.Test.RawKeyPress) / 5.0) / minutes

	// Accuracy = (correct keys / raw key presses) * 100
	accuracy := (float64(m.Test.CorrectPress) / float64(m.Test.RawKeyPress)) * 100

	// Bounds checking
	if wpm < 0 {
		wpm = 0
	}
	if rawWpm < 0 {
		rawWpm = 0
	}
	if accuracy < 0 {
		accuracy = 0
	} else if accuracy > 100 {
		accuracy = 100
	}

	return wpm, rawWpm, accuracy
}

// UpdateTyping handles user keystrokes in typing test mode
func (m *AppModel) UpdateTyping(msg tea.Msg) (tea.Cmd, bool) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		// Exit or reset keys
		if msg.Type == tea.KeyEsc {
			m.TestActive = false
			m.TestFinished = false
			m.State = ViewMenu
			return nil, true
		}

		if msg.Type == tea.KeyTab || (msg.Type == tea.KeyRunes && string(msg.Runes) == "r" && msg.Alt) {
			// Restart test with a new seed/text
			m.StartNewTest(m.Test.Mode, m.Test.Language, m.Test.IsDaily)
			return nil, true
		}

		if m.Test.Finished {
			// If finished, any other key does nothing, wait for Esc or Tab
			return nil, true
		}

		// Handle typing input
		switch msg.Type {
		case tea.KeyBackspace:
			if len(m.Test.InputBuffer) > 0 {
				idx := len(m.Test.InputBuffer) - 1
				m.Test.InputBuffer = m.Test.InputBuffer[:idx]
				delete(m.Skipped, idx)

				// Increment raw typing activity
				m.Test.RawKeyPress++

				// Recalculate line index dynamically
				m.CurrentLine = GetCurrentLineIndex(m.Lines, len(m.Test.InputBuffer))
			}

		case tea.KeySpace:
			if len(m.Test.InputBuffer) >= len(m.Test.TargetText) {
				break
			}

			// If first keypress, start the test timer
			if !m.Test.Active {
				m.Test.Active = true
				m.Test.StartTime = time.Now()
			}

			m.Test.RawKeyPress++
			currIdx := len(m.Test.InputBuffer)

			// If expected character is a space, type it correctly
			if m.Test.TargetText[currIdx] == ' ' {
				m.Test.InputBuffer = append(m.Test.InputBuffer, ' ')
				m.Test.CorrectPress++
			} else {
				// Space-skipping: Jump to the start of the next word!
				nextSpace := strings.Index(m.Test.TargetText[currIdx:], " ")
				if nextSpace != -1 {
					spaceIdx := currIdx + nextSpace
					// Fill buffer up to and including the space
					for i := currIdx; i < spaceIdx; i++ {
						m.Test.InputBuffer = append(m.Test.InputBuffer, rune(m.Test.TargetText[i]))
						m.Skipped[i] = true
					}
					m.Test.InputBuffer = append(m.Test.InputBuffer, ' ')
					m.Skipped[spaceIdx] = true // count the space as skipped too
				} else {
					// No more spaces, skip to the end of the text
					for i := currIdx; i < len(m.Test.TargetText); i++ {
						m.Test.InputBuffer = append(m.Test.InputBuffer, rune(m.Test.TargetText[i]))
						m.Skipped[i] = true
					}
				}
			}

			m.CurrentLine = GetCurrentLineIndex(m.Lines, len(m.Test.InputBuffer))

		case tea.KeyRunes:
			if len(m.Test.InputBuffer) >= len(m.Test.TargetText) {
				break
			}

			// Start timer on first char
			if !m.Test.Active {
				m.Test.Active = true
				m.Test.StartTime = time.Now()
			}

			m.Test.RawKeyPress++
			charTyped := msg.Runes[0]
			expectedChar := rune(m.Test.TargetText[len(m.Test.InputBuffer)])

			m.Test.InputBuffer = append(m.Test.InputBuffer, charTyped)

			if charTyped == expectedChar {
				m.Test.CorrectPress++
			}

			m.CurrentLine = GetCurrentLineIndex(m.Lines, len(m.Test.InputBuffer))
		}

		// Check if we finished the test by typing all characters
		if len(m.Test.InputBuffer) >= len(m.Test.TargetText) {
			m.FinishTest()
		}

		return nil, true
	}
	return nil, false
}

// FinishTest completes the current typing session
func (m *AppModel) FinishTest() {
	m.Test.Active = false
	m.Test.Finished = true
	m.Test.EndTime = time.Now()
	m.TestFinished = true

	// Save results to history
	m.SaveCurrentRunToHistory()
}

// RenderTypingView outputs the visual typing container
func (m *AppModel) RenderTypingView() string {
	styles := m.Theme.GetStyles()

	// 1. Header with mode info
	var modeDesc string
	if m.Test.IsDaily {
		modeDesc = "DAILY CHALLENGE"
	} else if m.Test.Mode == ModeTime {
		modeDesc = "TIME PRACTICE (" + m.Test.Duration.String() + ")"
	} else {
		modeDesc = "WORD PRACTICE (" + strings.Split(m.Test.TargetText, " ")[0] + "... " + string(rune('0'+len(strings.Split(m.Test.TargetText, " ")))) + " words)"
		modeDesc = "WORD PRACTICE (" + m.Test.Language.String() + " • " + string(rune('0'+m.Test.WordCount/10)) + string(rune('0'+m.Test.WordCount%10)) + " words)"
	}

	headerText := styles.Header.Render("ugabuga • " + modeDesc)

	// 2. Live Stats Bar
	var statsBar string
	wpm, _, acc := m.CalculateStats()

	var timerStr string
	if m.Test.Finished {
		timerStr = "0.0s"
	} else if m.Test.Active {
		if m.Test.Mode == ModeTime {
			timeLeft := m.Test.Duration - time.Since(m.Test.StartTime)
			if timeLeft < 0 {
				timeLeft = 0
			}
			timerStr = fmt.Sprintf("%.1fs", timeLeft.Seconds())
		} else {
			elapsed := time.Since(m.Test.StartTime)
			timerStr = fmt.Sprintf("%.1fs", elapsed.Seconds())
		}
	} else {
		if m.Test.Mode == ModeTime {
			timerStr = fmt.Sprintf("%.1fs", m.Test.Duration.Seconds())
		} else {
			timerStr = "0.0s"
		}
	}

	wpmVal := styles.StatsVal.Render(fmt.Sprintf("%.0f", wpm))
	accVal := styles.StatsVal.Render(fmt.Sprintf("%.0f%%", acc))
	timeVal := styles.StatsVal.Render(timerStr)

	statsBar = styles.StatsLabel.Render("wpm: ") + wpmVal + "  " +
		styles.StatsLabel.Render("acc: ") + accVal + "  " +
		styles.StatsLabel.Render("time: ") + timeVal

	// 3. Render 3 lines of typing text (previous, current, next)
	var textBlockLines []string
	startLine := m.CurrentLine - 1
	if startLine < 0 {
		startLine = 0
	}
	endLine := startLine + 2
	if endLine >= len(m.Lines) {
		endLine = len(m.Lines) - 1
		startLine = endLine - 2
		if startLine < 0 {
			startLine = 0
		}
	}

	for lIdx := startLine; lIdx <= endLine; lIdx++ {
		line := m.Lines[lIdx]
		var wordStrings []string

		for wIdx, word := range line.Words {
			var charStrings []string

			// Style individual characters of the word
			for cIdx, char := range word.Text {
				globalCharIdx := word.StartIdx + cIdx
				charStr := string(char)

				if globalCharIdx < len(m.Test.InputBuffer) {
					// Already typed
					if m.Skipped[globalCharIdx] {
						charStrings = append(charStrings, styles.IncorrectChar.Render(charStr))
					} else if m.Test.InputBuffer[globalCharIdx] == char {
						charStrings = append(charStrings, styles.CorrectChar.Render(charStr))
					} else {
						charStrings = append(charStrings, styles.IncorrectChar.Render(charStr))
					}
				} else if globalCharIdx == len(m.Test.InputBuffer) {
					// Under caret cursor
					charStrings = append(charStrings, styles.CursorChar.Render(charStr))
				} else {
					// Unreached
					charStrings = append(charStrings, styles.UnreachedChar.Render(charStr))
				}
			}

			styledWord := strings.Join(charStrings, "")

			// Render space after word (unless it's the absolute end of TargetText)
			spaceGlobalIdx := word.StartIdx + len(word.Text)
			if spaceGlobalIdx < len(m.Test.TargetText) {
				spaceStr := " "
				if spaceGlobalIdx < len(m.Test.InputBuffer) {
					if m.Skipped[spaceGlobalIdx] {
						// Render skipped space with a red underline symbol
						spaceStr = styles.IncorrectChar.Render("•")
					} else {
						spaceStr = " "
					}
				} else if spaceGlobalIdx == len(m.Test.InputBuffer) {
					spaceStr = styles.CursorChar.Render(" ")
				} else {
					spaceStr = " "
				}

				// If it's the last word of the line, don't append space on visual lines
				// unless we want it to be visual. In Monkeytype, words are just spaced.
				if wIdx < len(line.Words)-1 {
					styledWord += spaceStr
				} else {
					// It's the last word of this line. We still want to handle the space if the cursor is on it!
					if spaceGlobalIdx == len(m.Test.InputBuffer) {
						styledWord += spaceStr
					}
				}
			}

			wordStrings = append(wordStrings, styledWord)
		}

		renderedLine := strings.Join(wordStrings, "")
		if lIdx == m.CurrentLine {
			// Highlight the current line slightly or keep it standard
			textBlockLines = append(textBlockLines, "  "+renderedLine)
		} else {
			// Dim other lines
			textBlockLines = append(textBlockLines, "  "+renderedLine)
		}
	}

	// Pad lines to 3 if we have fewer
	for len(textBlockLines) < 3 {
		textBlockLines = append(textBlockLines, "")
	}

	textDisplay := strings.Join(textBlockLines, "\n\n")

	// 4. Instructions
	var footerLabel string
	var summaryFooterLabel string
	if m.Test.Language == LangPortuguese {
		footerLabel = "esc: menu  •  tab: reiniciar  •  digite qualquer tecla para começar"
		summaryFooterLabel = "Pressione esc para sair ou tab para reiniciar"
	} else {
		footerLabel = "esc: menu  •  tab: restart  •  type any key to start"
		summaryFooterLabel = "Press esc to exit or tab to restart"
	}
	footerText := styles.Footer.Render(footerLabel)

	// 5. Post-run Summary Modal
	if m.Test.Finished {
		wpm, raw, acc := m.CalculateStats()

		summaryBox := styles.Border.Width(50).Align(lipgloss.Center).Render(
			styles.Header.Render("TEST COMPLETED") + "\n\n" +
				styles.StatsLabel.Render("WPM      : ") + styles.StatsVal.Render(fmt.Sprintf("%.1f", wpm)) + "\n" +
				styles.StatsLabel.Render("Raw WPM  : ") + styles.StatsVal.Render(fmt.Sprintf("%.1f", raw)) + "\n" +
				styles.StatsLabel.Render("Accuracy : ") + styles.StatsVal.Render(fmt.Sprintf("%.1f%%", acc)) + "\n" +
				styles.StatsLabel.Render("Time     : ") + styles.StatsVal.Render(fmt.Sprintf("%.1fs", m.Test.EndTime.Sub(m.Test.StartTime).Seconds())) + "\n\n" +
				styles.Footer.Render(summaryFooterLabel),
		)

		return lipgloss.JoinVertical(
			lipgloss.Center,
			headerText,
			"",
			summaryBox,
		)
	}

	// Normal active typing layout
	return lipgloss.JoinVertical(
		lipgloss.Center,
		headerText,
		"",
		statsBar,
		"",
		textDisplay,
		"",
		"",
		footerText,
	)
}

package trivia

import (
	"context"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/rishabhsai/terminal-arcade/internal/gemini"
	"github.com/rishabhsai/terminal-arcade/internal/styles"
)

type BackToMenuMsg struct{}

type state int

const (
	stateLoading state = iota
	stateQuestion
	stateJudging
	stateResult
	stateGameOver
)

type questionMsg struct {
	question string
	err      error
}

type judgeMsg struct {
	response string
	correct  bool
	err      error
}

type Model struct {
	gemini    *gemini.Client
	chat      *gemini.ChatSession
	input     textinput.Model
	state     state
	question  string
	answer    string
	feedback  string
	correct   bool
	score     int
	round     int
	maxRounds int
	history   []roundResult
	width     int
	height    int
	quitting  bool
	errMsg    string
}

type roundResult struct {
	question string
	answer   string
	correct  bool
	feedback string
}

func New(g *gemini.Client) tea.Model {
	ti := textinput.New()
	ti.Placeholder = "Type your answer..."
	ti.Focus()
	ti.Width = 50
	ti.CharLimit = 200

	ctx := context.Background()
	chat := g.Chat(ctx, `You are a trivia game host. You are fun, witty, and encouraging.

RULES:
1. When asked for a question, respond with ONLY the trivia question. No numbering, no preamble.
2. Questions should be interesting and span many topics: science, history, pop culture, geography, sports, etc.
3. Vary difficulty — mix easy, medium, and hard.
4. When judging an answer, respond in this EXACT format:
   CORRECT or INCORRECT
   [Brief explanation or fun fact]
5. Be generous with close answers — accept reasonable variations and misspellings.
6. Keep explanations to 1-2 sentences max.`)

	return Model{
		gemini:    g,
		chat:      chat,
		input:     ti,
		state:     stateLoading,
		maxRounds: 10,
		width:     80,
		height:    24,
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(textinput.Blink, m.askQuestion())
}

func (m Model) askQuestion() tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()
		resp, err := m.chat.Send(ctx, "Give me a trivia question.")
		if err != nil {
			return questionMsg{err: err}
		}
		return questionMsg{question: strings.TrimSpace(resp)}
	}
}

func (m Model) judgeAnswer(answer string) tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()
		prompt := fmt.Sprintf("My answer is: %s\n\nIs this correct? Remember to respond with CORRECT or INCORRECT on the first line, then a brief explanation.", answer)
		resp, err := m.chat.Send(ctx, prompt)
		if err != nil {
			return judgeMsg{err: err}
		}
		correct := strings.Contains(strings.ToUpper(resp), "CORRECT") && !strings.Contains(strings.ToUpper(resp), "INCORRECT")
		return judgeMsg{response: strings.TrimSpace(resp), correct: correct}
	}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case questionMsg:
		if msg.err != nil {
			m.errMsg = msg.err.Error()
			return m, nil
		}
		m.question = msg.question
		m.state = stateQuestion
		m.input.SetValue("")
		m.input.Focus()

	case judgeMsg:
		if msg.err != nil {
			m.errMsg = msg.err.Error()
			return m, nil
		}
		m.correct = msg.correct
		m.feedback = msg.response
		if m.correct {
			m.score++
		}
		m.history = append(m.history, roundResult{
			question: m.question,
			answer:   m.answer,
			correct:  m.correct,
			feedback: m.feedback,
		})
		m.state = stateResult

	case tea.KeyMsg:
		switch {
		case key.Matches(msg, key.NewBinding(key.WithKeys("ctrl+c"))):
			m.quitting = true
			return m, func() tea.Msg { return BackToMenuMsg{} }
		case key.Matches(msg, key.NewBinding(key.WithKeys("q", "esc"))):
			if m.state != stateQuestion {
				m.quitting = true
				return m, func() tea.Msg { return BackToMenuMsg{} }
			}
		}

		switch m.state {
		case stateQuestion:
			if key.Matches(msg, key.NewBinding(key.WithKeys("enter"))) {
				if m.input.Value() != "" {
					m.answer = m.input.Value()
					m.state = stateJudging
					return m, m.judgeAnswer(m.answer)
				}
			} else if key.Matches(msg, key.NewBinding(key.WithKeys("esc"))) {
				m.quitting = true
				return m, func() tea.Msg { return BackToMenuMsg{} }
			}
			var cmd tea.Cmd
			m.input, cmd = m.input.Update(msg)
			return m, cmd

		case stateResult:
			if key.Matches(msg, key.NewBinding(key.WithKeys("enter", " "))) {
				m.round++
				if m.round >= m.maxRounds {
					m.state = stateGameOver
				} else {
					m.state = stateLoading
					return m, m.askQuestion()
				}
			}

		case stateGameOver:
			if key.Matches(msg, key.NewBinding(key.WithKeys("r"))) {
				n := New(m.gemini).(Model)
				n.width = m.width
				n.height = m.height
				return n, n.Init()
			}
			if key.Matches(msg, key.NewBinding(key.WithKeys("q", "esc"))) {
				m.quitting = true
				return m, func() tea.Msg { return BackToMenuMsg{} }
			}
		}
	}
	return m, nil
}

func (m Model) View() string {
	if m.quitting {
		return ""
	}

	var b strings.Builder

	title := lipgloss.NewStyle().Foreground(styles.Purple).Bold(true).Render("  🧠 TRIVIA")
	scoreStr := lipgloss.NewStyle().Foreground(styles.Yellow).Bold(true).Render(fmt.Sprintf("Score: %d/%d", m.score, m.round))
	roundStr := styles.Dim.Render(fmt.Sprintf("Round %d/%d", m.round+1, m.maxRounds))
	controls := styles.Dim.Render("esc: menu")
	b.WriteString(title + "  " + scoreStr + "  " + roundStr + "  " + controls + "\n")

	// Gemini badge
	badge := lipgloss.NewStyle().
		Foreground(styles.Purple).
		Italic(true).
		Render("  ✦ Powered by Gemini")
	b.WriteString(badge + "\n\n")

	if m.errMsg != "" {
		errBox := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(styles.Red).
			Foreground(styles.Red).
			Padding(1, 2).
			Render("Error: " + m.errMsg + "\n\nPress q to go back")
		b.WriteString(errBox)
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, b.String())
	}

	switch m.state {
	case stateLoading:
		loader := lipgloss.NewStyle().
			Foreground(styles.Purple).
			Bold(true).
			Render("  ✦ Gemini is thinking...")
		b.WriteString(loader + "\n")

	case stateQuestion:
		qBox := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(styles.Purple).
			Foreground(styles.White).
			Padding(1, 3).
			Width(60).
			Render(m.question)
		b.WriteString("  " + qBox + "\n\n")
		b.WriteString("  " + m.input.View() + "\n")
		b.WriteString(styles.Dim.Render("  Press Enter to submit") + "\n")

	case stateJudging:
		b.WriteString(lipgloss.NewStyle().Foreground(styles.Purple).Render("  ✦ Gemini is judging...") + "\n")

	case stateResult:
		// Show correct/incorrect
		if m.correct {
			b.WriteString(lipgloss.NewStyle().Foreground(styles.Green).Bold(true).Render("  ✓ CORRECT!") + "\n\n")
		} else {
			b.WriteString(lipgloss.NewStyle().Foreground(styles.Red).Bold(true).Render("  ✗ INCORRECT") + "\n\n")
		}

		// Question
		b.WriteString(styles.Dim.Render("  Q: "+m.question) + "\n")
		b.WriteString(lipgloss.NewStyle().Foreground(styles.Cyan).Render("  Your answer: "+m.answer) + "\n\n")

		// Gemini's feedback
		fbBox := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(styles.Purple).
			Foreground(styles.Gray).
			Padding(0, 2).
			Width(60).
			Render("✦ " + m.feedback)
		b.WriteString("  " + fbBox + "\n\n")
		b.WriteString(styles.Dim.Render("  Press Enter for next question") + "\n")

	case stateGameOver:
		// Final scoreboard
		header := lipgloss.NewStyle().
			Foreground(styles.Yellow).
			Bold(true).
			Render(fmt.Sprintf("🏆 Final Score: %d/%d", m.score, m.maxRounds))
		b.WriteString("  " + header + "\n\n")

		for i, r := range m.history {
			icon := lipgloss.NewStyle().Foreground(styles.Red).Render("✗")
			if r.correct {
				icon = lipgloss.NewStyle().Foreground(styles.Green).Render("✓")
			}
			q := r.question
			if len(q) > 50 {
				q = q[:47] + "..."
			}
			b.WriteString(fmt.Sprintf("  %s %2d. %s\n", icon, i+1, styles.Dim.Render(q)))
		}
		b.WriteString("\n" + styles.Dim.Render("  R to play again • Q to quit") + "\n")
	}

	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, b.String())
}

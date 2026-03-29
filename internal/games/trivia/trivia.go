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
	stateCategory state = iota
	stateLoading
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

type category struct {
	name string
	icon string
}

var categories = []category{
	{name: "Science & Nature", icon: "🔬"},
	{name: "History", icon: "📜"},
	{name: "Pop Culture & Entertainment", icon: "🎬"},
	{name: "Geography", icon: "🌍"},
	{name: "Sports", icon: "⚽"},
	{name: "Technology & Computers", icon: "💻"},
	{name: "Food & Drink", icon: "🍕"},
	{name: "Music", icon: "🎵"},
	{name: "Random Mix", icon: "🎲"},
}

type Model struct {
	gemini       *gemini.Client
	chat         *gemini.ChatSession
	input        textinput.Model
	state        state
	catCursor    int
	chosenCat    string
	question     string
	answer       string
	feedback     string
	correct      bool
	score        int
	round        int
	maxRounds    int
	history      []roundResult
	width        int
	height       int
	quitting     bool
	errMsg       string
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
	ti.Width = 50
	ti.CharLimit = 200

	return Model{
		gemini:    g,
		input:     ti,
		state:     stateCategory,
		maxRounds: 10,
		width:     80,
		height:    40,
	}
}

func (m Model) initChat() *gemini.ChatSession {
	ctx := context.Background()
	difficulty := "easy"
	if m.round >= 3 && m.round < 6 {
		difficulty = "medium"
	} else if m.round >= 6 && m.round < 8 {
		difficulty = "hard"
	} else if m.round >= 8 {
		difficulty = "very hard"
	}

	catInstruction := ""
	if m.chosenCat == "Random Mix" {
		catInstruction = "Pick any interesting topic for each question."
	} else {
		catInstruction = fmt.Sprintf("All questions must be about: %s", m.chosenCat)
	}

	prompt := fmt.Sprintf(`You are a trivia game host. You are fun, witty, and encouraging.

CATEGORY: %s
CURRENT DIFFICULTY: %s (round %d of %d)

RULES:
1. When asked for a question, respond with ONLY the trivia question. No numbering, no preamble, no "Here's a question:". Just the question.
2. %s
3. Make the question %s difficulty.
4. When judging an answer, respond in this EXACT format:
   CORRECT or INCORRECT
   [Brief explanation or fun fact, 1-2 sentences max]
5. Be generous with close answers — accept reasonable variations and misspellings.
6. Never include the answer in the question itself.`, m.chosenCat, difficulty, m.round+1, m.maxRounds, catInstruction, difficulty)

	return m.gemini.Chat(ctx, prompt)
}

func (m Model) Init() tea.Cmd {
	return textinput.Blink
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
		prompt := fmt.Sprintf("My answer is: %s\n\nIs this correct? Remember: first line must be CORRECT or INCORRECT, then a brief explanation.", answer)
		resp, err := m.chat.Send(ctx, prompt)
		if err != nil {
			return judgeMsg{err: err}
		}
		text := strings.TrimSpace(resp)
		upper := strings.ToUpper(text)
		correct := false
		if strings.HasPrefix(upper, "CORRECT") && !strings.HasPrefix(upper, "INCORRECT") {
			correct = true
		}
		return judgeMsg{response: text, correct: correct}
	}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case questionMsg:
		if msg.err != nil {
			m.errMsg = fmt.Sprintf("Gemini error: %v", msg.err)
			m.state = stateCategory
			return m, nil
		}
		m.question = msg.question
		m.state = stateQuestion
		m.input.SetValue("")
		m.input.Focus()
		return m, textinput.Blink

	case judgeMsg:
		if msg.err != nil {
			m.errMsg = fmt.Sprintf("Gemini error: %v", msg.err)
			m.state = stateQuestion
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
		}

		switch m.state {
		case stateCategory:
			switch {
			case key.Matches(msg, key.NewBinding(key.WithKeys("up", "k"))):
				if m.catCursor > 0 {
					m.catCursor--
				}
			case key.Matches(msg, key.NewBinding(key.WithKeys("down", "j"))):
				if m.catCursor < len(categories)-1 {
					m.catCursor++
				}
			case key.Matches(msg, key.NewBinding(key.WithKeys("enter"))):
				m.chosenCat = categories[m.catCursor].name
				m.chat = m.initChat()
				m.state = stateLoading
				m.errMsg = ""
				return m, m.askQuestion()
			case key.Matches(msg, key.NewBinding(key.WithKeys("q", "esc"))):
				m.quitting = true
				return m, func() tea.Msg { return BackToMenuMsg{} }
			}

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
					// Reinit chat with updated difficulty
					m.chat = m.initChat()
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

	switch m.state {
	case stateCategory:
		title := lipgloss.NewStyle().Foreground(styles.Purple).Bold(true).Render("  🧠 TRIVIA")
		b.WriteString(title + "\n")
		b.WriteString(lipgloss.NewStyle().Foreground(styles.Purple).Italic(true).Render("  ✦ Powered by Gemini") + "\n\n")
		b.WriteString(lipgloss.NewStyle().Foreground(styles.White).Bold(true).Render("  Choose a category:") + "\n\n")

		for i, cat := range categories {
			if i == m.catCursor {
				pointer := lipgloss.NewStyle().Foreground(styles.Purple).Bold(true).Render("  ▸ ")
				name := lipgloss.NewStyle().Foreground(styles.White).Bold(true).Render(cat.icon + " " + cat.name)
				b.WriteString(pointer + name + "\n")
			} else {
				name := lipgloss.NewStyle().Foreground(styles.DarkGray).Render("    " + cat.icon + " " + cat.name)
				b.WriteString(name + "\n")
			}
		}

		b.WriteString("\n" + styles.Dim.Render("  ↑↓ navigate • Enter select • q quit") + "\n")

		if m.errMsg != "" {
			b.WriteString("\n" + lipgloss.NewStyle().Foreground(styles.Red).Render("  "+m.errMsg) + "\n")
		}

	default:
		title := lipgloss.NewStyle().Foreground(styles.Purple).Bold(true).Render("  🧠 TRIVIA")
		scoreStr := lipgloss.NewStyle().Foreground(styles.Yellow).Bold(true).Render(fmt.Sprintf("Score: %d/%d", m.score, m.round))
		roundStr := styles.Dim.Render(fmt.Sprintf("Round %d/%d", m.round+1, m.maxRounds))
		controls := styles.Dim.Render("esc: menu")
		b.WriteString(title + "  " + scoreStr + "  " + roundStr + "  " + controls + "\n")

		// Category + difficulty
		diff := "Easy"
		diffColor := styles.Green
		if m.round >= 3 && m.round < 6 {
			diff = "Medium"
			diffColor = styles.Yellow
		} else if m.round >= 6 && m.round < 8 {
			diff = "Hard"
			diffColor = styles.Orange
		} else if m.round >= 8 {
			diff = "Very Hard"
			diffColor = styles.Red
		}

		catStr := lipgloss.NewStyle().Foreground(styles.Purple).Italic(true).Render("  ✦ " + m.chosenCat)
		diffStr := lipgloss.NewStyle().Foreground(diffColor).Bold(true).Render(" • " + diff)
		b.WriteString(catStr + diffStr + "\n\n")

		if m.errMsg != "" {
			b.WriteString(lipgloss.NewStyle().Foreground(styles.Red).Render("  "+m.errMsg) + "\n\n")
		}

		switch m.state {
		case stateLoading:
			b.WriteString(lipgloss.NewStyle().Foreground(styles.Purple).Bold(true).Render("  ✦ Gemini is thinking...") + "\n")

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
			if m.correct {
				b.WriteString(lipgloss.NewStyle().Foreground(styles.Green).Bold(true).Render("  ✓ CORRECT!") + "\n\n")
			} else {
				b.WriteString(lipgloss.NewStyle().Foreground(styles.Red).Bold(true).Render("  ✗ INCORRECT") + "\n\n")
			}

			b.WriteString(styles.Dim.Render("  Q: "+m.question) + "\n")
			b.WriteString(lipgloss.NewStyle().Foreground(styles.Cyan).Render("  Your answer: "+m.answer) + "\n\n")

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
			header := lipgloss.NewStyle().
				Foreground(styles.Yellow).
				Bold(true).
				Render(fmt.Sprintf("🏆 Final Score: %d/%d", m.score, m.maxRounds))
			b.WriteString("  " + header + "\n")
			b.WriteString("  " + lipgloss.NewStyle().Foreground(styles.Gray).Render("Category: "+m.chosenCat) + "\n\n")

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
	}

	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, b.String())
}

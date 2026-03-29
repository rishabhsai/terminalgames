package twentyq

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
	stateThinking state = iota
	stateAsking
	stateWaiting
	stateWon
	stateLost
)

type thinkMsg struct {
	confirmation string
	err          error
}

type answerMsg struct {
	response string
	won      bool
	err      error
}

type Model struct {
	gemini      *gemini.Client
	chat        *gemini.ChatSession
	input       textinput.Model
	state       state
	questions   []qa
	questionsLeft int
	confirmation string
	width       int
	height      int
	quitting    bool
	errMsg      string
}

type qa struct {
	question string
	answer   string
}

func New(g *gemini.Client) tea.Model {
	ti := textinput.New()
	ti.Placeholder = "Ask a yes/no question or guess..."
	ti.Focus()
	ti.Width = 55
	ti.CharLimit = 200

	ctx := context.Background()
	chat := g.Chat(ctx, `You are playing 20 Questions. You think of something (an object, animal, person, or concept) and the player asks yes/no questions to guess it.

RULES:
1. When I say "START", think of something and respond with ONLY: "I'm thinking of something! It's a [category: person/place/thing/animal]. Ask me yes/no questions to figure it out!"
2. For yes/no questions, respond with ONLY "Yes.", "No.", or "Sort of." followed by a very brief optional hint (max 10 words).
3. If the player guesses correctly, respond EXACTLY: "🎉 CORRECT! It was [thing]! [brief celebration]"
4. If they ask what it was (out of guesses), respond: "It was [thing]! [brief reaction]"
5. Never reveal the answer early. Be honest with your answers.
6. Pick fun, interesting things — not too obscure, not too easy.`)

	return Model{
		gemini:        g,
		chat:          chat,
		input:         ti,
		state:         stateThinking,
		questionsLeft: 20,
		width:         80,
		height:        24,
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(textinput.Blink, m.startGame())
}

func (m Model) startGame() tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()
		resp, err := m.chat.Send(ctx, "START")
		if err != nil {
			return thinkMsg{err: err}
		}
		return thinkMsg{confirmation: strings.TrimSpace(resp)}
	}
}

func (m Model) askGemini(question string) tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()
		resp, err := m.chat.Send(ctx, question)
		if err != nil {
			return answerMsg{err: err}
		}
		text := strings.TrimSpace(resp)
		won := strings.Contains(text, "CORRECT") || strings.Contains(text, "🎉")
		return answerMsg{response: text, won: won}
	}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case thinkMsg:
		if msg.err != nil {
			m.errMsg = msg.err.Error()
			return m, nil
		}
		m.confirmation = msg.confirmation
		m.state = stateAsking

	case answerMsg:
		if msg.err != nil {
			m.errMsg = msg.err.Error()
			return m, nil
		}
		// Add to history
		if len(m.questions) > 0 {
			m.questions[len(m.questions)-1].answer = msg.response
		}
		if msg.won {
			m.state = stateWon
		} else if m.questionsLeft <= 0 {
			m.state = stateLost
		} else {
			m.state = stateAsking
			m.input.Focus()
		}

	case tea.KeyMsg:
		switch {
		case key.Matches(msg, key.NewBinding(key.WithKeys("ctrl+c"))):
			m.quitting = true
			return m, func() tea.Msg { return BackToMenuMsg{} }
		}

		switch m.state {
		case stateAsking:
			if key.Matches(msg, key.NewBinding(key.WithKeys("enter"))) {
				if m.input.Value() != "" {
					q := m.input.Value()
					m.questions = append(m.questions, qa{question: q})
					m.questionsLeft--
					m.input.SetValue("")
					m.state = stateWaiting
					return m, m.askGemini(q)
				}
			} else if key.Matches(msg, key.NewBinding(key.WithKeys("esc"))) {
				m.quitting = true
				return m, func() tea.Msg { return BackToMenuMsg{} }
			}
			var cmd tea.Cmd
			m.input, cmd = m.input.Update(msg)
			return m, cmd

		case stateWon, stateLost:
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

	title := lipgloss.NewStyle().Foreground(styles.Purple).Bold(true).Render("  🔮 20 QUESTIONS")
	remaining := lipgloss.NewStyle().Foreground(styles.Yellow).Bold(true).Render(fmt.Sprintf("Questions left: %d", m.questionsLeft))
	b.WriteString(title + "  " + remaining + "\n")
	badge := lipgloss.NewStyle().Foreground(styles.Purple).Italic(true).Render("  ✦ Powered by Gemini")
	b.WriteString(badge + "\n\n")

	if m.errMsg != "" {
		b.WriteString(lipgloss.NewStyle().Foreground(styles.Red).Render("  Error: "+m.errMsg) + "\n")
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, b.String())
	}

	switch m.state {
	case stateThinking:
		b.WriteString(lipgloss.NewStyle().Foreground(styles.Purple).Render("  ✦ Gemini is thinking of something...") + "\n")

	case stateAsking, stateWaiting:
		// Show confirmation
		if m.confirmation != "" {
			confBox := lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(styles.Purple).
				Foreground(styles.White).
				Padding(0, 2).
				Width(60).
				Render("✦ " + m.confirmation)
			b.WriteString("  " + confBox + "\n\n")
		}

		// History
		start := 0
		if len(m.questions) > 8 {
			start = len(m.questions) - 8
		}
		for i := start; i < len(m.questions); i++ {
			qa := m.questions[i]
			num := lipgloss.NewStyle().Foreground(styles.DarkGray).Render(fmt.Sprintf("  %2d.", i+1))
			q := lipgloss.NewStyle().Foreground(styles.Cyan).Render(qa.question)
			b.WriteString(num + " " + q + "\n")
			if qa.answer != "" {
				a := lipgloss.NewStyle().Foreground(styles.Gray).Render("      ✦ " + qa.answer)
				b.WriteString(a + "\n")
			}
		}
		b.WriteString("\n")

		if m.state == stateAsking {
			b.WriteString("  " + m.input.View() + "\n")
			b.WriteString(styles.Dim.Render("  Enter to ask • try to guess!") + "\n")
		} else {
			b.WriteString(lipgloss.NewStyle().Foreground(styles.Purple).Render("  ✦ Gemini is thinking...") + "\n")
		}

	case stateWon:
		winBox := lipgloss.NewStyle().
			Border(lipgloss.DoubleBorder()).
			BorderForeground(styles.Green).
			Foreground(styles.Green).
			Bold(true).
			Padding(1, 3).
			Render(fmt.Sprintf("🎉 YOU GOT IT!\n\nGuessed in %d questions\n\nR to play again • Q to quit", len(m.questions)))
		b.WriteString(lipgloss.PlaceHorizontal(m.width, lipgloss.Center, winBox))

	case stateLost:
		loseBox := lipgloss.NewStyle().
			Border(lipgloss.DoubleBorder()).
			BorderForeground(styles.Red).
			Foreground(styles.Red).
			Bold(true).
			Padding(1, 3).
			Render("😔 Out of questions!\n\n" + m.lastAnswer() + "\n\nR to play again • Q to quit")
		b.WriteString(lipgloss.PlaceHorizontal(m.width, lipgloss.Center, loseBox))
	}

	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, b.String())
}

func (m Model) lastAnswer() string {
	if len(m.questions) > 0 {
		last := m.questions[len(m.questions)-1]
		if last.answer != "" {
			return last.answer
		}
	}
	return ""
}

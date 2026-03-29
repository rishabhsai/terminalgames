package connect4

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/rishabhsai/terminal-arcade/internal/gemini"
	"github.com/rishabhsai/terminal-arcade/internal/styles"
)

const (
	cols = 7
	rows = 7
)

type cellType int

const (
	empty cellType = iota
	player
	ai
)

type BackToMenuMsg struct{}

type gameState int

const (
	statePlayerTurn gameState = iota
	stateAIThinking
	statePlayerWin
	stateAIWin
	stateDraw
)

type aiMoveMsg struct {
	col     int
	comment string
	err     error
}

type Model struct {
	gemini    *gemini.Client
	chat      *gemini.ChatSession
	board     [rows][cols]cellType
	cursor    int
	state     gameState
	aiComment string
	width     int
	height    int
	quitting  bool
	errMsg    string
}

func New(g *gemini.Client) tea.Model {
	ctx := context.Background()
	chat := g.Chat(ctx, `You are playing Connect 4 against a human. You are the ⬤ player (AI). The human is the ● player.

RULES:
1. When I show you the board and say it's your turn, respond with EXACTLY this format:
   COLUMN: [number 1-7]
   [A short trash-talk comment, max 15 words]
2. The column number must be 1-7 (left to right).
3. Pick a VALID column (one that isn't full).
4. Play strategically — try to win, block the opponent's winning moves.
5. Be competitive and fun with your comments.

The board uses:
· = empty
● = human (player)
⬤ = you (AI)
Columns are numbered 1-7 from left to right.`)

	return Model{
		gemini: g,
		chat:   chat,
		cursor: 3,
		state:  statePlayerTurn,
		width:  80,
		height: 24,
	}
}

func (m Model) Init() tea.Cmd { return nil }

func (m *Model) dropPiece(col int, who cellType) bool {
	for row := rows - 1; row >= 0; row-- {
		if m.board[row][col] == empty {
			m.board[row][col] = who
			return true
		}
	}
	return false
}

func (m *Model) checkWin(who cellType) bool {
	// Horizontal, vertical, diagonal checks
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			if m.board[r][c] != who {
				continue
			}
			// Right
			if c+3 < cols && m.board[r][c+1] == who && m.board[r][c+2] == who && m.board[r][c+3] == who {
				return true
			}
			// Down
			if r+3 < rows && m.board[r+1][c] == who && m.board[r+2][c] == who && m.board[r+3][c] == who {
				return true
			}
			// Diagonal down-right
			if r+3 < rows && c+3 < cols && m.board[r+1][c+1] == who && m.board[r+2][c+2] == who && m.board[r+3][c+3] == who {
				return true
			}
			// Diagonal down-left
			if r+3 < rows && c-3 >= 0 && m.board[r+1][c-1] == who && m.board[r+2][c-2] == who && m.board[r+3][c-3] == who {
				return true
			}
		}
	}
	return false
}

func (m *Model) isFull() bool {
	for c := 0; c < cols; c++ {
		if m.board[0][c] == empty {
			return false
		}
	}
	return true
}

func (m Model) boardString() string {
	var sb strings.Builder
	sb.WriteString("  1 2 3 4 5 6 7\n")
	for r := 0; r < rows; r++ {
		sb.WriteString("  ")
		for c := 0; c < cols; c++ {
			switch m.board[r][c] {
			case empty:
				sb.WriteString("· ")
			case player:
				sb.WriteString("● ")
			case ai:
				sb.WriteString("⬤ ")
			}
		}
		sb.WriteString("\n")
	}
	return sb.String()
}

func (m Model) getAIMove() tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()
		prompt := fmt.Sprintf("Current board:\n%s\nIt's your turn (⬤). Pick a column.", m.boardString())
		resp, err := m.chat.Send(ctx, prompt)
		if err != nil {
			return aiMoveMsg{err: err}
		}

		text := strings.TrimSpace(resp)
		// Parse column number
		col := -1
		for _, line := range strings.Split(text, "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(strings.ToUpper(line), "COLUMN") {
				parts := strings.Split(line, ":")
				if len(parts) >= 2 {
					numStr := strings.TrimSpace(parts[1])
					if n, err := strconv.Atoi(numStr); err == nil && n >= 1 && n <= 7 {
						col = n - 1
					}
				}
			}
		}

		// Extract comment (everything after first line)
		comment := ""
		lines := strings.Split(text, "\n")
		if len(lines) > 1 {
			comment = strings.TrimSpace(strings.Join(lines[1:], " "))
		}
		if len(comment) > 80 {
			comment = comment[:80]
		}

		// Fallback: find any valid column
		if col == -1 {
			for c := 0; c < cols; c++ {
				if m.board[0][c] == empty {
					col = c
					break
				}
			}
		}

		return aiMoveMsg{col: col, comment: comment}
	}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case aiMoveMsg:
		if msg.err != nil {
			m.errMsg = msg.err.Error()
			m.state = statePlayerTurn
			return m, nil
		}
		m.aiComment = msg.comment
		if msg.col >= 0 && msg.col < cols {
			m.dropPiece(msg.col, ai)
		}
		if m.checkWin(ai) {
			m.state = stateAIWin
		} else if m.isFull() {
			m.state = stateDraw
		} else {
			m.state = statePlayerTurn
		}

	case tea.KeyMsg:
		switch {
		case key.Matches(msg, key.NewBinding(key.WithKeys("ctrl+c"))):
			m.quitting = true
			return m, func() tea.Msg { return BackToMenuMsg{} }
		}

		switch m.state {
		case statePlayerTurn:
			switch {
			case key.Matches(msg, key.NewBinding(key.WithKeys("left", "a"))):
				if m.cursor > 0 {
					m.cursor--
				}
			case key.Matches(msg, key.NewBinding(key.WithKeys("right", "d"))):
				if m.cursor < cols-1 {
					m.cursor++
				}
			case key.Matches(msg, key.NewBinding(key.WithKeys("enter", " "))):
				if m.board[0][m.cursor] == empty {
					m.dropPiece(m.cursor, player)
					if m.checkWin(player) {
						m.state = statePlayerWin
					} else if m.isFull() {
						m.state = stateDraw
					} else {
						m.state = stateAIThinking
						return m, m.getAIMove()
					}
				}
			case key.Matches(msg, key.NewBinding(key.WithKeys("q", "esc"))):
				m.quitting = true
				return m, func() tea.Msg { return BackToMenuMsg{} }
			}

		case statePlayerWin, stateAIWin, stateDraw:
			switch {
			case key.Matches(msg, key.NewBinding(key.WithKeys("r"))):
				n := New(m.gemini).(Model)
				n.width = m.width
				n.height = m.height
				return n, nil
			case key.Matches(msg, key.NewBinding(key.WithKeys("q", "esc"))):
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

	title := lipgloss.NewStyle().Foreground(styles.Purple).Bold(true).Render("  🔴 CONNECT 4")
	turnStr := ""
	switch m.state {
	case statePlayerTurn:
		turnStr = lipgloss.NewStyle().Foreground(styles.Green).Render("Your turn")
	case stateAIThinking:
		turnStr = lipgloss.NewStyle().Foreground(styles.Purple).Render("✦ Gemini thinking...")
	}
	b.WriteString(title + "  " + turnStr + "\n")
	b.WriteString(lipgloss.NewStyle().Foreground(styles.Purple).Italic(true).Render("  ✦ VS Gemini") + "\n\n")

	// AI comment
	if m.aiComment != "" {
		b.WriteString(lipgloss.NewStyle().Foreground(styles.Purple).Italic(true).Render("  💬 "+m.aiComment) + "\n\n")
	}

	if m.errMsg != "" {
		b.WriteString(lipgloss.NewStyle().Foreground(styles.Red).Render("  Error: "+m.errMsg) + "\n\n")
	}

	// Column selector
	selector := "  "
	for c := 0; c < cols; c++ {
		if c == m.cursor && m.state == statePlayerTurn {
			selector += lipgloss.NewStyle().Foreground(styles.Green).Bold(true).Render(" ▼ ")
		} else {
			selector += "   "
		}
	}
	b.WriteString(selector + "\n")

	// Board
	topBorder := lipgloss.NewStyle().Foreground(styles.DarkGray).Render("  ╭" + strings.Repeat("───", cols) + "╮")
	b.WriteString(topBorder + "\n")

	for r := 0; r < rows; r++ {
		b.WriteString(lipgloss.NewStyle().Foreground(styles.DarkGray).Render("  │"))
		for c := 0; c < cols; c++ {
			switch m.board[r][c] {
			case empty:
				b.WriteString(lipgloss.NewStyle().Foreground(styles.DarkGray).Render(" · "))
			case player:
				b.WriteString(lipgloss.NewStyle().Foreground(styles.Red).Bold(true).Render(" ██"))
			case ai:
				b.WriteString(lipgloss.NewStyle().Foreground(styles.Yellow).Bold(true).Render(" ██"))
			}
		}
		b.WriteString(lipgloss.NewStyle().Foreground(styles.DarkGray).Render("│") + "\n")
	}

	botBorder := lipgloss.NewStyle().Foreground(styles.DarkGray).Render("  ╰" + strings.Repeat("───", cols) + "╯")
	b.WriteString(botBorder + "\n")

	// Column numbers
	nums := "  "
	for c := 1; c <= cols; c++ {
		nums += lipgloss.NewStyle().Foreground(styles.Gray).Render(fmt.Sprintf(" %d ", c))
	}
	b.WriteString(nums + "\n\n")

	// Legend
	b.WriteString(lipgloss.NewStyle().Foreground(styles.Red).Bold(true).Render("  ██ You") + "  " +
		lipgloss.NewStyle().Foreground(styles.Yellow).Bold(true).Render("██ Gemini") + "\n")

	switch m.state {
	case statePlayerTurn:
		b.WriteString(styles.Dim.Render("  ←→ move • Enter drop • q quit") + "\n")
	case statePlayerWin:
		b.WriteString(lipgloss.NewStyle().Foreground(styles.Green).Bold(true).Render("\n  🎉 YOU WIN!") + "\n")
		b.WriteString(styles.Dim.Render("  R restart • Q quit") + "\n")
	case stateAIWin:
		b.WriteString(lipgloss.NewStyle().Foreground(styles.Red).Bold(true).Render("\n  😈 Gemini wins!") + "\n")
		b.WriteString(styles.Dim.Render("  R restart • Q quit") + "\n")
	case stateDraw:
		b.WriteString(lipgloss.NewStyle().Foreground(styles.Yellow).Bold(true).Render("\n  🤝 Draw!") + "\n")
		b.WriteString(styles.Dim.Render("  R restart • Q quit") + "\n")
	}

	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, b.String())
}

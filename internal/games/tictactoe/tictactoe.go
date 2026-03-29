package tictactoe

import (
	"fmt"
	"math/rand"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/rishabhsai/terminal-arcade/internal/styles"
)

type BackToMenuMsg struct{}

type cellType int

const (
	empty cellType = iota
	x
	o
)

type gameState int

const (
	statePlaying gameState = iota
	stateXWins
	stateOWins
	stateDraw
)

type Model struct {
	board    [3][3]cellType
	cursor   int // 0-8 position
	turn     cellType
	state    gameState
	vsBot    bool
	playerX  int
	playerO  int
	draws    int
	width    int
	height   int
	quitting bool
}

func New() tea.Model {
	return Model{
		turn:  x,
		vsBot: true,
		width: 80,
		height: 24,
	}
}

func (m Model) Init() tea.Cmd { return nil }

func (m *Model) makeMove(pos int) bool {
	r, c := pos/3, pos%3
	if m.board[r][c] != empty {
		return false
	}
	m.board[r][c] = m.turn
	return true
}

func (m *Model) checkWinner() {
	lines := [][3][2]int{
		{{0, 0}, {0, 1}, {0, 2}}, {{1, 0}, {1, 1}, {1, 2}}, {{2, 0}, {2, 1}, {2, 2}}, // rows
		{{0, 0}, {1, 0}, {2, 0}}, {{0, 1}, {1, 1}, {2, 1}}, {{0, 2}, {1, 2}, {2, 2}}, // cols
		{{0, 0}, {1, 1}, {2, 2}}, {{0, 2}, {1, 1}, {2, 0}}, // diagonals
	}
	for _, line := range lines {
		a := m.board[line[0][0]][line[0][1]]
		b := m.board[line[1][0]][line[1][1]]
		c := m.board[line[2][0]][line[2][1]]
		if a != empty && a == b && b == c {
			if a == x {
				m.state = stateXWins
				m.playerX++
			} else {
				m.state = stateOWins
				m.playerO++
			}
			return
		}
	}
	// Check draw
	full := true
	for r := 0; r < 3; r++ {
		for c := 0; c < 3; c++ {
			if m.board[r][c] == empty {
				full = false
			}
		}
	}
	if full {
		m.state = stateDraw
		m.draws++
	}
}

func (m *Model) botMove() {
	// Minimax bot
	bestScore := -1000
	bestMove := -1
	for i := 0; i < 9; i++ {
		r, c := i/3, i%3
		if m.board[r][c] == empty {
			m.board[r][c] = o
			score := m.minimax(0, false)
			m.board[r][c] = empty
			if score > bestScore {
				bestScore = score
				bestMove = i
			}
		}
	}
	if bestMove >= 0 {
		r, c := bestMove/3, bestMove%3
		m.board[r][c] = o
	}
}

func (m *Model) minimax(depth int, isMaximizing bool) int {
	// Check terminal states
	if m.hasWon(o) {
		return 10 - depth
	}
	if m.hasWon(x) {
		return depth - 10
	}
	if m.boardFull() {
		return 0
	}

	if isMaximizing {
		bestScore := -1000
		for i := 0; i < 9; i++ {
			r, c := i/3, i%3
			if m.board[r][c] == empty {
				m.board[r][c] = o
				score := m.minimax(depth+1, false)
				m.board[r][c] = empty
				if score > bestScore {
					bestScore = score
				}
			}
		}
		return bestScore
	}
	bestScore := 1000
	for i := 0; i < 9; i++ {
		r, c := i/3, i%3
		if m.board[r][c] == empty {
			m.board[r][c] = x
			score := m.minimax(depth+1, true)
			m.board[r][c] = empty
			if score < bestScore {
				bestScore = score
			}
		}
	}
	return bestScore
}

func (m *Model) hasWon(who cellType) bool {
	lines := [][3][2]int{
		{{0, 0}, {0, 1}, {0, 2}}, {{1, 0}, {1, 1}, {1, 2}}, {{2, 0}, {2, 1}, {2, 2}},
		{{0, 0}, {1, 0}, {2, 0}}, {{0, 1}, {1, 1}, {2, 1}}, {{0, 2}, {1, 2}, {2, 2}},
		{{0, 0}, {1, 1}, {2, 2}}, {{0, 2}, {1, 1}, {2, 0}},
	}
	for _, line := range lines {
		a := m.board[line[0][0]][line[0][1]]
		b := m.board[line[1][0]][line[1][1]]
		c := m.board[line[2][0]][line[2][1]]
		if a == who && b == who && c == who {
			return true
		}
	}
	return false
}

func (m *Model) boardFull() bool {
	for r := 0; r < 3; r++ {
		for c := 0; c < 3; c++ {
			if m.board[r][c] == empty {
				return false
			}
		}
	}
	return true
}

func (m *Model) reset() {
	m.board = [3][3]cellType{}
	m.state = statePlaying
	m.turn = x
	m.cursor = 4
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case tea.KeyMsg:
		switch {
		case key.Matches(msg, key.NewBinding(key.WithKeys("ctrl+c"))):
			m.quitting = true
			return m, func() tea.Msg { return BackToMenuMsg{} }
		}

		if m.state != statePlaying {
			switch {
			case key.Matches(msg, key.NewBinding(key.WithKeys("r"))):
				m.reset()
			case key.Matches(msg, key.NewBinding(key.WithKeys("q", "esc"))):
				m.quitting = true
				return m, func() tea.Msg { return BackToMenuMsg{} }
			}
			return m, nil
		}

		switch {
		case key.Matches(msg, key.NewBinding(key.WithKeys("up", "w"))):
			if m.cursor >= 3 {
				m.cursor -= 3
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("down", "s"))):
			if m.cursor < 6 {
				m.cursor += 3
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("left", "a"))):
			if m.cursor%3 > 0 {
				m.cursor--
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("right", "d"))):
			if m.cursor%3 < 2 {
				m.cursor++
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("enter", " "))):
			if m.makeMove(m.cursor) {
				m.checkWinner()
				if m.state == statePlaying && m.vsBot {
					m.turn = o
					m.botMove()
					m.turn = x
					m.checkWinner()
				} else if m.state == statePlaying {
					if m.turn == x {
						m.turn = o
					} else {
						m.turn = x
					}
				}
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("q", "esc"))):
			m.quitting = true
			return m, func() tea.Msg { return BackToMenuMsg{} }
		}
	}
	return m, nil
}

// Ignore this, used as placeholder for random in future
var _ = rand.Intn

func (m Model) View() string {
	if m.quitting {
		return ""
	}

	var b strings.Builder

	title := lipgloss.NewStyle().Foreground(styles.Cyan).Bold(true).Render("  ❌ TIC-TAC-TOE")
	mode := lipgloss.NewStyle().Foreground(styles.Orange).Render("vs Minimax Bot")
	b.WriteString(title + "  " + mode + "\n")
	score := lipgloss.NewStyle().Foreground(styles.Yellow).Render(fmt.Sprintf("  X: %d  O: %d  Draw: %d", m.playerX, m.playerO, m.draws))
	b.WriteString(score + "\n\n")

	// Board
	for r := 0; r < 3; r++ {
		if r > 0 {
			b.WriteString(lipgloss.NewStyle().Foreground(styles.DarkGray).Render("  ─────┼─────┼─────") + "\n")
		}
		b.WriteString("  ")
		for c := 0; c < 3; c++ {
			pos := r*3 + c
			if c > 0 {
				b.WriteString(lipgloss.NewStyle().Foreground(styles.DarkGray).Render("│"))
			}

			isCursor := pos == m.cursor
			cell := m.board[r][c]

			var cellStr string
			switch cell {
			case empty:
				if isCursor {
					cellStr = lipgloss.NewStyle().Background(styles.DarkGray).Foreground(styles.Gray).Render("  ·  ")
				} else {
					cellStr = "  ·  "
				}
			case x:
				xStyle := lipgloss.NewStyle().Foreground(styles.Red).Bold(true)
				if isCursor {
					xStyle = xStyle.Background(styles.DarkGray)
				}
				cellStr = xStyle.Render("  X  ")
			case o:
				oStyle := lipgloss.NewStyle().Foreground(styles.Cyan).Bold(true)
				if isCursor {
					oStyle = oStyle.Background(styles.DarkGray)
				}
				cellStr = oStyle.Render("  O  ")
			}
			b.WriteString(cellStr)
		}
		b.WriteString("\n")
	}

	b.WriteString("\n")

	switch m.state {
	case statePlaying:
		turn := lipgloss.NewStyle().Foreground(styles.Red).Bold(true).Render("X")
		if m.turn == o {
			turn = lipgloss.NewStyle().Foreground(styles.Cyan).Bold(true).Render("O")
		}
		b.WriteString("  " + turn + "'s turn\n")
		b.WriteString(styles.Dim.Render("  WASD/Arrows • Enter place • q quit") + "\n")
	case stateXWins:
		b.WriteString(lipgloss.NewStyle().Foreground(styles.Green).Bold(true).Render("  🎉 X wins!") + "\n")
		b.WriteString(styles.Dim.Render("  R restart • Q quit") + "\n")
	case stateOWins:
		b.WriteString(lipgloss.NewStyle().Foreground(styles.Red).Bold(true).Render("  🤖 Bot wins!") + "\n")
		b.WriteString(styles.Dim.Render("  R restart • Q quit") + "\n")
	case stateDraw:
		b.WriteString(lipgloss.NewStyle().Foreground(styles.Yellow).Bold(true).Render("  🤝 Draw!") + "\n")
		b.WriteString(styles.Dim.Render("  R restart • Q quit") + "\n")
	}

	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, b.String())
}

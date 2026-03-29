package tetris

import (
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/rishabhsai/terminal-arcade/internal/styles"
)

const (
	boardW   = 10
	boardH   = 20
	cellW    = 2 // each cell is 2 chars wide
	tickRate = 500 * time.Millisecond
)

// ── Tetromino Definitions ───────────────────────────────────────────────────

type piece struct {
	blocks []point
	color  lipgloss.Color
}

type point struct{ x, y int }

type BackToMenuMsg struct{}

var tetrominoes = []piece{
	{blocks: []point{{0, 0}, {1, 0}, {2, 0}, {3, 0}}, color: lipgloss.Color("#8BE9FD")}, // I
	{blocks: []point{{0, 0}, {0, 1}, {1, 0}, {1, 1}}, color: lipgloss.Color("#F1FA8C")}, // O
	{blocks: []point{{0, 0}, {1, 0}, {2, 0}, {1, 1}}, color: lipgloss.Color("#BD93F9")}, // T
	{blocks: []point{{0, 0}, {1, 0}, {1, 1}, {2, 1}}, color: lipgloss.Color("#FF5555")}, // S
	{blocks: []point{{1, 0}, {2, 0}, {0, 1}, {1, 1}}, color: lipgloss.Color("#50FA7B")}, // Z
	{blocks: []point{{0, 0}, {0, 1}, {1, 1}, {2, 1}}, color: lipgloss.Color("#FFB86C")}, // J
	{blocks: []point{{2, 0}, {0, 1}, {1, 1}, {2, 1}}, color: lipgloss.Color("#FF79C6")}, // L
}

type tickMsg time.Time

// ── Model ───────────────────────────────────────────────────────────────────

type cell struct {
	filled bool
	color  lipgloss.Color
}

type Model struct {
	board    [boardH][boardW]cell
	current  piece
	currentX int
	currentY int
	next     piece
	score    int
	lines    int
	level    int
	gameOver bool
	width    int
	height   int
	quitting bool
}

func New() tea.Model {
	m := Model{
		width:  80,
		height: 24,
		level:  1,
	}
	m.current = randomPiece()
	m.currentX = boardW/2 - 1
	m.currentY = 0
	m.next = randomPiece()
	return m
}

func randomPiece() piece {
	p := tetrominoes[rand.Intn(len(tetrominoes))]
	// Deep copy blocks
	blocks := make([]point, len(p.blocks))
	copy(blocks, p.blocks)
	return piece{blocks: blocks, color: p.color}
}

func tick(d time.Duration) tea.Cmd {
	return tea.Tick(d, func(t time.Time) tea.Msg { return tickMsg(t) })
}

func (m Model) Init() tea.Cmd {
	return tick(tickRate)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case tea.KeyMsg:
		switch {
		case key.Matches(msg, key.NewBinding(key.WithKeys("left", "a"))):
			m.tryMove(-1, 0)
		case key.Matches(msg, key.NewBinding(key.WithKeys("right", "d"))):
			m.tryMove(1, 0)
		case key.Matches(msg, key.NewBinding(key.WithKeys("down", "s"))):
			if !m.tryMove(0, 1) {
				m.lockPiece()
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("up", "w"))):
			m.rotate()
		case key.Matches(msg, key.NewBinding(key.WithKeys(" "))):
			// Hard drop
			for m.tryMove(0, 1) {
			}
			m.lockPiece()
		case key.Matches(msg, key.NewBinding(key.WithKeys("r"))):
			if m.gameOver {
				n := New().(Model)
				n.width = m.width
				n.height = m.height
				return n, tick(tickRate)
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("q", "esc"))):
			m.quitting = true
			return m, func() tea.Msg { return BackToMenuMsg{} }
		}

	case tickMsg:
		if m.gameOver {
			return m, nil
		}
		if !m.tryMove(0, 1) {
			m.lockPiece()
		}
		speed := tickRate - time.Duration(m.level-1)*40*time.Millisecond
		if speed < 100*time.Millisecond {
			speed = 100 * time.Millisecond
		}
		return m, tick(speed)
	}
	return m, nil
}

func (m *Model) tryMove(dx, dy int) bool {
	for _, b := range m.current.blocks {
		nx := m.currentX + b.x + dx
		ny := m.currentY + b.y + dy
		if nx < 0 || nx >= boardW || ny >= boardH {
			return false
		}
		if ny >= 0 && m.board[ny][nx].filled {
			return false
		}
	}
	m.currentX += dx
	m.currentY += dy
	return true
}

func (m *Model) rotate() {
	rotated := make([]point, len(m.current.blocks))
	// Find bounds for rotation pivot
	for i, b := range m.current.blocks {
		rotated[i] = point{-b.y, b.x}
	}
	// Normalize to positive coordinates
	minX, minY := rotated[0].x, rotated[0].y
	for _, b := range rotated {
		if b.x < minX {
			minX = b.x
		}
		if b.y < minY {
			minY = b.y
		}
	}
	for i := range rotated {
		rotated[i].x -= minX
		rotated[i].y -= minY
	}
	// Check if valid
	for _, b := range rotated {
		nx := m.currentX + b.x
		ny := m.currentY + b.y
		if nx < 0 || nx >= boardW || ny >= boardH {
			return
		}
		if ny >= 0 && m.board[ny][nx].filled {
			return
		}
	}
	m.current.blocks = rotated
}

func (m *Model) lockPiece() {
	for _, b := range m.current.blocks {
		x := m.currentX + b.x
		y := m.currentY + b.y
		if y >= 0 && y < boardH && x >= 0 && x < boardW {
			m.board[y][x] = cell{filled: true, color: m.current.color}
		}
	}
	m.clearLines()
	m.current = m.next
	m.next = randomPiece()
	m.currentX = boardW/2 - 1
	m.currentY = 0

	// Check game over
	for _, b := range m.current.blocks {
		x := m.currentX + b.x
		y := m.currentY + b.y
		if y >= 0 && y < boardH && x >= 0 && x < boardW && m.board[y][x].filled {
			m.gameOver = true
			return
		}
	}
}

func (m *Model) clearLines() {
	cleared := 0
	for y := boardH - 1; y >= 0; y-- {
		full := true
		for x := 0; x < boardW; x++ {
			if !m.board[y][x].filled {
				full = false
				break
			}
		}
		if full {
			cleared++
			// Shift everything down
			for yy := y; yy > 0; yy-- {
				m.board[yy] = m.board[yy-1]
			}
			m.board[0] = [boardW]cell{}
			y++ // recheck this row
		}
	}
	if cleared > 0 {
		m.lines += cleared
		points := []int{0, 100, 300, 500, 800}
		if cleared <= 4 {
			m.score += points[cleared] * m.level
		}
		m.level = m.lines/10 + 1
	}
}

func (m Model) View() string {
	if m.quitting {
		return ""
	}

	var b strings.Builder

	// Title
	title := lipgloss.NewStyle().Foreground(styles.Cyan).Bold(true).Render("  🧱 TETRIS")
	controls := styles.Dim.Render("WASD/Arrows • Space: drop • q: menu")
	b.WriteString(title + "  " + controls + "\n\n")

	// Build board with current piece overlay
	overlay := make(map[point]lipgloss.Color)
	for _, bl := range m.current.blocks {
		overlay[point{m.currentX + bl.x, m.currentY + bl.y}] = m.current.color
	}

	// Ghost piece (drop preview)
	ghostY := m.currentY
	for {
		valid := true
		for _, bl := range m.current.blocks {
			nx := m.currentX + bl.x
			ny := ghostY + 1 + bl.y
			if ny >= boardH || (ny >= 0 && m.board[ny][nx].filled) {
				valid = false
				break
			}
		}
		if !valid {
			break
		}
		ghostY++
	}
	ghost := make(map[point]bool)
	for _, bl := range m.current.blocks {
		ghost[point{m.currentX + bl.x, ghostY + bl.y}] = true
	}

	// Board rendering
	topBorder := lipgloss.NewStyle().Foreground(styles.DarkGray).Render("  ╭" + strings.Repeat("──", boardW) + "╮")
	b.WriteString(topBorder)

	// Side panel - next piece + stats
	nextLabel := lipgloss.NewStyle().Foreground(styles.Gray).Bold(true).Render("  NEXT:")
	b.WriteString(nextLabel + "\n")

	for y := 0; y < boardH; y++ {
		b.WriteString(lipgloss.NewStyle().Foreground(styles.DarkGray).Render("  │"))
		for x := 0; x < boardW; x++ {
			p := point{x, y}
			if c, ok := overlay[p]; ok {
				b.WriteString(lipgloss.NewStyle().Foreground(c).Render("██"))
			} else if ghost[p] {
				b.WriteString(lipgloss.NewStyle().Foreground(styles.DarkGray).Render("▒▒"))
			} else if m.board[y][x].filled {
				b.WriteString(lipgloss.NewStyle().Foreground(m.board[y][x].color).Render("██"))
			} else {
				b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("#1E1F29")).Render("··"))
			}
		}
		b.WriteString(lipgloss.NewStyle().Foreground(styles.DarkGray).Render("│"))

		// Side panel content
		switch y {
		case 1, 2, 3:
			// Render next piece preview
			row := y - 1
			b.WriteString("  ")
			for col := 0; col < 4; col++ {
				found := false
				for _, bl := range m.next.blocks {
					if bl.x == col && bl.y == row {
						b.WriteString(lipgloss.NewStyle().Foreground(m.next.color).Render("██"))
						found = true
						break
					}
				}
				if !found {
					b.WriteString("  ")
				}
			}
		case 5:
			b.WriteString(lipgloss.NewStyle().Foreground(styles.Yellow).Bold(true).Render(fmt.Sprintf("  Score: %d", m.score)))
		case 6:
			b.WriteString(lipgloss.NewStyle().Foreground(styles.Cyan).Render(fmt.Sprintf("  Lines: %d", m.lines)))
		case 7:
			b.WriteString(lipgloss.NewStyle().Foreground(styles.Purple).Render(fmt.Sprintf("  Level: %d", m.level)))
		}
		b.WriteString("\n")
	}

	botBorder := lipgloss.NewStyle().Foreground(styles.DarkGray).Render("  ╰" + strings.Repeat("──", boardW) + "╯")
	b.WriteString(botBorder + "\n")

	if m.gameOver {
		gameOverBox := lipgloss.NewStyle().
			Border(lipgloss.DoubleBorder()).
			BorderForeground(styles.Red).
			Foreground(styles.Red).
			Bold(true).
			Padding(1, 3).
			Render(fmt.Sprintf("💀 GAME OVER\n\nScore: %d • Lines: %d\n\nR to restart • Q to quit", m.score, m.lines))
		b.WriteString("\n" + lipgloss.PlaceHorizontal(m.width, lipgloss.Center, gameOverBox))
	}

	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, b.String())
}

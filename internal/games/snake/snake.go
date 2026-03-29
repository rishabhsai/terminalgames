package snake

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
	boardWidth  = 40
	boardHeight = 20
	tickRate    = 100 * time.Millisecond
)

type direction int

const (
	up direction = iota
	down
	left
	right
)

type point struct {
	x, y int
}

type tickMsg time.Time

type Model struct {
	snake     []point
	dir       direction
	nextDir   direction
	food      point
	score     int
	gameOver  bool
	width     int
	height    int
	quitting  bool
}

func New() tea.Model {
	m := Model{
		snake:   []point{{x: boardWidth / 2, y: boardHeight / 2}},
		dir:     right,
		nextDir: right,
		width:   80,
		height:  24,
	}
	m.spawnFood()
	return m
}

func (m *Model) spawnFood() {
	for {
		p := point{x: rand.Intn(boardWidth), y: rand.Intn(boardHeight)}
		onSnake := false
		for _, s := range m.snake {
			if s == p {
				onSnake = true
				break
			}
		}
		if !onSnake {
			m.food = p
			return
		}
	}
}

func tick() tea.Cmd {
	return tea.Tick(tickRate, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m Model) Init() tea.Cmd {
	return tick()
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case tea.KeyMsg:
		switch {
		case key.Matches(msg, key.NewBinding(key.WithKeys("up", "w"))):
			if m.dir != down {
				m.nextDir = up
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("down", "s"))):
			if m.dir != up {
				m.nextDir = down
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("left", "a"))):
			if m.dir != right {
				m.nextDir = left
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("right", "d"))):
			if m.dir != left {
				m.nextDir = right
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("r"))):
			if m.gameOver {
				n := New().(Model)
				n.width = m.width
				n.height = m.height
				return n, tick()
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("q", "esc"))):
			m.quitting = true
			return m, func() tea.Msg { return BackToMenuMsg{} }
		}

	case tickMsg:
		if m.gameOver {
			return m, nil
		}

		m.dir = m.nextDir
		head := m.snake[0]
		var newHead point

		switch m.dir {
		case up:
			newHead = point{head.x, head.y - 1}
		case down:
			newHead = point{head.x, head.y + 1}
		case left:
			newHead = point{head.x - 1, head.y}
		case right:
			newHead = point{head.x + 1, head.y}
		}

		// Wall collision
		if newHead.x < 0 || newHead.x >= boardWidth || newHead.y < 0 || newHead.y >= boardHeight {
			m.gameOver = true
			return m, nil
		}

		// Self collision
		for _, s := range m.snake {
			if s == newHead {
				m.gameOver = true
				return m, nil
			}
		}

		m.snake = append([]point{newHead}, m.snake...)

		// Eat food
		if newHead == m.food {
			m.score += 10
			m.spawnFood()
		} else {
			m.snake = m.snake[:len(m.snake)-1]
		}

		return m, tick()
	}
	return m, nil
}

type BackToMenuMsg struct{}

func (m Model) View() string {
	if m.quitting {
		return ""
	}

	var b strings.Builder

	// Title bar
	titleBar := lipgloss.NewStyle().
		Foreground(styles.Green).
		Bold(true).
		Render("  🐍 SNAKE")
	scoreStr := lipgloss.NewStyle().
		Foreground(styles.Yellow).
		Bold(true).
		Render(fmt.Sprintf("Score: %d", m.score))
	controls := styles.Dim.Render("WASD/Arrows • q: menu • r: restart")

	header := titleBar + "  " + scoreStr + "  " + controls
	b.WriteString(header + "\n\n")

	// Build the board
	snakeSet := make(map[point]int)
	for i, s := range m.snake {
		snakeSet[s] = i
	}

	topBorder := lipgloss.NewStyle().Foreground(styles.DarkGray).Render("  ╭" + strings.Repeat("──", boardWidth) + "╮")
	b.WriteString(topBorder + "\n")

	for y := 0; y < boardHeight; y++ {
		b.WriteString(lipgloss.NewStyle().Foreground(styles.DarkGray).Render("  │"))
		for x := 0; x < boardWidth; x++ {
			p := point{x, y}
			if idx, ok := snakeSet[p]; ok {
				if idx == 0 {
					// Head
					b.WriteString(lipgloss.NewStyle().Foreground(styles.Green).Bold(true).Render("██"))
				} else {
					// Body - gradient from bright to dim
					intensity := float64(idx) / float64(len(m.snake))
					if intensity < 0.5 {
						b.WriteString(lipgloss.NewStyle().Foreground(styles.Green).Render("▓▓"))
					} else {
						b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("#2D6B3F")).Render("░░"))
					}
				}
			} else if p == m.food {
				b.WriteString(lipgloss.NewStyle().Foreground(styles.Red).Bold(true).Render("●·"))
			} else {
				b.WriteString("  ")
			}
		}
		b.WriteString(lipgloss.NewStyle().Foreground(styles.DarkGray).Render("│") + "\n")
	}

	botBorder := lipgloss.NewStyle().Foreground(styles.DarkGray).Render("  ╰" + strings.Repeat("──", boardWidth) + "╯")
	b.WriteString(botBorder + "\n")

	if m.gameOver {
		gameOverBox := lipgloss.NewStyle().
			Border(lipgloss.DoubleBorder()).
			BorderForeground(styles.Red).
			Foreground(styles.Red).
			Bold(true).
			Padding(1, 3).
			Render(fmt.Sprintf("💀 GAME OVER 💀\n\nFinal Score: %d\n\nPress R to restart • Q to quit", m.score))
		b.WriteString("\n" + lipgloss.PlaceHorizontal(m.width, lipgloss.Center, gameOverBox))
	}

	content := b.String()
	return lipgloss.Place(m.width, m.height,
		lipgloss.Center, lipgloss.Center,
		content,
	)
}

package minesweeper

import (
	"fmt"
	"math/rand"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/rishabhsai/terminal-arcade/internal/styles"
)

const (
	gridW    = 16
	gridH    = 16
	numMines = 40
)

type cellState int

const (
	hidden cellState = iota
	revealed
	flagged
)

type cell struct {
	mine     bool
	state    cellState
	adjacent int
}

type BackToMenuMsg struct{}

type Model struct {
	grid     [gridH][gridW]cell
	cursorX  int
	cursorY  int
	gameOver bool
	won      bool
	started  bool
	width    int
	height   int
	quitting bool
}

func New() tea.Model {
	m := Model{
		cursorX: gridW / 2,
		cursorY: gridH / 2,
		width:   80,
		height:  24,
	}
	return m
}

func (m *Model) placeMines(safeX, safeY int) {
	placed := 0
	for placed < numMines {
		x := rand.Intn(gridW)
		y := rand.Intn(gridH)
		// Don't place on first click or adjacent
		if abs(x-safeX) <= 1 && abs(y-safeY) <= 1 {
			continue
		}
		if !m.grid[y][x].mine {
			m.grid[y][x].mine = true
			placed++
		}
	}
	// Calculate adjacency numbers
	for y := 0; y < gridH; y++ {
		for x := 0; x < gridW; x++ {
			if m.grid[y][x].mine {
				continue
			}
			count := 0
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					nx, ny := x+dx, y+dy
					if nx >= 0 && nx < gridW && ny >= 0 && ny < gridH && m.grid[ny][nx].mine {
						count++
					}
				}
			}
			m.grid[y][x].adjacent = count
		}
	}
}

func (m *Model) reveal(x, y int) {
	if x < 0 || x >= gridW || y < 0 || y >= gridH {
		return
	}
	if m.grid[y][x].state != hidden {
		return
	}
	m.grid[y][x].state = revealed

	if m.grid[y][x].mine {
		m.gameOver = true
		// Reveal all mines
		for yy := 0; yy < gridH; yy++ {
			for xx := 0; xx < gridW; xx++ {
				if m.grid[yy][xx].mine {
					m.grid[yy][xx].state = revealed
				}
			}
		}
		return
	}

	// Flood fill for zero-adjacent cells
	if m.grid[y][x].adjacent == 0 {
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				m.reveal(x+dx, y+dy)
			}
		}
	}
}

func (m *Model) checkWin() {
	for y := 0; y < gridH; y++ {
		for x := 0; x < gridW; x++ {
			if !m.grid[y][x].mine && m.grid[y][x].state != revealed {
				return
			}
		}
	}
	m.won = true
	m.gameOver = true
}

func (m Model) Init() tea.Cmd { return nil }

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case tea.KeyMsg:
		if m.gameOver {
			switch {
			case key.Matches(msg, key.NewBinding(key.WithKeys("r"))):
				n := New().(Model)
				n.width = m.width
				n.height = m.height
				return n, nil
			case key.Matches(msg, key.NewBinding(key.WithKeys("q", "esc"))):
				m.quitting = true
				return m, func() tea.Msg { return BackToMenuMsg{} }
			}
			return m, nil
		}

		switch {
		case key.Matches(msg, key.NewBinding(key.WithKeys("up", "w"))):
			if m.cursorY > 0 {
				m.cursorY--
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("down", "s"))):
			if m.cursorY < gridH-1 {
				m.cursorY++
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("left", "a"))):
			if m.cursorX > 0 {
				m.cursorX--
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("right", "d"))):
			if m.cursorX < gridW-1 {
				m.cursorX++
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("enter", " "))):
			if m.grid[m.cursorY][m.cursorX].state == flagged {
				break
			}
			if !m.started {
				m.placeMines(m.cursorX, m.cursorY)
				m.started = true
			}
			m.reveal(m.cursorX, m.cursorY)
			if !m.gameOver {
				m.checkWin()
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("f"))):
			c := &m.grid[m.cursorY][m.cursorX]
			if c.state == hidden {
				c.state = flagged
			} else if c.state == flagged {
				c.state = hidden
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("q", "esc"))):
			m.quitting = true
			return m, func() tea.Msg { return BackToMenuMsg{} }
		}
	}
	return m, nil
}

var numColors = map[int]lipgloss.Color{
	1: lipgloss.Color("#8BE9FD"),
	2: lipgloss.Color("#50FA7B"),
	3: lipgloss.Color("#FF5555"),
	4: lipgloss.Color("#BD93F9"),
	5: lipgloss.Color("#FFB86C"),
	6: lipgloss.Color("#FF79C6"),
	7: lipgloss.Color("#F1FA8C"),
	8: lipgloss.Color("#F8F8F2"),
}

func (m Model) View() string {
	if m.quitting {
		return ""
	}

	var b strings.Builder

	// Count flags and mines
	flags := 0
	for y := 0; y < gridH; y++ {
		for x := 0; x < gridW; x++ {
			if m.grid[y][x].state == flagged {
				flags++
			}
		}
	}

	title := lipgloss.NewStyle().Foreground(styles.Orange).Bold(true).Render("  💣 MINESWEEPER")
	mineCount := lipgloss.NewStyle().Foreground(styles.Yellow).Bold(true).Render(fmt.Sprintf("Mines: %d/%d", flags, numMines))
	controls := styles.Dim.Render("WASD/Arrows • Enter: reveal • F: flag • q: menu")
	b.WriteString(title + "  " + mineCount + "  " + controls + "\n\n")

	topBorder := lipgloss.NewStyle().Foreground(styles.DarkGray).Render("  ╭" + strings.Repeat("───", gridW) + "╮")
	b.WriteString(topBorder + "\n")

	for y := 0; y < gridH; y++ {
		b.WriteString(lipgloss.NewStyle().Foreground(styles.DarkGray).Render("  │"))
		for x := 0; x < gridW; x++ {
			c := m.grid[y][x]
			isCursor := x == m.cursorX && y == m.cursorY

			var cellStr string
			switch c.state {
			case hidden:
				if isCursor {
					cellStr = lipgloss.NewStyle().Background(styles.DarkGray).Foreground(styles.White).Render(" ▪ ")
				} else {
					cellStr = lipgloss.NewStyle().Foreground(lipgloss.Color("#3B3D50")).Render(" ▪ ")
				}
			case flagged:
				if isCursor {
					cellStr = lipgloss.NewStyle().Background(styles.DarkGray).Foreground(styles.Red).Bold(true).Render(" ⚑ ")
				} else {
					cellStr = lipgloss.NewStyle().Foreground(styles.Red).Bold(true).Render(" ⚑ ")
				}
			case revealed:
				if c.mine {
					cellStr = lipgloss.NewStyle().Foreground(styles.Red).Bold(true).Render(" ✹ ")
				} else if c.adjacent == 0 {
					if isCursor {
						cellStr = lipgloss.NewStyle().Background(styles.DarkGray).Render("   ")
					} else {
						cellStr = "   "
					}
				} else {
					color := numColors[c.adjacent]
					if isCursor {
						cellStr = lipgloss.NewStyle().Background(styles.DarkGray).Foreground(color).Bold(true).Render(fmt.Sprintf(" %d ", c.adjacent))
					} else {
						cellStr = lipgloss.NewStyle().Foreground(color).Bold(true).Render(fmt.Sprintf(" %d ", c.adjacent))
					}
				}
			}
			b.WriteString(cellStr)
		}
		b.WriteString(lipgloss.NewStyle().Foreground(styles.DarkGray).Render("│") + "\n")
	}

	botBorder := lipgloss.NewStyle().Foreground(styles.DarkGray).Render("  ╰" + strings.Repeat("───", gridW) + "╯")
	b.WriteString(botBorder + "\n")

	if m.gameOver {
		var msg string
		if m.won {
			msg = lipgloss.NewStyle().
				Border(lipgloss.DoubleBorder()).
				BorderForeground(styles.Green).
				Foreground(styles.Green).
				Bold(true).
				Padding(1, 3).
				Render("🎉 YOU WIN!\n\nR to restart • Q to quit")
		} else {
			msg = lipgloss.NewStyle().
				Border(lipgloss.DoubleBorder()).
				BorderForeground(styles.Red).
				Foreground(styles.Red).
				Bold(true).
				Padding(1, 3).
				Render("💥 BOOM!\n\nR to restart • Q to quit")
		}
		b.WriteString("\n" + lipgloss.PlaceHorizontal(m.width, lipgloss.Center, msg))
	}

	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, b.String())
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

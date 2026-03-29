package snakearena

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
	arenaW   = 40
	arenaH   = 20
	tickRate = 120 * time.Millisecond
	numBots  = 3
)

type direction int

const (
	up direction = iota
	down
	left
	right
)

type point struct{ x, y int }

type snake struct {
	body    []point
	dir     direction
	alive   bool
	color   lipgloss.Color
	name    string
	score   int
}

type BackToMenuMsg struct{}
type tickMsg time.Time

type Model struct {
	player   snake
	bots     []snake
	food     []point
	width    int
	height   int
	gameOver bool
	quitting bool
}

var botColors = []lipgloss.Color{
	lipgloss.Color("#FF5555"),
	lipgloss.Color("#FFB86C"),
	lipgloss.Color("#BD93F9"),
}

var botNames = []string{"🔴 Red", "🟠 Orange", "🟣 Purple"}

func New() tea.Model {
	m := Model{
		player: snake{
			body:  []point{{arenaW / 2, arenaH / 2}},
			dir:   right,
			alive: true,
			color: lipgloss.Color("#50FA7B"),
			name:  "🟢 You",
		},
		width:  80,
		height: 24,
	}

	// Spawn bots in corners
	corners := []point{{3, 3}, {arenaW - 4, 3}, {3, arenaH - 4}}
	for i := 0; i < numBots; i++ {
		m.bots = append(m.bots, snake{
			body:  []point{corners[i]},
			dir:   direction(rand.Intn(4)),
			alive: true,
			color: botColors[i],
			name:  botNames[i],
		})
	}

	// Spawn initial food
	for i := 0; i < 5; i++ {
		m.spawnFood()
	}

	return m
}

func (m *Model) spawnFood() {
	for attempt := 0; attempt < 100; attempt++ {
		p := point{rand.Intn(arenaW), rand.Intn(arenaH)}
		if !m.isOccupied(p) {
			m.food = append(m.food, p)
			return
		}
	}
}

func (m *Model) isOccupied(p point) bool {
	for _, s := range m.player.body {
		if s == p {
			return true
		}
	}
	for _, bot := range m.bots {
		for _, s := range bot.body {
			if s == p {
				return true
			}
		}
	}
	for _, f := range m.food {
		if f == p {
			return true
		}
	}
	return false
}

func tick() tea.Cmd {
	return tea.Tick(tickRate, func(t time.Time) tea.Msg { return tickMsg(t) })
}

func (m Model) Init() tea.Cmd { return tick() }

func moveHead(head point, dir direction) point {
	switch dir {
	case up:
		return point{head.x, head.y - 1}
	case down:
		return point{head.x, head.y + 1}
	case left:
		return point{head.x - 1, head.y}
	case right:
		return point{head.x + 1, head.y}
	}
	return head
}

func (m *Model) moveSnake(s *snake) {
	if !s.alive || len(s.body) == 0 {
		return
	}

	head := s.body[0]
	newHead := moveHead(head, s.dir)

	// Wrap around
	if newHead.x < 0 {
		newHead.x = arenaW - 1
	}
	if newHead.x >= arenaW {
		newHead.x = 0
	}
	if newHead.y < 0 {
		newHead.y = arenaH - 1
	}
	if newHead.y >= arenaH {
		newHead.y = 0
	}

	// Check collision with all snakes
	if m.collides(newHead, s) {
		s.alive = false
		return
	}

	s.body = append([]point{newHead}, s.body...)

	// Check food
	ate := false
	for i, f := range m.food {
		if f == newHead {
			m.food = append(m.food[:i], m.food[i+1:]...)
			s.score += 10
			ate = true
			m.spawnFood()
			break
		}
	}
	if !ate {
		s.body = s.body[:len(s.body)-1]
	}
}

func (m *Model) collides(p point, self *snake) bool {
	// Self collision (skip head)
	for i := 1; i < len(self.body); i++ {
		if self.body[i] == p {
			return true
		}
	}
	// Player collision
	if self != &m.player {
		for _, s := range m.player.body {
			if s == p {
				return true
			}
		}
	}
	// Bot collision
	for i := range m.bots {
		if &m.bots[i] == self {
			continue
		}
		for _, s := range m.bots[i].body {
			if s == p {
				return true
			}
		}
	}
	return false
}

func (m *Model) updateBotAI(bot *snake) {
	if !bot.alive || len(bot.body) == 0 {
		return
	}

	head := bot.body[0]

	// Find nearest food
	var nearest point
	bestDist := 9999
	for _, f := range m.food {
		d := abs(f.x-head.x) + abs(f.y-head.y)
		if d < bestDist {
			bestDist = d
			nearest = f
		}
	}

	// Try to move toward food
	possible := []direction{}
	if nearest.x < head.x {
		possible = append(possible, left)
	} else if nearest.x > head.x {
		possible = append(possible, right)
	}
	if nearest.y < head.y {
		possible = append(possible, up)
	} else if nearest.y > head.y {
		possible = append(possible, down)
	}

	// Filter out directions that would cause collision
	var safe []direction
	for _, d := range possible {
		nh := moveHead(head, d)
		// Wrap
		if nh.x < 0 {
			nh.x = arenaW - 1
		}
		if nh.x >= arenaW {
			nh.x = 0
		}
		if nh.y < 0 {
			nh.y = arenaH - 1
		}
		if nh.y >= arenaH {
			nh.y = 0
		}
		if !m.collides(nh, bot) {
			safe = append(safe, d)
		}
	}

	if len(safe) > 0 {
		bot.dir = safe[rand.Intn(len(safe))]
	} else {
		// Try any safe direction
		allDirs := []direction{up, down, left, right}
		for _, d := range allDirs {
			nh := moveHead(head, d)
			if nh.x < 0 {
				nh.x = arenaW - 1
			}
			if nh.x >= arenaW {
				nh.x = 0
			}
			if nh.y < 0 {
				nh.y = arenaH - 1
			}
			if nh.y >= arenaH {
				nh.y = 0
			}
			if !m.collides(nh, bot) {
				bot.dir = d
				return
			}
		}
	}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case tea.KeyMsg:
		switch {
		case key.Matches(msg, key.NewBinding(key.WithKeys("up", "w"))):
			if m.player.dir != down {
				m.player.dir = up
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("down", "s"))):
			if m.player.dir != up {
				m.player.dir = down
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("left", "a"))):
			if m.player.dir != right {
				m.player.dir = left
			}
		case key.Matches(msg, key.NewBinding(key.WithKeys("right", "d"))):
			if m.player.dir != left {
				m.player.dir = right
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

		// Update bot AI
		for i := range m.bots {
			m.updateBotAI(&m.bots[i])
		}

		// Move all snakes
		m.moveSnake(&m.player)
		for i := range m.bots {
			m.moveSnake(&m.bots[i])
		}

		// Check if game over (player dead or last alive)
		if !m.player.alive {
			m.gameOver = true
		}
		aliveCount := 0
		if m.player.alive {
			aliveCount++
		}
		for _, bot := range m.bots {
			if bot.alive {
				aliveCount++
			}
		}
		if aliveCount <= 1 {
			m.gameOver = true
		}

		return m, tick()
	}
	return m, nil
}

func (m Model) View() string {
	if m.quitting {
		return ""
	}

	var b strings.Builder

	title := lipgloss.NewStyle().Foreground(styles.Cyan).Bold(true).Render("  🐍 SNAKE ARENA")
	b.WriteString(title + "  " + styles.Dim.Render("WASD/Arrows • q: menu • r: restart") + "\n\n")

	// Scoreboard
	allSnakes := append([]snake{m.player}, m.bots...)
	for _, s := range allSnakes {
		status := "●"
		if !s.alive {
			status = "✗"
		}
		nameStyle := lipgloss.NewStyle().Foreground(s.color)
		if !s.alive {
			nameStyle = nameStyle.Strikethrough(true)
		}
		b.WriteString("  " + nameStyle.Render(status+" "+s.name) +
			lipgloss.NewStyle().Foreground(styles.Gray).Render(fmt.Sprintf(" %d", s.score)) + "  ")
	}
	b.WriteString("\n\n")

	// Build occupancy maps
	type cellInfo struct {
		color lipgloss.Color
		isHead bool
	}
	cells := make(map[point]cellInfo)

	for i, s := range allSnakes {
		if !s.alive {
			continue
		}
		for j, p := range s.body {
			cells[p] = cellInfo{color: s.color, isHead: j == 0}
			_ = i
		}
	}

	foodSet := make(map[point]bool)
	for _, f := range m.food {
		foodSet[f] = true
	}

	// Board
	topBorder := lipgloss.NewStyle().Foreground(styles.DarkGray).Render("  ╭" + strings.Repeat("──", arenaW) + "╮")
	b.WriteString(topBorder + "\n")

	for y := 0; y < arenaH; y++ {
		b.WriteString(lipgloss.NewStyle().Foreground(styles.DarkGray).Render("  │"))
		for x := 0; x < arenaW; x++ {
			p := point{x, y}
			if ci, ok := cells[p]; ok {
				if ci.isHead {
					b.WriteString(lipgloss.NewStyle().Foreground(ci.color).Bold(true).Render("██"))
				} else {
					b.WriteString(lipgloss.NewStyle().Foreground(ci.color).Render("▓▓"))
				}
			} else if foodSet[p] {
				b.WriteString(lipgloss.NewStyle().Foreground(styles.Yellow).Render("••"))
			} else {
				b.WriteString("  ")
			}
		}
		b.WriteString(lipgloss.NewStyle().Foreground(styles.DarkGray).Render("│") + "\n")
	}

	botBorder := lipgloss.NewStyle().Foreground(styles.DarkGray).Render("  ╰" + strings.Repeat("──", arenaW) + "╯")
	b.WriteString(botBorder + "\n")

	if m.gameOver {
		var result string
		if m.player.alive {
			result = lipgloss.NewStyle().
				Border(lipgloss.DoubleBorder()).
				BorderForeground(styles.Green).
				Foreground(styles.Green).
				Bold(true).
				Padding(1, 3).
				Render(fmt.Sprintf("🏆 YOU WIN!\n\nScore: %d\n\nR restart • Q quit", m.player.score))
		} else {
			result = lipgloss.NewStyle().
				Border(lipgloss.DoubleBorder()).
				BorderForeground(styles.Red).
				Foreground(styles.Red).
				Bold(true).
				Padding(1, 3).
				Render(fmt.Sprintf("💀 ELIMINATED\n\nScore: %d\n\nR restart • Q quit", m.player.score))
		}
		b.WriteString("\n" + lipgloss.PlaceHorizontal(m.width, lipgloss.Center, result))
	}

	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, b.String())
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

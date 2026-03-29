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
	arenaW   = 60
	arenaH   = 30
	tickRate = 100 * time.Millisecond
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
	body  []point
	dir   direction
	alive bool
	color lipgloss.Color
	name  string
	score int
}

type BackToMenuMsg struct{}
type tickMsg time.Time

type Model struct {
	player   snake
	bots     []snake
	food     []point
	drops    []drop // points dropped by dead bots
	width    int
	height   int
	gameOver bool
	quitting bool
}

type drop struct {
	pos   point
	value int
}

var botColors = []lipgloss.Color{
	lipgloss.Color("#FF5555"),
	lipgloss.Color("#FFB86C"),
	lipgloss.Color("#BD93F9"),
}

var botNames = []string{"Gemini Bot 1", "Gemini Bot 2", "Gemini Bot 3"}

func New() tea.Model {
	m := Model{
		player: snake{
			body:  []point{{arenaW / 2, arenaH / 2}},
			dir:   right,
			alive: true,
			color: lipgloss.Color("#50FA7B"),
			name:  "You",
		},
		width:  120,
		height: 40,
	}

	corners := []point{{5, 5}, {arenaW - 6, 5}, {5, arenaH - 6}}
	for i := 0; i < numBots; i++ {
		m.bots = append(m.bots, snake{
			body:  []point{corners[i]},
			dir:   direction(rand.Intn(4)),
			alive: true,
			color: botColors[i],
			name:  botNames[i],
		})
	}

	for i := 0; i < 8; i++ {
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

func opposite(d direction) direction {
	switch d {
	case up:
		return down
	case down:
		return up
	case left:
		return right
	case right:
		return left
	}
	return d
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

	if m.collides(newHead, s) {
		s.alive = false
		// Drop points as collectibles
		if s.score > 0 {
			dropValue := s.score / max(len(s.body), 1)
			if dropValue < 5 {
				dropValue = 5
			}
			for _, seg := range s.body {
				if rand.Float64() < 0.4 {
					m.drops = append(m.drops, drop{pos: seg, value: dropValue})
				}
			}
		}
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

	// Check drops
	for i, d := range m.drops {
		if d.pos == newHead {
			s.score += d.value
			m.drops = append(m.drops[:i], m.drops[i+1:]...)
			ate = true // keep the segment as a bonus
			break
		}
	}

	if !ate {
		s.body = s.body[:len(s.body)-1]
	}
}

func (m *Model) collides(p point, self *snake) bool {
	for i := 1; i < len(self.body); i++ {
		if self.body[i] == p {
			return true
		}
	}
	if self != &m.player && m.player.alive {
		for _, s := range m.player.body {
			if s == p {
				return true
			}
		}
	}
	for i := range m.bots {
		if &m.bots[i] == self || !m.bots[i].alive {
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

	// Bots make mistakes — 25% chance of random move
	if rand.Float64() < 0.25 {
		allDirs := []direction{up, down, left, right}
		// Shuffle and pick a safe random one (no 180 turns)
		rand.Shuffle(len(allDirs), func(i, j int) { allDirs[i], allDirs[j] = allDirs[j], allDirs[i] })
		for _, d := range allDirs {
			if d == opposite(bot.dir) {
				continue
			}
			nh := wrapHead(moveHead(bot.body[0], d))
			if !m.collides(nh, bot) {
				bot.dir = d
				return
			}
		}
		return
	}

	head := bot.body[0]

	// Find nearest food or drop
	var nearest point
	bestDist := 9999
	for _, f := range m.food {
		d := abs(f.x-head.x) + abs(f.y-head.y)
		if d < bestDist {
			bestDist = d
			nearest = f
		}
	}
	for _, dr := range m.drops {
		d := abs(dr.pos.x-head.x) + abs(dr.pos.y-head.y)
		if d < bestDist {
			bestDist = d
			nearest = dr.pos
		}
	}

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

	// Filter out 180-degree turns and collisions
	var safe []direction
	for _, d := range possible {
		if d == opposite(bot.dir) {
			continue
		}
		nh := wrapHead(moveHead(head, d))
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
			if d == opposite(bot.dir) {
				continue
			}
			nh := wrapHead(moveHead(head, d))
			if !m.collides(nh, bot) {
				bot.dir = d
				return
			}
		}
	}
}

func wrapHead(p point) point {
	if p.x < 0 {
		p.x = arenaW - 1
	}
	if p.x >= arenaW {
		p.x = 0
	}
	if p.y < 0 {
		p.y = arenaH - 1
	}
	if p.y >= arenaH {
		p.y = 0
	}
	return p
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

		for i := range m.bots {
			m.updateBotAI(&m.bots[i])
		}

		m.moveSnake(&m.player)
		for i := range m.bots {
			m.moveSnake(&m.bots[i])
		}

		if !m.player.alive {
			m.gameOver = true
		}

		// Also end if player is last alive
		aliveCount := 0
		if m.player.alive {
			aliveCount++
		}
		for _, bot := range m.bots {
			if bot.alive {
				aliveCount++
			}
		}
		if aliveCount <= 1 && m.player.alive {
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

	title := lipgloss.NewStyle().Foreground(styles.Cyan).Bold(true).Render("  ⚔️  SNAKE ARENA")
	b.WriteString(title + "  " + styles.Dim.Render("WASD/Arrows • q: menu • r: restart") + "\n\n")

	// Scoreboard
	allSnakes := append([]snake{m.player}, m.bots...)
	for _, s := range allSnakes {
		status := "●"
		nameStyle := lipgloss.NewStyle().Foreground(s.color).Bold(true)
		if !s.alive {
			status = "✗"
			nameStyle = nameStyle.Strikethrough(true).Bold(false)
		}
		b.WriteString("  " + nameStyle.Render(status+" "+s.name) +
			lipgloss.NewStyle().Foreground(styles.Gray).Render(fmt.Sprintf(" %d", s.score)) + "  ")
	}
	b.WriteString("\n\n")

	// Build occupancy maps
	type cellInfo struct {
		color  lipgloss.Color
		isHead bool
	}
	cells := make(map[point]cellInfo)

	for _, s := range allSnakes {
		if !s.alive {
			continue
		}
		for j, p := range s.body {
			cells[p] = cellInfo{color: s.color, isHead: j == 0}
		}
	}

	foodSet := make(map[point]bool)
	for _, f := range m.food {
		foodSet[f] = true
	}

	dropSet := make(map[point]int)
	for _, d := range m.drops {
		dropSet[d.pos] = d.value
	}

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
					b.WriteString(lipgloss.NewStyle().Foreground(ci.color).Render("██"))
				}
			} else if foodSet[p] {
				b.WriteString(lipgloss.NewStyle().Foreground(styles.Yellow).Render("••"))
			} else if _, ok := dropSet[p]; ok {
				b.WriteString(lipgloss.NewStyle().Foreground(styles.Pink).Bold(true).Render("◆◆"))
			} else {
				b.WriteString("  ")
			}
		}
		b.WriteString(lipgloss.NewStyle().Foreground(styles.DarkGray).Render("│") + "\n")
	}

	botBorder := lipgloss.NewStyle().Foreground(styles.DarkGray).Render("  ╰" + strings.Repeat("──", arenaW) + "╯")
	b.WriteString(botBorder + "\n")

	// Legend
	b.WriteString("  " +
		lipgloss.NewStyle().Foreground(styles.Yellow).Render("•• food") + "  " +
		lipgloss.NewStyle().Foreground(styles.Pink).Render("◆◆ dropped points") + "\n")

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

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

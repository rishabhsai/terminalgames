package menu

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/rishabhsai/terminal-arcade/internal/styles"
)

// ── Game Entry ──────────────────────────────────────────────────────────────

type Category int

const (
	Solo Category = iota
	Gemini
	Multiplayer
)

type Game struct {
	Name        string
	Description string
	Category    Category
	Icon        string
	NewModel    func() tea.Model
}

// ── Menu Model ──────────────────────────────────────────────────────────────

type Model struct {
	games    []Game
	cursor   int
	width    int
	height   int
	quitting bool
}

type GameSelectedMsg struct {
	Game Game
}

func New(games []Game) Model {
	return Model{
		games:  games,
		cursor: 0,
		width:  80,
		height: 24,
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case tea.KeyMsg:
		switch {
		case key.Matches(msg, keys.Up):
			if m.cursor > 0 {
				m.cursor--
			}
		case key.Matches(msg, keys.Down):
			if m.cursor < len(m.games)-1 {
				m.cursor++
			}
		case key.Matches(msg, keys.Enter):
			return m, func() tea.Msg {
				return GameSelectedMsg{Game: m.games[m.cursor]}
			}
		case key.Matches(msg, keys.Quit):
			m.quitting = true
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m Model) View() string {
	if m.quitting {
		return styles.Dim.Render("\n  👋 Thanks for playing! See you next time.\n\n")
	}

	var b strings.Builder

	// Banner
	banner := lipgloss.NewStyle().
		Foreground(styles.Pink).
		Bold(true).
		Render(styles.Banner)
	b.WriteString(banner)
	b.WriteString("\n")

	// Subtitle
	sub := lipgloss.NewStyle().
		Foreground(styles.Gray).
		Italic(true).
		Render("  ssh into fun • use ↑↓ to navigate • enter to play • q to quit")
	b.WriteString(sub)
	b.WriteString("\n\n")

	// Group games by category
	categories := []struct {
		cat   Category
		label string
		tag   string
		color lipgloss.Color
	}{
		{Solo, "SOLO", styles.SoloTag, styles.SoloColor},
		{Gemini, "VS GEMINI", styles.GeminiTag, styles.GeminiColor},
		{Multiplayer, "MULTIPLAYER", styles.MultiplayerTag, styles.MultiplayerColor},
	}

	globalIdx := 0
	for _, cat := range categories {
		// Collect games in this category
		var catGames []int
		for i, g := range m.games {
			if g.Category == cat.cat {
				catGames = append(catGames, i)
			}
		}
		if len(catGames) == 0 {
			continue
		}

		// Category header
		b.WriteString("  " + cat.tag + "\n")

		divider := lipgloss.NewStyle().
			Foreground(cat.color).
			Render("  " + strings.Repeat("─", 50))
		b.WriteString(divider + "\n")

		// Games
		for _, idx := range catGames {
			g := m.games[idx]
			selected := idx == m.cursor

			icon := g.Icon
			name := g.Name
			desc := g.Description

			if selected {
				pointer := lipgloss.NewStyle().
					Foreground(cat.color).
					Bold(true).
					Render("  ▸ ")
				nameStr := lipgloss.NewStyle().
					Foreground(styles.White).
					Bold(true).
					Render(icon + " " + name)
				descStr := lipgloss.NewStyle().
					Foreground(styles.Gray).
					Render(" — " + desc)

				// Selection highlight bar
				line := pointer + nameStr + descStr
				b.WriteString(line + "\n")
			} else {
				pointer := styles.Dim.Render("    ")
				nameStr := lipgloss.NewStyle().
					Foreground(styles.DarkGray).
					Render(icon + " " + name)
				descStr := lipgloss.NewStyle().
					Foreground(styles.DarkGray).
					Render(" — " + desc)

				b.WriteString(pointer + nameStr + descStr + "\n")
			}
			globalIdx++
		}
		b.WriteString("\n")
	}

	// Footer
	footer := lipgloss.NewStyle().
		Foreground(styles.DarkGray).
		Render(fmt.Sprintf("  %d games available • built for HackPSU 2025", len(m.games)))
	b.WriteString(footer + "\n")

	// Center the whole thing
	content := b.String()
	return lipgloss.Place(m.width, m.height,
		lipgloss.Center, lipgloss.Center,
		content,
	)
}

// ── Key Bindings ────────────────────────────────────────────────────────────

type keyMap struct {
	Up    key.Binding
	Down  key.Binding
	Enter key.Binding
	Quit  key.Binding
}

var keys = keyMap{
	Up: key.NewBinding(
		key.WithKeys("up", "k"),
		key.WithHelp("↑/k", "up"),
	),
	Down: key.NewBinding(
		key.WithKeys("down", "j"),
		key.WithHelp("↓/j", "down"),
	),
	Enter: key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("enter", "select"),
	),
	Quit: key.NewBinding(
		key.WithKeys("q", "ctrl+c"),
		key.WithHelp("q", "quit"),
	),
}

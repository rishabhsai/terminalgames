package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/ssh"
	"github.com/charmbracelet/wish"
	"github.com/charmbracelet/wish/activeterm"
	"github.com/charmbracelet/wish/bubbletea"
	"github.com/rishabhsai/terminal-arcade/internal/gemini"
	"github.com/rishabhsai/terminal-arcade/internal/games/blackjack"
	"github.com/rishabhsai/terminal-arcade/internal/games/connect4"
	"github.com/rishabhsai/terminal-arcade/internal/games/minesweeper"
	"github.com/rishabhsai/terminal-arcade/internal/games/snake"
	"github.com/rishabhsai/terminal-arcade/internal/games/snakearena"
	"github.com/rishabhsai/terminal-arcade/internal/games/tetris"
	"github.com/rishabhsai/terminal-arcade/internal/games/tictactoe"
	"github.com/rishabhsai/terminal-arcade/internal/games/trivia"
	"github.com/rishabhsai/terminal-arcade/internal/games/twentyq"
	"github.com/rishabhsai/terminal-arcade/internal/menu"
	"github.com/rishabhsai/terminal-arcade/internal/styles"
)

var geminiClient *gemini.Client

func main() {
	// Initialize Gemini
	var err error
	geminiClient, err = gemini.New()
	if err != nil {
		log.Printf("⚠ Gemini not available: %v (AI games will be disabled)", err)
	}

	host := getEnv("HOST", "0.0.0.0")
	port := getEnv("PORT", "2222")

	s, err := wish.NewServer(
		wish.WithAddress(net.JoinHostPort(host, port)),
		wish.WithHostKeyPath(".ssh/id_ed25519"),
		wish.WithMiddleware(
			bubbletea.Middleware(teaHandler),
			activeterm.Middleware(),
		),
	)
	if err != nil {
		log.Fatalf("Could not start server: %v", err)
	}

	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	log.Printf("Starting Terminal Arcade on %s:%s", host, port)
	log.Printf("Connect with: ssh -p %s localhost", port)
	if geminiClient != nil {
		log.Printf("✦ Gemini AI: enabled")
	} else {
		log.Printf("⚠ Gemini AI: disabled (set GEMINI_API_KEY)")
	}

	go func() {
		if err = s.ListenAndServe(); err != nil && !errors.Is(err, ssh.ErrServerClosed) {
			log.Fatalf("Server error: %v", err)
		}
	}()

	<-done
	log.Println("Shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := s.Shutdown(ctx); err != nil {
		log.Fatalf("Shutdown error: %v", err)
	}
}

func teaHandler(s ssh.Session) (tea.Model, []tea.ProgramOption) {
	renderer := bubbletea.MakeRenderer(s)
	_ = renderer

	app := newApp()
	return app, []tea.ProgramOption{tea.WithAltScreen()}
}

// ── App Model (wraps menu + games) ─────────────────────────────────────────

type appState int

const (
	stateMenu appState = iota
	stateGame
)

type appModel struct {
	menu    menu.Model
	game    tea.Model
	state   appState
	width   int
	height  int
}

func newApp() appModel {
	games := buildGameList()
	return appModel{
		menu:  menu.New(games),
		state: stateMenu,
	}
}

func buildGameList() []menu.Game {
	games := []menu.Game{
		// Solo
		{
			Name: "Snake", Description: "Classic snake, eat and grow",
			Category: menu.Solo, Icon: "🐍",
			NewModel: func() tea.Model { return snake.New() },
		},
		{
			Name: "Tetris", Description: "Falling blocks, clear lines",
			Category: menu.Solo, Icon: "🧱",
			NewModel: func() tea.Model { return tetris.New() },
		},
		{
			Name: "Minesweeper", Description: "Find the mines, don't explode",
			Category: menu.Solo, Icon: "💣",
			NewModel: func() tea.Model { return minesweeper.New() },
		},
	}

	// Gemini games (only if API key is set)
	if geminiClient != nil {
		games = append(games,
			menu.Game{
				Name: "Trivia", Description: "Gemini quizzes you on everything",
				Category: menu.Gemini, Icon: "🧠",
				NewModel: func() tea.Model { return trivia.New(geminiClient) },
			},
			menu.Game{
				Name: "20 Questions", Description: "Guess what Gemini is thinking",
				Category: menu.Gemini, Icon: "🔮",
				NewModel: func() tea.Model { return twentyq.New(geminiClient) },
			},
			menu.Game{
				Name: "Blackjack", Description: "Cards with a sassy AI dealer",
				Category: menu.Gemini, Icon: "🃏",
				NewModel: func() tea.Model { return blackjack.New(geminiClient) },
			},
			menu.Game{
				Name: "Connect 4", Description: "Drop pieces, outsmart Gemini",
				Category: menu.Gemini, Icon: "🔴",
				NewModel: func() tea.Model { return connect4.New(geminiClient) },
			},
		)
	}

	// Multiplayer
	games = append(games,
		menu.Game{
			Name: "Snake Arena", Description: "Battle royale with AI bots",
			Category: menu.Multiplayer, Icon: "⚔️",
			NewModel: func() tea.Model { return snakearena.New() },
		},
		menu.Game{
			Name: "Tic-Tac-Toe", Description: "Classic X vs O, minimax bot",
			Category: menu.Multiplayer, Icon: "❌",
			NewModel: func() tea.Model { return tictactoe.New() },
		},
	)

	return games
}

func (m appModel) Init() tea.Cmd {
	return m.menu.Init()
}

func (m appModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	}

	switch m.state {
	case stateMenu:
		switch msg := msg.(type) {
		case menu.GameSelectedMsg:
			m.game = msg.Game.NewModel()
			m.state = stateGame
			return m, m.game.Init()
		}
		var cmd tea.Cmd
		newMenu, cmd := m.menu.Update(msg)
		m.menu = newMenu.(menu.Model)
		return m, cmd

	case stateGame:
		// Check for back-to-menu messages from any game
		switch msg.(type) {
		case snake.BackToMenuMsg,
			tetris.BackToMenuMsg,
			minesweeper.BackToMenuMsg,
			trivia.BackToMenuMsg,
			twentyq.BackToMenuMsg,
			blackjack.BackToMenuMsg,
			connect4.BackToMenuMsg,
			snakearena.BackToMenuMsg,
			tictactoe.BackToMenuMsg:
			m.state = stateMenu
			m.game = nil
			return m, nil
		}

		var cmd tea.Cmd
		m.game, cmd = m.game.Update(msg)
		return m, cmd
	}

	return m, nil
}

func (m appModel) View() string {
	switch m.state {
	case stateMenu:
		return m.menu.View()
	case stateGame:
		if m.game != nil {
			return m.game.View()
		}
	}
	return ""
}

// ── Helpers ─────────────────────────────────────────────────────────────────

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// Suppress unused import warnings
var _ = lipgloss.NewStyle
var _ = fmt.Sprintf
var _ = styles.Purple

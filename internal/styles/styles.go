package styles

import "github.com/charmbracelet/lipgloss"

// ── Color Palette ───────────────────────────────────────────────────────────
var (
	Purple    = lipgloss.Color("#BD93F9")
	Pink      = lipgloss.Color("#FF79C6")
	Cyan      = lipgloss.Color("#8BE9FD")
	Green     = lipgloss.Color("#50FA7B")
	Orange    = lipgloss.Color("#FFB86C")
	Red       = lipgloss.Color("#FF5555")
	Yellow    = lipgloss.Color("#F1FA8C")
	White     = lipgloss.Color("#F8F8F2")
	Gray      = lipgloss.Color("#6272A4")
	DarkGray  = lipgloss.Color("#44475A")
	BgDark    = lipgloss.Color("#282A36")
	BgDarker  = lipgloss.Color("#1E1F29")
)

// ── Category Colors ─────────────────────────────────────────────────────────
var (
	SoloColor        = Green
	GeminiColor      = Purple
	MultiplayerColor = Cyan
)

// ── Category Labels ─────────────────────────────────────────────────────────
var (
	SoloTag = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#282A36")).
		Background(SoloColor).
		Padding(0, 1).
		Render(" 🎮 SOLO ")

	GeminiTag = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#282A36")).
		Background(GeminiColor).
		Padding(0, 1).
		Render(" 🤖 VS GEMINI ")

	MultiplayerTag = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#282A36")).
		Background(MultiplayerColor).
		Padding(0, 1).
		Render(" 👥 MULTIPLAYER ")
)

// ── Common Styles ───────────────────────────────────────────────────────────
var (
	Title = lipgloss.NewStyle().
		Bold(true).
		Foreground(Pink).
		MarginBottom(1)

	Subtitle = lipgloss.NewStyle().
		Foreground(Gray).
		Italic(true)

	Highlight = lipgloss.NewStyle().
		Bold(true).
		Foreground(Yellow)

	Dim = lipgloss.NewStyle().
		Foreground(Gray)

	Success = lipgloss.NewStyle().
		Bold(true).
		Foreground(Green)

	Error = lipgloss.NewStyle().
		Bold(true).
		Foreground(Red)

	Border = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(DarkGray).
		Padding(1, 2)

	ActiveBorder = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(Purple).
		Padding(1, 2)

	GameBox = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(DarkGray).
		Padding(1, 3).
		MarginBottom(1)
)

// ── Banner ──────────────────────────────────────────────────────────────────
const Banner = `
 ████████╗███████╗██████╗ ███╗   ███╗██╗███╗   ██╗ █████╗ ██╗
 ╚══██╔══╝██╔════╝██╔══██╗████╗ ████║██║████╗  ██║██╔══██╗██║
    ██║   █████╗  ██████╔╝██╔████╔██║██║██╔██╗ ██║███████║██║
    ██║   ██╔══╝  ██╔══██╗██║╚██╔╝██║██║██║╚██╗██║██╔══██║██║
    ██║   ███████╗██║  ██║██║ ╚═╝ ██║██║██║ ╚████║██║  ██║███████╗
    ╚═╝   ╚══════╝╚═╝  ╚═╝╚═╝     ╚═╝╚═╝╚═╝  ╚═══╝╚═╝  ╚═╝╚══════╝
  █████╗ ██████╗  ██████╗ █████╗ ██████╗ ███████╗
 ██╔══██╗██╔══██╗██╔════╝██╔══██╗██╔══██╗██╔════╝
 ███████║██████╔╝██║     ███████║██║  ██║█████╗
 ██╔══██║██╔══██╗██║     ██╔══██║██║  ██║██╔══╝
 ██║  ██║██║  ██║╚██████╗██║  ██║██████╔╝███████╗
 ╚═╝  ╚═╝╚═╝  ╚═╝ ╚═════╝╚═╝  ╚═╝╚═════╝ ╚══════╝`

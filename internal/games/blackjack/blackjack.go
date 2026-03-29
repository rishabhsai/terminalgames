package blackjack

import (
	"context"
	"fmt"
	"math/rand"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/rishabhsai/terminal-arcade/internal/gemini"
	"github.com/rishabhsai/terminal-arcade/internal/styles"
)

type BackToMenuMsg struct{}

type suit int

const (
	hearts suit = iota
	diamonds
	clubs
	spades
)

type card struct {
	value int // 1=Ace, 2-10, 11=J, 12=Q, 13=K
	suit  suit
}

func (c card) String() string {
	values := []string{"", "A", "2", "3", "4", "5", "6", "7", "8", "9", "10", "J", "Q", "K"}
	suits := []string{"♥", "♦", "♣", "♠"}
	return values[c.value] + suits[c.suit]
}

func (c card) Points() int {
	if c.value >= 10 {
		return 10
	}
	return c.value
}

func (c card) Render(faceDown bool) string {
	if faceDown {
		return lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(styles.DarkGray).
			Foreground(styles.DarkGray).
			Padding(1, 2).
			Render("? ?")
	}

	color := styles.Red
	if c.suit == clubs || c.suit == spades {
		color = styles.White
	}
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(styles.DarkGray).
		Foreground(color).
		Bold(true).
		Padding(1, 2).
		Render(c.String())
}

type gameState int

const (
	statePlaying gameState = iota
	stateStand
	stateBust
	stateWin
	stateLose
	statePush
	stateBlackjack
)

type commentMsg struct {
	comment string
}

type Model struct {
	gemini      *gemini.Client
	chat        *gemini.ChatSession
	deck        []card
	playerHand  []card
	dealerHand  []card
	state       gameState
	chips       int
	bet         int
	dealerComment string
	width       int
	height      int
	quitting    bool
}

func New(g *gemini.Client) tea.Model {
	ctx := context.Background()
	chat := g.Chat(ctx, `You are a sassy, entertaining blackjack dealer named "Gemini". You have a big personality.

RULES:
1. Keep comments to 1 SHORT sentence (under 15 words).
2. React to what just happened in the game.
3. Be dramatic, funny, or sarcastic. Mix it up.
4. Use emoji sparingly (1 max per message).
5. Example reactions:
   - Player hits on 19: "Living dangerously, I see. Bold move. 😏"
   - Player busts: "Gravity always wins, baby."
   - Player gets blackjack: "Well well well... lucky you. 🎰"
   - Dealer busts: "I can't believe this. I blame the cards."`)

	m := Model{
		gemini: g,
		chat:   chat,
		chips:  1000,
		bet:    50,
		width:  80,
		height: 24,
	}
	m.newRound()
	return m
}

func (m *Model) newRound() {
	m.deck = newDeck()
	m.playerHand = []card{m.draw(), m.draw()}
	m.dealerHand = []card{m.draw(), m.draw()}
	m.state = statePlaying
	m.dealerComment = ""

	// Check for blackjack
	if handValue(m.playerHand) == 21 {
		m.state = stateBlackjack
		m.chips += m.bet * 3 / 2
	}
}

func newDeck() []card {
	var deck []card
	for s := hearts; s <= spades; s++ {
		for v := 1; v <= 13; v++ {
			deck = append(deck, card{value: v, suit: s})
		}
	}
	rand.Shuffle(len(deck), func(i, j int) { deck[i], deck[j] = deck[j], deck[i] })
	return deck
}

func (m *Model) draw() card {
	c := m.deck[0]
	m.deck = m.deck[1:]
	return c
}

func handValue(hand []card) int {
	total := 0
	aces := 0
	for _, c := range hand {
		if c.value == 1 {
			aces++
			total += 11
		} else {
			total += c.Points()
		}
	}
	for aces > 0 && total > 21 {
		total -= 10
		aces--
	}
	return total
}

func (m Model) getDealerComment(situation string) tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()
		resp, err := m.chat.Send(ctx, situation)
		if err != nil {
			return commentMsg{comment: "..."}
		}
		text := strings.TrimSpace(resp)
		if len(text) > 80 {
			text = text[:80]
		}
		return commentMsg{comment: text}
	}
}

func (m Model) Init() tea.Cmd {
	return m.getDealerComment(fmt.Sprintf("New round starting. Player has %d, I'm showing %s. Deal opening comment.", handValue(m.playerHand), m.dealerHand[0].String()))
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case commentMsg:
		m.dealerComment = msg.comment

	case tea.KeyMsg:
		switch {
		case key.Matches(msg, key.NewBinding(key.WithKeys("ctrl+c"))):
			m.quitting = true
			return m, func() tea.Msg { return BackToMenuMsg{} }
		}

		switch m.state {
		case statePlaying:
			switch {
			case key.Matches(msg, key.NewBinding(key.WithKeys("h"))):
				// Hit
				m.playerHand = append(m.playerHand, m.draw())
				pv := handValue(m.playerHand)
				if pv > 21 {
					m.state = stateBust
					m.chips -= m.bet
					return m, m.getDealerComment(fmt.Sprintf("Player hit and got %d. BUST! React.", pv))
				}
				return m, m.getDealerComment(fmt.Sprintf("Player hit. Now at %d. React.", pv))

			case key.Matches(msg, key.NewBinding(key.WithKeys("s"))):
				// Stand — dealer plays
				for handValue(m.dealerHand) < 17 {
					m.dealerHand = append(m.dealerHand, m.draw())
				}
				dv := handValue(m.dealerHand)
				pv := handValue(m.playerHand)
				var situation string
				if dv > 21 {
					m.state = stateWin
					m.chips += m.bet
					situation = fmt.Sprintf("I busted with %d! Player wins with %d.", dv, pv)
				} else if dv > pv {
					m.state = stateLose
					m.chips -= m.bet
					situation = fmt.Sprintf("I won with %d vs player's %d.", dv, pv)
				} else if dv < pv {
					m.state = stateWin
					m.chips += m.bet
					situation = fmt.Sprintf("Player wins! %d beats my %d.", pv, dv)
				} else {
					m.state = statePush
					situation = fmt.Sprintf("Push! Both at %d. How boring.", dv)
				}
				return m, m.getDealerComment(situation)

			case key.Matches(msg, key.NewBinding(key.WithKeys("q", "esc"))):
				m.quitting = true
				return m, func() tea.Msg { return BackToMenuMsg{} }
			}

		case stateBust, stateWin, stateLose, statePush, stateBlackjack:
			switch {
			case key.Matches(msg, key.NewBinding(key.WithKeys("enter", " "))):
				if m.chips <= 0 {
					m.quitting = true
					return m, func() tea.Msg { return BackToMenuMsg{} }
				}
				m.newRound()
				return m, m.getDealerComment(fmt.Sprintf("New round. Player has %d, I'm showing %s.", handValue(m.playerHand), m.dealerHand[0].String()))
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

	title := lipgloss.NewStyle().Foreground(styles.Purple).Bold(true).Render("  🃏 BLACKJACK")
	chipStr := lipgloss.NewStyle().Foreground(styles.Yellow).Bold(true).Render(fmt.Sprintf("Chips: $%d", m.chips))
	betStr := styles.Dim.Render(fmt.Sprintf("Bet: $%d", m.bet))
	b.WriteString(title + "  " + chipStr + "  " + betStr + "\n")
	b.WriteString(lipgloss.NewStyle().Foreground(styles.Purple).Italic(true).Render("  ✦ Dealer: Gemini") + "\n\n")

	// Dealer comment
	if m.dealerComment != "" {
		commentBox := lipgloss.NewStyle().
			Foreground(styles.Purple).
			Italic(true).
			Render("  💬 " + m.dealerComment)
		b.WriteString(commentBox + "\n\n")
	}

	// Dealer's hand
	showAll := m.state != statePlaying
	dealerLabel := lipgloss.NewStyle().Foreground(styles.Gray).Bold(true).Render("  DEALER")
	if showAll {
		dealerLabel += lipgloss.NewStyle().Foreground(styles.Yellow).Render(fmt.Sprintf(" (%d)", handValue(m.dealerHand)))
	}
	b.WriteString(dealerLabel + "\n")

	dealerCards := "  "
	for i, c := range m.dealerHand {
		if i == 1 && !showAll {
			dealerCards += c.Render(true) + " "
		} else {
			dealerCards += c.Render(false) + " "
		}
	}
	b.WriteString(dealerCards + "\n\n")

	// Player's hand
	pv := handValue(m.playerHand)
	playerLabel := lipgloss.NewStyle().Foreground(styles.Green).Bold(true).Render("  YOU")
	playerLabel += lipgloss.NewStyle().Foreground(styles.Yellow).Render(fmt.Sprintf(" (%d)", pv))
	b.WriteString(playerLabel + "\n")

	playerCards := "  "
	for _, c := range m.playerHand {
		playerCards += c.Render(false) + " "
	}
	b.WriteString(playerCards + "\n\n")

	// State-specific messaging
	switch m.state {
	case statePlaying:
		controls := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(styles.DarkGray).
			Padding(0, 2).
			Render(
				lipgloss.NewStyle().Foreground(styles.Green).Bold(true).Render("[H]") + " Hit  " +
					lipgloss.NewStyle().Foreground(styles.Orange).Bold(true).Render("[S]") + " Stand  " +
					lipgloss.NewStyle().Foreground(styles.DarkGray).Render("[Q]") + " Quit")
		b.WriteString("  " + controls + "\n")

	case stateBust:
		b.WriteString(lipgloss.NewStyle().Foreground(styles.Red).Bold(true).Render("  💥 BUST! You lose $"+fmt.Sprint(m.bet)) + "\n")
		b.WriteString(styles.Dim.Render("  Enter for next hand") + "\n")
	case stateWin:
		b.WriteString(lipgloss.NewStyle().Foreground(styles.Green).Bold(true).Render("  🎉 YOU WIN! +$"+fmt.Sprint(m.bet)) + "\n")
		b.WriteString(styles.Dim.Render("  Enter for next hand") + "\n")
	case stateLose:
		b.WriteString(lipgloss.NewStyle().Foreground(styles.Red).Bold(true).Render("  😔 Dealer wins. -$"+fmt.Sprint(m.bet)) + "\n")
		b.WriteString(styles.Dim.Render("  Enter for next hand") + "\n")
	case statePush:
		b.WriteString(lipgloss.NewStyle().Foreground(styles.Yellow).Bold(true).Render("  🤝 Push! Bet returned.") + "\n")
		b.WriteString(styles.Dim.Render("  Enter for next hand") + "\n")
	case stateBlackjack:
		b.WriteString(lipgloss.NewStyle().Foreground(styles.Yellow).Bold(true).Render("  🎰 BLACKJACK! +$"+fmt.Sprint(m.bet*3/2)) + "\n")
		b.WriteString(styles.Dim.Render("  Enter for next hand") + "\n")
	}

	if m.chips <= 0 && m.state != statePlaying {
		b.WriteString("\n" + lipgloss.NewStyle().Foreground(styles.Red).Bold(true).Render("  💸 You're broke! Game over.") + "\n")
	}

	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, b.String())
}

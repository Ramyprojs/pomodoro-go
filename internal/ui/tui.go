package ui

import (
	"fmt"
	"os"
	"time"

	"github.com/Ramyprojs/pomodoro-go/internal/timer"
	"github.com/charmbracelet/bubbles/progress"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type tickMsg time.Time

var (
	baseCardStyle = lipgloss.NewStyle().
			Padding(1, 3).
			Margin(1, 2).
			Border(lipgloss.RoundedBorder())

	topBarStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("255"))

	timerStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("255")).
			Padding(1, 0)

	sessionLabelStyle = lipgloss.NewStyle().
				Bold(true)

	statusBarStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("248"))
)

// Model is the Bubble Tea model for the Pomodoro terminal UI.
type Model struct {
	width            int
	height           int
	sessionType      timer.SessionType
	round            int
	roundsBeforeLong int
	total            time.Duration
	remaining        time.Duration
	progress         progress.Model
}

// NewModel creates a placeholder TUI model.
func NewModel() Model {
	progressBar := progress.New(
		progress.WithDefaultGradient(),
		progress.WithWidth(34),
	)

	return Model{
		sessionType:      timer.Work,
		round:            1,
		roundsBeforeLong: 4,
		total:            25 * time.Minute,
		remaining:        25 * time.Minute,
		progress:         progressBar,
	}
}

// Init initializes the TUI model.
func (m Model) Init() tea.Cmd {
	return tickCmd()
}

// Update handles Bubble Tea messages.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch typed := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = typed.Width
		m.height = typed.Height
		m.progress.Width = min(40, max(18, typed.Width-18))
	case tickMsg:
		if m.remaining > 0 {
			m.remaining -= time.Second
			if m.remaining < 0 {
				m.remaining = 0
			}
		}

		return m, tickCmd()
	case tea.KeyMsg:
		switch typed.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		}
	}

	return m, nil
}

// View renders the current TUI screen.
func (m Model) View() string {
	content := m.renderTimerCard()
	if m.width > 0 && m.height > 0 {
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, content)
	}

	return content
}

// Run starts the placeholder terminal UI.
func Run() error {
	program := tea.NewProgram(NewModel(), tea.WithInput(os.Stdin), tea.WithOutput(os.Stdout))
	_, err := program.Run()
	return err
}

func tickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m Model) renderTimerCard() string {
	cardStyle, progressColor := m.sessionStyle()
	m.progress.FullColor = string(progressColor)
	m.progress.EmptyColor = "238"

	topBar := lipgloss.JoinHorizontal(
		lipgloss.Left,
		topBarStyle.Render("pomodoro-go"),
		"  ",
		lipgloss.NewStyle().Foreground(lipgloss.Color("252")).Render(fmt.Sprintf("Round %d of %d", m.round, m.roundsBeforeLong)),
	)

	timerText := timerStyle.Render(formatCountdown(m.remaining))
	progressView := m.progress.ViewAs(m.progressPercent())
	sessionLabel := sessionLabelStyle.Foreground(progressColor).Render(m.sessionTitle())
	statusBar := statusBarStyle.Render("Space pause  R reset  S skip  N note  ? help  Q quit")

	body := lipgloss.JoinVertical(
		lipgloss.Center,
		topBar,
		"",
		timerText,
		progressView,
		"",
		sessionLabel,
		"",
		statusBar,
	)

	return cardStyle.Render(body)
}

func (m Model) sessionStyle() (lipgloss.Style, lipgloss.Color) {
	switch m.sessionType {
	case timer.ShortBreak:
		return baseCardStyle.BorderForeground(lipgloss.Color("42")), lipgloss.Color("42")
	case timer.LongBreak:
		return baseCardStyle.BorderForeground(lipgloss.Color("39")), lipgloss.Color("39")
	default:
		return baseCardStyle.BorderForeground(lipgloss.Color("196")), lipgloss.Color("196")
	}
}

func (m Model) progressPercent() float64 {
	if m.total <= 0 {
		return 0
	}

	elapsed := m.total - m.remaining
	if elapsed < 0 {
		elapsed = 0
	}

	return float64(elapsed) / float64(m.total)
}

func (m Model) sessionTitle() string {
	switch m.sessionType {
	case timer.ShortBreak:
		return "☕ Short Break"
	case timer.LongBreak:
		return "🌙 Long Break"
	default:
		return "🍅 Work"
	}
}

func formatCountdown(value time.Duration) string {
	totalSeconds := int(value.Round(time.Second).Seconds())
	if totalSeconds < 0 {
		totalSeconds = 0
	}

	minutes := totalSeconds / 60
	seconds := totalSeconds % 60
	return fmt.Sprintf("%02d:%02d", minutes, seconds)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

package ui

import (
	"fmt"
	"os"
	"strings"
	"time"

	appconfig "github.com/Ramyprojs/pomodoro-go/internal/config"
	appdb "github.com/Ramyprojs/pomodoro-go/internal/db"
	appnotify "github.com/Ramyprojs/pomodoro-go/internal/notify"
	appstats "github.com/Ramyprojs/pomodoro-go/internal/stats"
	"github.com/Ramyprojs/pomodoro-go/internal/timer"
	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/textinput"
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
	config           appconfig.Config
	engine           *timer.Timer
	sequence         *timer.PomodoroSequence
	sessionType      timer.SessionType
	round            int
	roundsBeforeLong int
	waitingForNext   bool
	showHelp         bool
	capturingNote    bool
	sessionSaved     bool
	statusMessage    string
	showStatsPanel   bool
	statsSummary     appstats.Stats
	noteInput        textinput.Model
	progress         progress.Model
}

// NewModel creates the Pomodoro TUI model.
func NewModel(cfg appconfig.Config) Model {
	progressBar := progress.New(
		progress.WithDefaultGradient(),
		progress.WithWidth(34),
	)

	sequence := timer.NewPomodoroSequence(cfg.RoundsBeforeLong)
	sessionType := sequence.Next()
	engine := timer.NewTimer(sessionForType(sessionType, cfg))
	engine.Start()
	noteInput := textinput.New()
	noteInput.Placeholder = "Add a note to this session"
	noteInput.CharLimit = 140
	noteInput.Width = 32

	return Model{
		config:           cfg,
		engine:           engine,
		sequence:         sequence,
		sessionType:      sessionType,
		round:            sequence.CurrentRound(),
		roundsBeforeLong: cfg.RoundsBeforeLong,
		statusMessage:    "Timer running",
		showStatsPanel:   true,
		statsSummary:     loadStatsSummary(),
		noteInput:        noteInput,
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
		m.noteInput.Width = max(24, typed.Width/2)
	case tickMsg:
		if m.engine != nil && m.engine.State == timer.Running {
			m.engine.Tick()
			if m.engine.Done() {
				m.handleSessionCompletion()
			}
		}

		if m.engine != nil && m.engine.State == timer.Running {
			return m, tickCmd()
		}

		return m, nil
	case tea.KeyMsg:
		if m.capturingNote {
			switch typed.String() {
			case "esc":
				m.capturingNote = false
				m.noteInput.Blur()
				m.statusMessage = "Note cancelled"
				return m, nil
			case "enter":
				m.engine.Current.Notes = strings.TrimSpace(m.noteInput.Value())
				m.noteInput.SetValue("")
				m.noteInput.Blur()
				m.capturingNote = false
				m.statusMessage = "Note saved"
				return m, nil
			}

			var cmd tea.Cmd
			m.noteInput, cmd = m.noteInput.Update(msg)
			return m, cmd
		}

		switch typed.String() {
		case "ctrl+c", "q":
			if err := m.persistCurrentSession(); err != nil {
				m.statusMessage = fmt.Sprintf("Save failed: %v", err)
			}
			return m, tea.Quit
		case " ":
			if m.waitingForNext || m.engine == nil {
				return m, nil
			}
			if m.engine.State == timer.Running {
				m.engine.Pause()
				m.statusMessage = "Timer paused"
				return m, nil
			}
			m.engine.Resume()
			m.statusMessage = "Timer resumed"
			return m, tickCmd()
		case "r":
			if m.engine == nil {
				return m, nil
			}
			m.engine.Reset()
			m.engine.Start()
			m.sessionSaved = false
			m.waitingForNext = false
			m.statusMessage = "Session reset"
			return m, tickCmd()
		case "s":
			m.startNextSession()
			return m, tickCmd()
		case "n":
			if m.engine == nil {
				return m, nil
			}
			m.capturingNote = true
			m.noteInput.SetValue(m.engine.Current.Notes)
			m.noteInput.Focus()
			m.statusMessage = "Editing note"
			return m, textinput.Blink
		case "?":
			m.showHelp = !m.showHelp
			return m, nil
		case "tab":
			m.showStatsPanel = !m.showStatsPanel
			return m, nil
		case "enter":
			if m.waitingForNext {
				m.startNextSession()
				return m, tickCmd()
			}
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
	cfg, err := appconfig.Load()
	if err != nil {
		return err
	}

	return RunWithConfig(*cfg)
}

// RunWithConfig starts the TUI with the provided configuration.
func RunWithConfig(cfg appconfig.Config) error {
	program := tea.NewProgram(NewModel(cfg), tea.WithInput(os.Stdin), tea.WithOutput(os.Stdout))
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

	timerText := timerStyle.Render(formatCountdown(m.remaining()))
	progressView := m.progress.ViewAs(m.progressPercent())
	sessionLabel := sessionLabelStyle.Foreground(progressColor).Render(m.sessionTitle())
	statusText := "Space pause  R reset  S skip  N note  ? help  Q quit"
	if m.waitingForNext {
		statusText = "Session complete! Press Enter to start next"
	}
	if m.statusMessage != "" && !m.waitingForNext {
		statusText = m.statusMessage
	}
	statusBar := statusBarStyle.Render(statusText)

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

	if m.capturingNote {
		noteBox := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("69")).
			Padding(0, 1).
			Render("Note\n" + m.noteInput.View())
		body = lipgloss.JoinVertical(lipgloss.Left, body, "", noteBox)
	}

	if m.showHelp {
		body = lipgloss.JoinVertical(lipgloss.Left, body, "", m.helpOverlay())
	}

	card := cardStyle.Render(body)
	if !m.showStatsPanel {
		return card
	}

	return lipgloss.JoinHorizontal(lipgloss.Top, card, m.renderStatsPanel())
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
	if m.total() <= 0 {
		return 0
	}

	elapsed := m.total() - m.remaining()
	if elapsed < 0 {
		elapsed = 0
	}

	return float64(elapsed) / float64(m.total())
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

func formatDuration(value time.Duration) string {
	if value <= 0 {
		return "0m"
	}

	hours := int(value / time.Hour)
	minutes := int((value % time.Hour) / time.Minute)
	if hours == 0 {
		return fmt.Sprintf("%dm", minutes)
	}

	return fmt.Sprintf("%dh%02dm", hours, minutes)
}

func (m *Model) total() time.Duration {
	if m.engine == nil {
		return 0
	}

	return m.engine.Current.Duration
}

func (m *Model) remaining() time.Duration {
	if m.engine == nil {
		return 0
	}

	return m.engine.Remaining
}

func (m *Model) handleSessionCompletion() {
	m.statusMessage = "Session complete"
	m.waitingForNext = false
	_ = m.persistCurrentSession()
	m.statsSummary = loadStatsSummary()
	_ = appnotify.NotifySessionEnd(m.sessionType.Label())

	autoStart := m.sessionType.IsWork() && m.config.AutoStartBreaks
	if !m.sessionType.IsWork() && m.config.AutoStartWork {
		autoStart = true
	}

	if autoStart {
		m.startNextSession()
		return
	}

	m.waitingForNext = true
}

func (m *Model) startNextSession() {
	nextType := m.sequence.Next()
	m.sessionType = nextType
	m.round = m.sequence.CurrentRound()
	m.engine = timer.NewTimer(sessionForType(nextType, m.config))
	m.engine.Start()
	m.waitingForNext = false
	m.sessionSaved = false
	m.statusMessage = fmt.Sprintf("%s session started", nextType.Label())
	_ = appnotify.NotifySessionStart(nextType.Label())
}

func sessionForType(sessionType timer.SessionType, cfg appconfig.Config) timer.Session {
	return timer.Session{
		Type:      sessionType,
		Duration:  durationForType(sessionType, cfg),
		StartedAt: time.Now().UTC(),
	}
}

func durationForType(sessionType timer.SessionType, cfg appconfig.Config) time.Duration {
	switch sessionType {
	case timer.ShortBreak:
		return time.Duration(cfg.ShortBreak) * time.Minute
	case timer.LongBreak:
		return time.Duration(cfg.LongBreak) * time.Minute
	default:
		return time.Duration(cfg.WorkDuration) * time.Minute
	}
}

func (m Model) renderStatsPanel() string {
	panel := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("240")).
		Padding(1, 2).
		Margin(1, 1, 1, 0)

	body := strings.Join([]string{
		lipgloss.NewStyle().Bold(true).Render("Today"),
		fmt.Sprintf("Completed sessions: %d", m.statsSummary.TodaySessions),
		fmt.Sprintf("Focus time: %s", formatDuration(m.statsSummary.TodayWorkTime)),
		fmt.Sprintf("Current streak: %d", m.statsSummary.CurrentStreak),
		"",
		"Tab to hide panel",
	}, "\n")

	return panel.Render(body)
}

func (m Model) helpOverlay() string {
	lines := []string{
		"Help",
		"space: pause or resume",
		"r: reset current session",
		"s: skip to next session",
		"n: add a note",
		"enter: start next session",
		"?: toggle help",
		"q / ctrl+c: quit",
	}

	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("240")).
		Padding(0, 1).
		Render(strings.Join(lines, "\n"))
}

func (m *Model) persistCurrentSession() error {
	if m == nil || m.engine == nil || m.sessionSaved || m.engine.Current.StartedAt.IsZero() {
		return nil
	}

	database, err := appdb.OpenDB("")
	if err != nil {
		return err
	}
	defer func() {
		_ = database.CloseDB()
	}()

	if err := database.SaveSession(m.engine.Current); err != nil {
		return err
	}
	if err := database.PruneSessions(m.config.MaxHistory); err != nil {
		return err
	}

	m.sessionSaved = true
	return nil
}

func loadStatsSummary() appstats.Stats {
	database, err := appdb.OpenDB("")
	if err != nil {
		return appstats.Stats{}
	}
	defer func() {
		_ = database.CloseDB()
	}()

	sessions, err := database.GetAllSessions()
	if err != nil {
		return appstats.Stats{}
	}

	return appstats.Calculate(sessions)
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

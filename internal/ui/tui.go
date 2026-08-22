package ui

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"golang.org/x/term"

	"jarvis/internal/app"
	"jarvis/internal/intent"
)

// ShouldLaunchTUI reports whether both stdio are terminals — pipes and test
// harnesses get the plain REPL.
func ShouldLaunchTUI() bool {
	return term.IsTerminal(int(os.Stdout.Fd())) && term.IsTerminal(int(os.Stdin.Fd()))
}

// sessionBridge converts submitted TUI lines into the blocking io.Reader that
// interactive sessions (review/cram) consume.
type sessionBridge struct {
	mu sync.Mutex
	ch chan string
}

func newSessionBridge() *sessionBridge {
	return &sessionBridge{ch: make(chan string, 32)}
}

func (b *sessionBridge) Send(line string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.ch <- line
}

func (b *sessionBridge) Read(p []byte) (int, error) {
	line := <-b.ch
	return copy(p, append([]byte(line), '\n')), nil
}

type lineDoneMsg struct{ output string }

var (
	styleTitle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("15")).Background(lipgloss.Color("62")).Padding(0, 1)
	styleFaint  = lipgloss.NewStyle().Faint(true)
	stylePrompt = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("212"))
	styleRule   = lipgloss.NewStyle().Faint(true).Render(strings.Repeat("─", 40))
)

const tuiVersion = "v0.4 · deterministic core · AI optional"

type tuiModel struct {
	app      *app.App
	router   *intent.Router
	bridge   *sessionBridge
	viewport viewport.Model
	input    textinput.Model
	blocks   []string
	busy     bool
	width    int
	height   int
	ready    bool
}

func newTUIModel(a *app.App) tuiModel {
	ti := textinput.New()
	ti.Placeholder = "how are we doing today?"
	ti.Prompt = "❯ "
	ti.Focus()
	ti.CharLimit = 512

	var boot strings.Builder
	a.Briefing(&boot)

	return tuiModel{
		app:    a,
		router: &intent.Router{App: a},
		bridge: newSessionBridge(),
		input:  ti,
		blocks: []string{boot.String()},
	}
}

// TUI runs the bubbletea program. Alt-screen keeps the user's scrollback.
func TUI(a *app.App) error {
	p := tea.NewProgram(newTUIModel(a), tea.WithAltScreen())
	_, err := p.Run()
	return err
}

func (m tuiModel) Init() tea.Cmd { return nil }

func (m tuiModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		vpHeight := msg.Height - 4
		if vpHeight < 3 {
			vpHeight = 3
		}
		if !m.ready {
			m.viewport = viewport.New(msg.Width-2, vpHeight)
		} else {
			m.viewport.Width = msg.Width - 2
			m.viewport.Height = vpHeight
		}
		m.input.Width = msg.Width - 6
		m.ready = true
		m.syncViewport()
		return m, nil

	case lineDoneMsg:
		m.busy = false
		if strings.TrimSpace(msg.output) != "" {
			m.addBlock(strings.TrimRight(msg.output, "\n"))
		}
		return m, nil

	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyCtrlC:
			return m, tea.Quit
		case tea.KeyEnter:
			line := strings.TrimSpace(m.input.Value())
			m.input.SetValue("")
			if line == "" || m.busy {
				return m, nil
			}
			switch strings.ToLower(line) {
			case "exit", "quit", ":q", "q":
				return m, tea.Quit
			}
			m.addBlock(styleRule)
			m.addBlock(stylePrompt.Render("❯ " + line))
			if m.app.InSession() {
				m.bridge.Send(line)
				return m, nil
			}
			m.busy = true
			return m, runLine(m.app, m.router, line, m.bridge)
		}
	}

	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	if m.ready {
		m.viewport, _ = m.viewport.Update(msg)
	}
	return m, cmd
}

func runLine(a *app.App, r *intent.Router, line string, bridge *sessionBridge) tea.Cmd {
	return func() tea.Msg {
		var out strings.Builder
		res := r.Route(line, &out, bufio.NewReader(bridge))
		if res == intent.NotFound {
			r.NotFoundHelp(line, &out)
		}
		return lineDoneMsg{output: out.String()}
	}
}

func (m *tuiModel) addBlock(s string) {
	m.blocks = append(m.blocks, s)
	m.syncViewport()
}

func (m *tuiModel) syncViewport() {
	m.viewport.SetContent(strings.Join(m.blocks, "\n\n"))
	m.viewport.GotoBottom()
}

func (m tuiModel) View() string {
	if !m.ready {
		return fmt.Sprintf("%s  %s\nloading…", styleTitle.Render(" jarvis "), styleFaint.Render(tuiVersion))
	}
	body := lipgloss.NewStyle().
		Width(m.width - 2).
		Height(m.viewport.Height).
		Render(m.viewport.View())
	status := "idle"
	if m.busy || m.app.InSession() {
		status = "working…"
	}
	header := lipgloss.NewStyle().Width(m.width).Align(lipgloss.Center).
		Render(styleTitle.Render(" jarvis ") + styleFaint.Render("  "+tuiVersion))
	footer := styleFaint.Render(fmt.Sprintf(" %s  [enter] send · ctrl+c quit", status))
	return lipgloss.JoinVertical(lipgloss.Left, header, body, m.input.View(), footer)
}

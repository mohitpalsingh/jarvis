package ui

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"sync/atomic"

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

// StdoutIsTerminal gates terminal-only effects (the SLA bell) for one-shot runs.
func StdoutIsTerminal() bool {
	return term.IsTerminal(int(os.Stdout.Fd()))
}

// sessionBridge converts submitted TUI lines into the blocking io.Reader that
// interactive sessions consume. Never blocks the UI event loop: Send drops
// (and reports) when the buffer is full; Close makes Read return io.EOF so
// sessions can abort gracefully via their existing "input closed" paths.
type sessionBridge struct {
	mu     sync.Mutex
	ch     chan string
	closed chan struct{}
	eof    atomic.Bool
}

func newSessionBridge() *sessionBridge {
	return &sessionBridge{
		ch:     make(chan string, 32),
		closed: make(chan struct{}),
	}
}

// Send enqueues a line for the active session. Returns false if the bridge
// is closed or its buffer is full — callers should surface that, not block.
func (b *sessionBridge) Send(line string) bool {
	b.mu.Lock()
	ch := b.ch
	b.mu.Unlock()
	select {
	case ch <- line:
		return true
	default:
		return false
	}
}

// Close signals EOF to the reader side (Esc key mid-session).
func (b *sessionBridge) Close() {
	b.eof.Store(true)
	select {
	case <-b.closed:
	default:
		close(b.closed)
	}
}

// Reset drains stale lines and reopens a fresh buffer at session boundaries,
// so one session's leftovers can never leak into the next.
func (b *sessionBridge) Reset() {
	b.mu.Lock()
	defer b.mu.Unlock()
	for {
		select {
		case <-b.ch:
			continue
		default:
		}
		break
	}
	b.ch = make(chan string, 32)
	b.eof.Store(false)
	b.closed = make(chan struct{})
}

func (b *sessionBridge) Read(p []byte) (int, error) {
	if b.eof.Load() {
		return 0, io.EOF
	}
	var line string
	select {
	case line = <-b.ch:
	case <-b.closed:
		return 0, io.EOF
	}
	if b.eof.Load() {
		return 0, io.EOF
	}
	return copy(p, append([]byte(line), '\n')), nil
}

// sessionWriter streams session output into the TUI as it is produced,
// flushing on newline boundaries instead of hoarding until session end.
type sessionWriter struct {
	program *tea.Program
	mu      sync.Mutex
	pending strings.Builder
}

func (sw *sessionWriter) Write(p []byte) (int, error) {
	sw.mu.Lock()
	sw.pending.Write(p)
	flushed := ""
	for {
		s := sw.pending.String()
		if i := strings.LastIndexByte(s, '\n'); i >= 0 {
			flushed += s[:i+1]
			sw.pending.Reset()
			sw.pending.WriteString(s[i+1:])
		} else {
			break
		}
	}
	chunk := flushed
	sw.mu.Unlock()
	if chunk != "" && sw.program != nil {
		sw.program.Send(sessionChunkMsg{chunk})
	}
	return len(p), nil
}

type (
	lineDoneMsg     struct{ output string }
	sessionChunkMsg struct{ text string }
)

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
	writer   *sessionWriter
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
	m := newTUIModel(a)
	p := tea.NewProgram(m, tea.WithAltScreen())
	m.writer = &sessionWriter{program: p}
	if _, err := p.Run(); err != nil {
		return err
	}
	return nil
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

	case sessionChunkMsg:
		if strings.TrimSpace(msg.text) != "" {
			m.addBlock(strings.TrimRight(msg.text, "\n"))
		}
		return m, nil

	case lineDoneMsg:
		m.busy = false
		m.bridge.Reset()
		if strings.TrimSpace(msg.output) != "" {
			m.addBlock(strings.TrimRight(msg.output, "\n"))
		}
		return m, nil

	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyCtrlC:
			return m, tea.Quit
		case tea.KeyEsc:
			if m.app.InSession() {
				m.bridge.Close()
				return m, nil
			}
			m.input.SetValue("")
			return m, nil
		case tea.KeyEnter:
			line := strings.TrimSpace(m.input.Value())
			if line == "" || m.busy {
				return m, nil
			}
			switch strings.ToLower(line) {
			case "exit", "quit", ":q", "q":
				return m, tea.Quit
			}
			m.addBlock(styleRule)
			m.addBlock(stylePrompt.Render("❯ " + line))
			m.input.SetValue("")
			if m.app.InSession() {
				if !m.bridge.Send(line) {
					m.addBlock(styleFaint.Render("  ⚠ session buffer full — line dropped"))
				}
				return m, nil
			}
			m.busy = true
			return m, runLine(m.app, m.router, line, m.bridge, m.writer)
		}
	}

	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	if m.ready {
		m.viewport, _ = m.viewport.Update(msg)
	}
	return m, cmd
}

func runLine(a *app.App, r *intent.Router, line string, bridge *sessionBridge, sw *sessionWriter) tea.Cmd {
	return func() tea.Msg {
		var out strings.Builder
		res := r.Route(line, io.MultiWriter(&out, sw), bufio.NewReader(bridge))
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
	footer := styleFaint.Render(fmt.Sprintf(" %s  [enter] send · esc abort session · ctrl+c quit", status))
	return lipgloss.JoinVertical(lipgloss.Left, header, body, m.input.View(), footer)
}

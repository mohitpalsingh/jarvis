package ui

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"golang.org/x/term"

	"github.com/mohitpalsingh/jarvis/internal/app"
	"github.com/mohitpalsingh/jarvis/internal/intent"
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

// styledWriter applies MarkdownLite styling line-by-line for terminal
// one-shot output. NO_COLOR or non-terminals bypass it entirely.
// Prompt-style writes (no trailing newline) pass through unbuffered so
// interactive sessions never render blind.
type styledWriter struct {
	w   io.Writer
	buf strings.Builder
}

func (s *styledWriter) Write(p []byte) (int, error) {
	if !strings.Contains(string(p), "\n") && s.buf.Len() == 0 {
		return s.w.Write(p)
	}
	s.buf.Write(p)
	for {
		str := s.buf.String()
		i := strings.LastIndexByte(str, '\n')
		if i < 0 {
			break
		}
		chunk := str[:i+1]
		rest := str[i+1:]
		s.buf.Reset()
		s.buf.WriteString(rest)
		if _, err := io.WriteString(s.w, MarkdownLite(strings.TrimRight(chunk, "\n"))+"\n"); err != nil {
			return len(p), err
		}
	}
	return len(p), nil
}

// Flush renders any unterminated remainder. Call before process exit.
func (s *styledWriter) Flush() {
	if s.buf.Len() == 0 {
		return
	}
	rest := MarkdownLite(strings.TrimRight(s.buf.String(), "\n"))
	s.buf.Reset()
	io.WriteString(s.w, rest+"\n")
}

// OutputWriter returns the writer one-shot mode should use: styled when
// attached to a terminal without NO_COLOR, plain otherwise.
func OutputWriter(w io.Writer) io.Writer {
	if os.Getenv("NO_COLOR") != "" || !StdoutIsTerminal() {
		return w
	}
	return &styledWriter{w: w}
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

// sessionWriter streams complete lines and flushes unfinished prompts before
// a command waits for input.
type sessionWriter struct {
	send    func(tea.Msg)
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
	sw.emit(chunk)
	return len(p), nil
}

func (sw *sessionWriter) flush() {
	sw.mu.Lock()
	chunk := sw.pending.String()
	sw.pending.Reset()
	sw.mu.Unlock()
	sw.emit(chunk)
}

func (sw *sessionWriter) emit(chunk string) {
	if chunk != "" && sw.send != nil {
		sw.send(sessionChunkMsg{chunk})
	}
}

type sessionInput struct {
	io.Reader
	writer *sessionWriter
}

func (r sessionInput) Read(p []byte) (int, error) {
	r.writer.flush()
	return r.Reader.Read(p)
}

type (
	lineDoneMsg     struct{ output string }
	sessionChunkMsg struct{ text string }
)

// tickMsg drives the spinner and drill-countdown refresh cadence.
type tickMsg struct{ at time.Time }

var (
	styleTitle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("15")).Background(lipgloss.Color("62")).Padding(0, 1)
	styleFaint  = lipgloss.NewStyle().Faint(true)
	stylePrompt = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("212"))
	styleRule   = lipgloss.NewStyle().Faint(true).Render(strings.Repeat("─", 40))
)

const tuiVersion = "v1.0 · deterministic core · AI optional"

type tuiModel struct {
	app      *app.App
	router   *intent.Router
	bridge   *sessionBridge
	writer   *sessionWriter
	viewport viewport.Model
	input    textinput.Model
	spin     spinner.Model
	blocks   []string
	busy     bool
	width    int
	height   int
	ready    bool

	// session transcript tracking (auto-journaling)
	sessionActive  bool
	sessionStarted time.Time
	sessionLines   []string
}

func newTUIModel(a *app.App) tuiModel {
	ti := textinput.New()
	ti.Placeholder = "how are we doing today?"
	ti.Prompt = "❯ "
	ti.Focus()
	ti.CharLimit = 512

	sp := spinner.New(spinner.WithSpinner(spinner.Dot), spinner.WithStyle(stylePrompt))

	var boot strings.Builder
	a.Briefing(&boot)

	return tuiModel{
		app:    a,
		router: &intent.Router{App: a},
		bridge: newSessionBridge(),
		writer: &sessionWriter{},
		input:  ti,
		spin:   sp,
		blocks: []string{MarkdownLite(boot.String())},
	}
}

// tick emits once per second; it keeps the spinner spinning and the drill
// countdown live while anything is in flight, and stops itself when idle.
func tick() tea.Cmd {
	return tea.Tick(time.Second, func(at time.Time) tea.Msg { return tickMsg{at} })
}

// TUI runs the bubbletea program. Alt-screen keeps the user's scrollback.
func TUI(a *app.App) error {
	m := newTUIModel(a)
	p := tea.NewProgram(m, tea.WithAltScreen())
	// Bubble Tea already has a copy of m. Attach the program to the shared
	// writer instead of replacing the pointer in only our copy.
	m.writer.send = p.Send
	if _, err := p.Run(); err != nil {
		return err
	}
	return nil
}

func (m tuiModel) Init() tea.Cmd { return tick() }

// trackSession observes session-boundary transitions for auto-journaling.
func (m *tuiModel) trackSession(cmds *[]tea.Cmd) {
	in := m.app.InSession()
	switch {
	case in && !m.sessionActive:
		m.sessionActive = true
		m.sessionStarted = time.Now()
		m.sessionLines = nil
	case !in && m.sessionActive:
		m.sessionActive = false
		dur := time.Since(m.sessionStarted).Round(time.Second)
		entries := len(m.sessionLines)
		m.app.JournalSession(entries, dur)
		note := styleFaint.Render(fmt.Sprintf("  ✎ session journaled (%d interactions, %s)", entries, dur))
		m.addBlock(note)
		*cmds = append(*cmds, tick())
	}
}

func (m tuiModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	m.trackSession(&cmds)

	switch msg := msg.(type) {
	case tickMsg:
		if m.busy || m.app.InSession() {
			cmds = append(cmds, m.spin.Tick, tick())
		}
		return m, tea.Batch(cmds...)

	case spinner.TickMsg:
		m.spin, _ = m.spin.Update(msg)
		return m, tea.Batch(cmds...)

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
		return m, tea.Batch(cmds...)

	case sessionChunkMsg:
		if strings.TrimSpace(msg.text) != "" {
			m.addBlock(strings.TrimRight(msg.text, "\n"))
		}
		return m, tea.Batch(cmds...)

	case lineDoneMsg:
		m.busy = false
		m.bridge.Reset()
		if strings.TrimSpace(msg.output) != "" {
			m.addBlock(strings.TrimRight(msg.output, "\n"))
		}
		return m, tea.Batch(cmds...)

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
			inSession := m.app.InSession()
			if line == "" || (m.busy && !inSession) {
				return m, nil
			}
			switch strings.ToLower(line) {
			case "exit", "quit", ":q", "q":
				return m, tea.Quit
			}
			// Split-pane drill gating: grade answers stay locked until the
			// estimate timer runs out (esc aborts the session).
			if state, active := m.app.ActiveDrill(); active && inSession && isGradeLine(line) {
				left := state.Remaining(m.app.Now())
				if left > 0 {
					m.addBlock(styleRule)
					m.addBlock(stylePrompt.Render("❯ " + line))
					m.addBlock(styleWarnHdr.Render(
						fmt.Sprintf("  ⏳ %s remaining on the %dm timer — grading unlocks then",
							left.Round(time.Second), state.EstMin)))
					m.input.SetValue("")
					return m, nil
				}
			}
			m.addBlock(styleRule)
			m.addBlock(stylePrompt.Render("❯ " + line))
			m.input.SetValue("")
			if inSession {
				m.sessionLines = append(m.sessionLines, line)
				if !m.bridge.Send(line) {
					m.addBlock(styleFaint.Render("  ⚠ session buffer full — line dropped"))
				}
				return m, nil
			}
			m.busy = true
			cmds = append(cmds, runLine(m.app, m.router, line, m.bridge, m.writer), tick())
			return m, tea.Batch(cmds...)
		}
	}

	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	cmds = append(cmds, cmd)
	if m.ready {
		m.viewport, _ = m.viewport.Update(msg)
	}
	return m, tea.Batch(cmds...)
}

func runLine(a *app.App, r *intent.Router, line string, bridge *sessionBridge, sw *sessionWriter) tea.Cmd {
	return func() tea.Msg {
		var out strings.Builder
		var w io.Writer = sw
		if sw.send == nil {
			w = &out
		}
		res := r.Route(line, w, bufio.NewReader(sessionInput{Reader: bridge, writer: sw}))
		if res == intent.NotFound {
			r.NotFoundHelp(line, w)
		}
		sw.flush()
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
		status = m.spin.View() + " working…"
	}
	header := lipgloss.NewStyle().Width(m.width).Align(lipgloss.Center).
		Render(styleTitle.Render(" jarvis ") + styleFaint.Render("  "+tuiVersion))
	footer := styleFaint.Render(fmt.Sprintf(" %s  [enter] send · esc abort session · ctrl+c quit", status))

	// Split-pane drill mode: session transcript left, countdown right.
	if m.app.InSession() {
		leftWidth := m.width * 3 / 5
		if leftWidth < 30 {
			leftWidth = 30
		}
		rightWidth := m.width - leftWidth - 3
		if rightWidth < 20 {
			rightWidth = 20
		}
		left := lipgloss.NewStyle().Width(leftWidth).Height(m.viewport.Height).Render(body)
		right := m.drillPane(rightWidth, m.viewport.Height)
		return lipgloss.JoinVertical(lipgloss.Left, header,
			lipgloss.JoinHorizontal(lipgloss.Top, left, right), m.input.View(), footer)
	}
	return lipgloss.JoinVertical(lipgloss.Left, header, body, m.input.View(), footer)
}

// drillPane renders the right-hand countdown panel of split-pane drill mode.
func (m tuiModel) drillPane(width, height int) string {
	var lines []string
	if state, active := m.app.ActiveDrill(); active {
		now := m.app.Now()
		elapsed := now.Sub(state.Started).Round(time.Second)
		budget := time.Duration(state.EstMin) * time.Minute
		left := state.Remaining(now)
		head := styleWarnHdr.Render(" ⏱ DRILL")
		lines = append(lines, head, "")
		lines = append(lines, wrap(state.Title, width-2)...)
		lines = append(lines, "")
		if left > 0 {
			lines = append(lines, styleDue.Render(fmt.Sprintf("  %s remaining", left)))
			lines = append(lines, "  "+bar(int(elapsed/time.Minute), int(budget/time.Minute), fmt.Sprintf("%dm/%dm", int(elapsed/time.Minute), int(budget/time.Minute))))
			lines = append(lines, "", styleFaint.Render("  grading unlocks when"))
			lines = append(lines, styleFaint.Render("  the timer runs out"))
		} else {
			lines = append(lines, styleUpcoming.Render("  timer done — grade now"))
			lines = append(lines, "  "+bar(int(budget/time.Minute), int(budget/time.Minute), fmt.Sprintf("%dm/%dm", int(budget/time.Minute), int(budget/time.Minute))))
		}
	} else {
		lines = append(lines, styleFaint.Render(" session in progress"), "",
			styleFaint.Render(" answer prompts on the left."), styleFaint.Render(" esc aborts."))
	}
	content := lipgloss.JoinVertical(lipgloss.Left, lines...)
	return lipgloss.NewStyle().
		Width(width).
		Height(height).
		BorderStyle(lipgloss.NormalBorder()).
		BorderLeft(true).
		Render(content)
}

func wrap(s string, width int) []string {
	if width < 8 {
		width = 8
	}
	words := strings.Fields(s)
	if len(words) == 0 {
		return []string{""}
	}
	var out []string
	cur := " " + words[0]
	for _, w := range words[1:] {
		if len(cur)+1+len(w) > width {
			out = append(out, cur)
			cur = " " + w
			continue
		}
		cur += " " + w
	}
	return append(out, cur)
}

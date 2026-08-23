package ui

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Markdown-lite briefing rendering for the TUI: styled section headers,
// dimmed bullets, tier-colored queue arrows and inline progress bars.
// Plain-text output everywhere else stays untouched.

var (
	styleHeader   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39"))
	styleWarnHdr  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("203"))
	styleBullet   = lipgloss.NewStyle().Faint(true)
	styleOverdue  = lipgloss.NewStyle().Foreground(lipgloss.Color("203"))
	styleDue      = lipgloss.NewStyle().Foreground(lipgloss.Color("214"))
	styleUpcoming = lipgloss.NewStyle().Foreground(lipgloss.Color("114"))
	styleBar      = lipgloss.NewStyle().Foreground(lipgloss.Color("39"))
	styleBarFill  = lipgloss.NewStyle().Foreground(lipgloss.Color("203"))
)

var headerRe = regexp.MustCompile(`^[A-Z][A-Z0-9 /⏳⚠·…]{2,}[A-Z⚠]$`)
var minutesRe = regexp.MustCompile(`(\d+)/(\d+) min`)

// isGradeLine reports whether a submitted line is a grading answer used by
// review/cram sessions.
func isGradeLine(line string) bool {
	f := strings.ToLower(strings.TrimSpace(line))
	switch f {
	case "1", "2", "3", "4", "again", "hard", "good", "easy", "fail", "pass":
		return true
	}
	return false
}

// barCells renders the 10-cell fill/empty strip only — callers add labels so
// surrounding unit words survive rendering.
func barCells(used, total int) string {
	if total <= 0 {
		return ""
	}
	const cells = 10
	filled := used * cells / total
	if filled > cells {
		filled = cells
	}
	over := used > total
	fill := styleBar.Render(strings.Repeat("█", filled))
	if over {
		fill = styleBarFill.Render(strings.Repeat("█", filled))
	}
	return fill + styleBullet.Render(strings.Repeat("░", cells-filled))
}

func bar(used, total int, label string) string {
	if total <= 0 {
		return label
	}
	return fmt.Sprintf("%s %s", barCells(used, total), label)
}

// MarkdownLite styles briefing-style plain text for the TUI viewport.
func MarkdownLite(s string) string {
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		switch {
		case trimmed == "":
			continue
		case headerRe.MatchString(trimmed):
			st := styleHeader
			if strings.Contains(trimmed, "⚠") || strings.Contains(trimmed, "OVERDUE") {
				st = styleWarnHdr
			}
			lines[i] = st.Render(trimmed)
		case strings.HasPrefix(trimmed, "→"):
			body := strings.TrimPrefix(line, "→")
			switch {
			case strings.Contains(body, "slips"), strings.Contains(body, "overdue"):
				lines[i] = styleOverdue.Render("→" + body)
			default:
				lines[i] = styleDue.Render("→" + body)
			}
		case strings.HasPrefix(trimmed, "◦") || strings.HasPrefix(trimmed, "•") ||
			strings.HasPrefix(trimmed, " ◦") || strings.Contains(line, " ⏳ "):
			lines[i] = styleBullet.Render(line)
		default:
			if m := minutesRe.FindStringSubmatchIndex(line); m != nil {
				used := atoiSafe(line[m[2]:m[3]])
				total := atoiSafe(line[m[4]:m[5]])
				lines[i] = line[:m[0]] + bar(used, total, fmt.Sprintf("%d/%dm", used, total)) + " min" + line[m[1]:]
			}
		}
	}
	return strings.Join(lines, "\n")
}

func atoiSafe(s string) int {
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			return n
		}
		n = n*10 + int(r-'0')
	}
	return n
}

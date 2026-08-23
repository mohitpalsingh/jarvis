package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestStyledWriterFlushesLinesAndStyles(t *testing.T) {
	lipgloss.SetColorProfile(0)
	var out strings.Builder
	sw := &styledWriter{w: &out}
	sw.Write([]byte("UPCOMING ACTIONS\n"))
	first := out.String()
	if !strings.Contains(first, "UPCOMING ACTIONS") {
		t.Errorf("complete line should flush immediately: %q", first)
	}
	sw.Write([]byte("partial fragment"))
	if strings.Contains(out.String(), "partial") {
		t.Error("unterminated line must not flush early")
	}
	sw.Write([]byte("\n"))
	outStr := out.String()
	if !strings.Contains(outStr, "UPCOMING ACTIONS") || !strings.Contains(outStr, "partial fragment") {
		t.Errorf("lines lost: %q", outStr)
	}
}

func TestMarkdownLitePreservesUnitWords(t *testing.T) {
	lipgloss.SetColorProfile(0)
	out := MarkdownLite("80/90 min committed")
	for _, want := range []string{"min committed", "█", "80/90"} {
		if !strings.Contains(out, want) {
			t.Errorf("lost %q in %q", want, out)
		}
	}
}

package app

import (
	"archive/tar"
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestAskUnconfiguredShowsGuidance(t *testing.T) {
	a := newTestApp(t)
	var buf bytes.Buffer
	if err := a.Ask("how is my funnel", &buf); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "ai plugin not configured") || !strings.Contains(buf.String(), "JARVIS_AI_BASE_URL") {
		t.Errorf("guidance missing:\n%s", buf.String())
	}
	if err := a.Ask("", &buf); err == nil {
		t.Error("empty question must error")
	}
}

func TestExportArchiveContainsItems(t *testing.T) {
	a := newTestApp(t)
	var buf bytes.Buffer
	a.Add(`redo dsa "LC 999 export proof" 20m`, &buf)

	dest := a.Cfg.DataDir + "/../snap.tar.gz"
	buf.Reset()
	if err := a.Export(dest, "", &buf); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) < 100 {
		t.Errorf("archive suspiciously small (%d bytes)", len(raw))
	}
	found := strings.Contains(buf.String(), "exported")
	if !found {
		t.Errorf("output missing count line: %s", buf.String())
	}
	f, err := os.Open(dest)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	gz, err := newGzipReader(f)
	if err != nil {
		t.Fatal(err)
	}
	tr := tar.NewReader(gz)
	sawItem := false
	for {
		hdr, err := tr.Next()
		if err != nil {
			break
		}
		if strings.Contains(hdr.Name, "items/dsa/") {
			sawItem = true
		}
	}
	if !sawItem {
		t.Error("item files missing from archive")
	}
}

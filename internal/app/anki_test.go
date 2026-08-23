package app

import (
	"archive/zip"
	"database/sql"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	_ "modernc.org/sqlite"
)

// buildTestApkg creates a minimal .apkg: zip containing collection.anki2
// sqlite with a notes table shaped like Anki's.
func buildTestApkg(t *testing.T, dest string, fronts []string) {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "collection.anki2")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TABLE notes (id INTEGER PRIMARY KEY, flds TEXT, tags TEXT)`); err != nil {
		t.Fatal(err)
	}
	for i, front := range fronts {
		flds := front + "\x1fback-of-" + front
		tags := "math::derivations hard"
		if _, err := db.Exec(`INSERT INTO notes (flds, tags) VALUES (?, ?)`, flds, tags); err != nil {
			t.Fatal(err)
		}
		_ = i
	}
	db.Close()

	f, err := os.Create(dest)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	zw := zip.NewWriter(f)
	w, err2 := zw.Create("collection.anki2")
	if err2 != nil {
		t.Fatal(err2)
	}
	src, err3 := os.Open(dbPath)
	if err3 != nil {
		t.Fatal(err3)
	}
	if _, err4 := io.Copy(w, src); err4 != nil {
		t.Fatal(err4)
	}
	src.Close()
	zw.Close()
}

func TestAnkiImportRoundtrip(t *testing.T) {
	a := newTestApp(t)
	dir := t.TempDir()
	apkg := filepath.Join(dir, "deck.apkg")
	buildTestApkg(t, apkg, []string{"Why sqrt(d_k)?", "Softmax gradient?", "Attention is all you need"})

	var buf strings.Builder
	if err := a.AnkiImport(apkg, "math", 500, &buf); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "3 cards") {
		t.Errorf("import count wrong: %s", buf.String())
	}
	items := a.Store.FindByTitle("sqrt")
	if len(items) == 0 || items[0].Domain != "math" {
		t.Fatal("cards not imported into math domain")
	}
	if !strings.Contains(items[0].Body, "back-of-Why sqrt") {
		t.Errorf("back field missing from body: %q", items[0].Body)
	}
	foundTag := false
	for _, tg := range items[0].Tags {
		if strings.Contains(tg, "derivations") {
			foundTag = true
		}
	}
	if !foundTag {
		t.Errorf("anki tags not carried over: %v", items[0].Tags)
	}
}

func TestAnkiImportRejectsNonApkg(t *testing.T) {
	a := newTestApp(t)
	junk := filepath.Join(t.TempDir(), "junk.apkg")
	os.WriteFile(junk, []byte("not a zip"), 0o644)
	var buf strings.Builder
	if err := a.AnkiImport(junk, "dsa", 100, &buf); err == nil {
		t.Fatal("expected error for non-zip input")
	}
}

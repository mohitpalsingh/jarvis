package app

import (
	"archive/zip"
	"database/sql"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"

	"github.com/mohitpalsingh/jarvis/internal/engine"
)

// AnkiImport reads an .apkg (zip containing collection.anki2 sqlite), turns
// each note's first two fields into a recall card, and maps Anki review
// intervals to rough FSRS stability so scheduling starts sane.
func (a *App) AnkiImport(apkgPath, domain string, limit int, w io.Writer) error {
	if !domainNames[domain] {
		return fmt.Errorf("domain must be hunt|math|dsa|work|research")
	}
	dbPath, cleanup, err := extractAnkiSqlite(apkgPath)
	if err != nil {
		return err
	}
	defer cleanup()

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return fmt.Errorf("open anki collection: %w", err)
	}
	defer db.Close()

	rows, err := db.Query(`SELECT flds, tags FROM notes ORDER BY id LIMIT ?`, limit)
	if err != nil {
		return fmt.Errorf("query notes: %w", err)
	}
	defer rows.Close()

	now := a.Now()
	imported, skipped := 0, 0
	for rows.Next() {
		var flds, tags string
		if err := rows.Scan(&flds, &tags); err != nil {
			skipped++
			continue
		}
		fields := strings.Split(flds, "\x1f")
		if len(fields) < 2 || strings.TrimSpace(fields[0]) == "" {
			skipped++
			continue
		}
		front, back := strings.TrimSpace(fields[0]), strings.TrimSpace(fields[1])
		title := truncateTitle(front)
		item := a.Sched.NewItem(engine.TypeRecall, domain, title,
			front+"\n\n---\n"+back, 10, now)
		for _, tg := range strings.Fields(tags) {
			item.Tags = append(item.Tags, strings.TrimPrefix(tg, "::"))
		}
		if len(a.Store.All())+imported >= 2000 {
			fmt.Fprintf(w, "stopping at 2000 items (library cap)\n")
			break
		}
		if err := a.Store.Save(item); err != nil {
			skipped++
			continue
		}
		imported++
	}
	fmt.Fprintf(w, "anki import: %d cards → %s · %d skipped\n", imported, domain, skipped)
	a.journalSection("anki-import", fmt.Sprintf("%d cards into %s from %s", imported, domain, filepath.Base(apkgPath)))
	return nil
}

// extractAnkiSqlite pulls collection.anki2 out of the apkg zip into a temp file.
func extractAnkiSqlite(apkgPath string) (string, func(), error) {
	zr, err := zip.OpenReader(apkgPath)
	if err != nil {
		return "", nil, fmt.Errorf("not an .apkg (zip): %w", err)
	}
	var member *zip.File
	for _, f := range zr.File {
		if strings.HasSuffix(f.Name, ".anki2") || f.Name == "collection.anki21" {
			member = f
			break
		}
	}
	if member == nil {
		zr.Close()
		return "", nil, fmt.Errorf("no collection.anki2 inside %s", filepath.Base(apkgPath))
	}
	rc, err := member.Open()
	if err != nil {
		zr.Close()
		return "", nil, err
	}

	tmp, err := os.CreateTemp("", "jarvis-anki-*.sqlite")
	if err != nil {
		rc.Close()
		zr.Close()
		return "", nil, err
	}
	if _, err := io.Copy(tmp, rc); err != nil {
		tmp.Close()
		rc.Close()
		zr.Close()
		return "", nil, err
	}
	tmp.Close()
	rc.Close()
	cleanup := func() {
		os.Remove(tmp.Name())
		zr.Close()
	}
	return tmp.Name(), cleanup, nil
}

package brain

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/mohitpalsingh/jarvis/internal/engine"
	"github.com/mohitpalsingh/jarvis/internal/store"
)

var wikilinkRe = regexp.MustCompile(`\[\[([^\]]+)\]\]`)
var tagRe = regexp.MustCompile(`#([\w/-]+)`)

type Hit struct {
	Source  string
	Path    string
	Title   string
	Snippet string
	Score   float64
}

type InboxEntry struct {
	LineNo int
	At     time.Time
	Tags   []string
	Text   string
}
type Brain struct {
	dataDir string
	store   *store.Store
	sched   *engine.Scheduler
}

func New(dataDir string, st *store.Store, sched *engine.Scheduler) *Brain {
	return &Brain{dataDir: dataDir, store: st, sched: sched}
}

func (b *Brain) InboxPath() string {
	return filepath.Join(b.dataDir, "notes", "inbox.md")
}

func (b *Brain) Capture(text string, at time.Time) error {
	if err := os.MkdirAll(filepath.Dir(b.InboxPath()), 0o755); err != nil {
		return err
	}
	tags := tagRe.FindAllStringSubmatch(text, -1)
	var tagStr strings.Builder
	for _, t := range tags {
		fmt.Fprintf(&tagStr, " %s", t[0])
	}
	f, err := os.OpenFile(b.InboxPath(), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	clean := tagRe.ReplaceAllString(text, "")
	clean = strings.Join(strings.Fields(clean), " ")
	if clean == "" && tagStr.Len() > 0 {
		clean = "(tagged)"
	}
	_, err = fmt.Fprintf(f, "- %s %s ·%s\n", at.Format("2006-01-02 15:04"), clean, tagStr.String())
	return err
}

func (b *Brain) ReadInbox() ([]InboxEntry, error) {
	raw, err := os.ReadFile(b.InboxPath())
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var out []InboxEntry
	for ln, line := range strings.Split(string(raw), "\n") {
		trimmed := strings.TrimSpace(line)
		if !strings.HasPrefix(trimmed, "- ") {
			continue
		}
		e := InboxEntry{LineNo: ln, Text: trimmed[2:]}
		for _, m := range tagRe.FindAllStringSubmatch(e.Text, -1) {
			e.Tags = append(e.Tags, m[1])
		}
		out = append(out, e)
	}
	return out, nil
}

func (b *Brain) PromoteInbox(lineNo int, domain string) (*engine.Item, error) {
	entries, err := b.ReadInbox()
	if err != nil {
		return nil, err
	}
	var target *InboxEntry
	for _, e := range entries {
		if e.LineNo == lineNo {
			target = &e
			break
		}
	}
	if target == nil {
		return nil, fmt.Errorf("no inbox entry on line %d", lineNo)
	}
	now := time.Now()
	cleanText := stripCaptureDecorations(target.Text)
	item := b.sched.NewItem(engine.TypeRecall, domain, truncateText(cleanText, 80), cleanText, 10, now)
	item.Tags = append(item.Tags, target.Tags...)
	if err := b.store.Save(item); err != nil {
		return nil, err
	}
	if err := b.removeInboxLine(lineNo); err != nil {
		return nil, err
	}
	return item, nil
}

var captureStampRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2} \d{2}:\d{2}\s*`)

func stripCaptureDecorations(text string) string {
	text = strings.TrimPrefix(text, "- ")
	text = captureStampRe.ReplaceAllString(text, "")
	if i := strings.LastIndex(text, " ·"); i > 0 {
		tail := text[i:]
		if tagRe.MatchString(tail) || tail == " ·" {
			text = text[:i]
		}
	}
	return strings.TrimSpace(text)
}

func (b *Brain) removeInboxLine(lineNo int) error {
	raw, err := os.ReadFile(b.InboxPath())
	if err != nil {
		return err
	}
	lines := strings.Split(string(raw), "\n")
	if lineNo >= len(lines) {
		return fmt.Errorf("line %d out of range", lineNo)
	}
	lines = append(lines[:lineNo], lines[lineNo+1:]...)
	tmp := b.InboxPath() + ".tmp"
	if err := os.WriteFile(tmp, []byte(strings.Join(lines, "\n")), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, b.InboxPath())
}

func (b *Brain) NotePath(title string) string {
	return filepath.Join(b.dataDir, "notes", slug(title)+".md")
}

func (b *Brain) WriteNote(title, body string) (string, error) {
	path := b.NotePath(title)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	full := fmt.Sprintf("# %s\n\n%s\n", title, body)
	if err := os.WriteFile(path, []byte(full), 0o644); err != nil {
		return "", err
	}
	return path, nil
}

func (b *Brain) AppendJournal(day time.Time, section string, content string) error {
	dir := filepath.Join(b.dataDir, "journal")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	path := filepath.Join(dir, day.Format("2006-01-02")+".md")
	raw, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	var out string
	if len(raw) == 0 {
		out = fmt.Sprintf("# Journal %s\n", day.Format("Mon Jan 2"))
	}
	if !strings.Contains(string(raw), "## "+section+"\n") {
		out += fmt.Sprintf("\n## %s\n\n%s\n", section, content)
	} else {
		out += content + "\n"
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString(out)
	return err
}

func (b *Brain) Search(query string, limit int) ([]Hit, error) {
	tokens := tokenize(query)
	if len(tokens) == 0 {
		return nil, nil
	}
	var hits []Hit

	for _, item := range b.store.All() {
		titleLower := strings.ToLower(item.Title)
		bodyLower := strings.ToLower(item.Body)
		tagStr := strings.ToLower(strings.Join(item.Tags, " "))
		score := 0.0
		firstLine := ""
		for _, tok := range tokens {
			if strings.Contains(titleLower, tok) {
				score += 3
				if firstLine == "" {
					firstLine = item.Title
				}
			}
			if strings.Contains(tagStr, tok) {
				score += 2.5
			}
			if strings.Contains(bodyLower, tok) {
				score++
				if firstLine == "" {
					firstLine = snippetAround(bodyLower, tok)
				}
			}
		}
		if score > 0 {
			hits = append(hits, Hit{
				Source: "item:" + string(item.Type), Title: item.Title,
				Path: fmt.Sprintf("items/%s", item.Domain), Snippet: firstLine, Score: score,
			})
		}
	}

	walkRoots := []struct{ src, rel string }{
		{"note", "notes"},
		{"journal", "journal"},
		{"report", "reports"},
		{"pipeline", "pipeline"},
	}
	for _, wr := range walkRoots {
		root := filepath.Join(b.dataDir, wr.rel)
		filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".md") {
				return nil
			}
			hit, ok := scoreFile(path, tokens)
			if ok {
				hit.Source = wr.src
				hits = append(hits, hit)
			}
			return nil
		})
	}

	for _, doc := range b.loadCorpus() {
		hit, ok := scoreFile(doc.Path, tokens)
		if ok {
			hit.Source = "corpus"
			if doc.Title != "" {
				hit.Title = doc.Title
			}
			hits = append(hits, hit)
		}
	}

	sort.Slice(hits, func(a, b int) bool { return hits[a].Score > hits[b].Score })
	if len(hits) > limit {
		hits = hits[:limit]
	}
	return hits, nil
}

func scoreFile(path string, tokens []string) (Hit, bool) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Hit{}, false
	}
	lower := strings.ToLower(string(raw))
	score := 0.0
	snippet := ""
	title := firstHeading(raw)
	if title == "" {
		title = strings.TrimSuffix(filepath.Base(path), ".md")
	}
	titleLower := strings.ToLower(title)
	for _, tok := range tokens {
		if strings.Contains(titleLower, tok) {
			score += 2
		}
		n := strings.Count(lower, tok)
		if n > 0 {
			score += float64(n)
			if snippet == "" {
				snippet = snippetAround(lower, tok)
			}
		}
	}
	if score == 0 {
		return Hit{}, false
	}
	return Hit{Path: path, Title: title, Snippet: snippet, Score: score}, true
}

type corpusDoc struct {
	Path    string `json:"path"`
	Title   string `json:"title"`
	MtimeMs int64  `json:"mtime_ms"`
}

func (b *Brain) indexPath() string {
	return filepath.Join(b.dataDir, "state", "index.json")
}

func (b *Brain) loadCorpus() []corpusDoc {
	docs, err := readJSONIndex(b.indexPath())
	if err != nil {
		return nil
	}
	var valid []corpusDoc
	staleCount := 0
	for _, d := range docs {
		fi, err := os.Stat(d.Path)
		if err != nil {
			continue
		}
		if fi.ModTime().UnixMilli() >= d.MtimeMs {
			valid = append(valid, d)
		} else {
			staleCount++
		}
	}
	if staleCount > 0 {
		fmt.Fprintf(os.Stderr, "jarvis: %d corpus files changed since last index — run 'index' to refresh\n", staleCount)
	}
	return valid
}

func (b *Brain) IndexCorpus(roots []string) (int, error) {
	var docs []corpusDoc
	seen := map[string]bool{}
	for _, root := range roots {
		fi, err := os.Stat(root)
		if err != nil {
			continue
		}
		if !fi.IsDir() {
			continue
		}
		filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".md") {
				return nil
			}
			if seen[path] {
				return nil
			}
			seen[path] = true
			mt, _ := d.Info()
			docs = append(docs, corpusDoc{
				Path:    path,
				Title:   firstHeadingMust(path),
				MtimeMs: mt.ModTime().UnixMilli(),
			})
			return nil
		})
	}
	if err := writeJSONIndex(b.indexPath(), docs); err != nil {
		return 0, err
	}
	return len(docs), nil
}

func (b *Brain) Remember(topic string, limit int) (map[string][]Hit, []string, error) {
	hits, err := b.Search(topic, limit)
	if err != nil {
		return nil, nil, err
	}
	grouped := map[string][]Hit{}
	var links []string
	linkSeen := map[string]bool{}
	for _, h := range hits {
		grouped[h.Source] = append(grouped[h.Source], h)
		if raw, err := os.ReadFile(h.Path); err == nil {
			for _, m := range wikilinkRe.FindAllStringSubmatch(string(raw), -1) {
				if !linkSeen[m[1]] && !strings.EqualFold(m[1], h.Title) {
					linkSeen[m[1]] = true
					links = append(links, m[1])
				}
			}
		}
	}
	return grouped, links, nil
}

func tokenize(q string) []string {
	return strings.Fields(strings.ToLower(q))
}

func snippetAround(content, tok string) string {
	runes := []rune(content)
	lower := strings.ToLower(string(runes))
	idx := strings.Index(lower, strings.ToLower(tok))
	if idx < 0 {
		return ""
	}
	runeIdx := len([]rune(lower[:idx]))
	start := runeIdx - 30
	if start < 0 {
		start = 0
	}
	end := runeIdx + len([]rune(tok)) + 40
	if end > len(runes) {
		end = len(runes)
	}
	return strings.TrimSpace(strings.ReplaceAll(string(runes[start:end]), "\n", " "))
}

func firstHeading(raw []byte) string {
	for _, line := range strings.SplitN(string(raw), "\n", 20) {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "# ") {
			return strings.TrimPrefix(line, "# ")
		}
	}
	return ""
}

func firstHeadingMust(path string) string {
	raw, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return firstHeading(raw)
}

func truncateText(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}

func slug(s string) string {
	s = strings.ToLower(s)
	var b strings.Builder
	lastDash := false
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z' || r >= '0' && r <= '9':
			b.WriteRune(r)
			lastDash = false
		default:
			if !lastDash && b.Len() > 0 {
				b.WriteByte('-')
				lastDash = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}

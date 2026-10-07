package store

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/mohitpalsingh/jarvis/internal/engine"
)

type Store struct {
	root  string
	items map[string]*engine.Item
	files map[string]string
	sched *engine.Scheduler
	bad   []BadFile
}

func Open(root string, sched *engine.Scheduler) (*Store, error) {
	s := &Store{
		root:  root,
		items: map[string]*engine.Item{},
		files: map[string]string{},
		sched: sched,
	}
	if err := os.MkdirAll(filepath.Join(s.root, "items"), 0o755); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Join(s.root, "state"), 0o755); err != nil {
		return nil, err
	}
	if err := s.loadAll(); err != nil {
		return nil, err
	}
	return s, nil
}

// Reload re-scans all item files from disk into the in-memory index,
// replacing current contents. Used after import/restore operations.
func (s *Store) Reload() error {
	s.items = map[string]*engine.Item{}
	s.files = map[string]string{}
	return s.loadAll()
}

func (s *Store) loadAll() error {
	domainsDir := filepath.Join(s.root, "items")
	entries, err := os.ReadDir(domainsDir)
	if err != nil {
		return err
	}
	for _, d := range entries {
		if !d.IsDir() {
			continue
		}
		domainDir := filepath.Join(domainsDir, d.Name())
		files, err := os.ReadDir(domainDir)
		if err != nil {
			return err
		}
		for _, f := range files {
			if f.IsDir() || !strings.HasSuffix(f.Name(), ".md") || strings.HasSuffix(f.Name(), ".tmp.md") {
				continue
			}
			path := filepath.Join(domainDir, f.Name())
			item, err := LoadItem(path)
			if err != nil {
				s.bad = append(s.bad, BadFile{Path: path, Err: err})
				fmt.Fprintf(os.Stderr, "jarvis: skipping unreadable item %s (%v)\n", path, err)
				continue
			}
			s.items[item.ID] = item
			s.files[item.ID] = path
		}
	}
	return nil
}

type itemDoc struct {
	ID            string     `yaml:"id"`
	Type          string     `yaml:"type"`
	Domain        string     `yaml:"domain"`
	Title         string     `yaml:"title"`
	Tags          []string   `yaml:"tags,omitempty"`
	EstMinutes    int        `yaml:"est_minutes,omitempty"`
	CreatedAt     time.Time  `yaml:"created"`
	Stability     float64    `yaml:"stability,omitempty"`
	Difficulty    float64    `yaml:"difficulty,omitempty"`
	Due           *time.Time `yaml:"due,omitempty"`
	ScheduledDays uint64     `yaml:"scheduled_days,omitempty"`
	ElapsedDays   uint64     `yaml:"elapsed_days,omitempty"`
	Reps          uint64     `yaml:"reps,omitempty"`
	Lapses        uint64     `yaml:"lapses,omitempty"`
	State         int8       `yaml:"fsrs_state,omitempty"`
	LastReview    *time.Time `yaml:"last_review,omitempty"`
	SLADue        *time.Time `yaml:"sla_due,omitempty"`
	EscalatedAt   *time.Time `yaml:"escalated_at,omitempty"`
	PeriodDays    int        `yaml:"period_days,omitempty"`
	Streak        int        `yaml:"streak,omitempty"`
	LastDone      *time.Time `yaml:"last_done,omitempty"`
	TargetDate    *time.Time `yaml:"target_date,omitempty"`
	CompletedAt   *time.Time `yaml:"completed_at,omitempty"`
}

func itemToDoc(i *engine.Item) itemDoc {
	var due *time.Time
	if !i.Due.IsZero() {
		t := i.Due
		due = &t
	}
	return itemDoc{
		ID: i.ID, Type: string(i.Type), Domain: i.Domain, Title: i.Title,
		Tags: i.Tags, EstMinutes: i.EstMinutes, CreatedAt: i.CreatedAt,
		Stability: i.Stability, Difficulty: i.Difficulty, Due: due,
		ScheduledDays: i.ScheduledDays, ElapsedDays: i.ElapsedDays,
		Reps: i.Reps, Lapses: i.Lapses, State: i.State, LastReview: i.LastReview,
		SLADue:     i.SLADue,
		PeriodDays: i.PeriodDays, Streak: i.Streak, LastDone: i.LastDone,
		TargetDate: i.TargetDate, CompletedAt: i.CompletedAt,
	}
}

func normalizeLocal(t time.Time) time.Time {
	if t.IsZero() {
		return t
	}
	local := t.In(time.Local)
	y, m, d := local.Date()
	return time.Date(y, m, d, t.Hour(), t.Minute(), t.Second(), 0, time.Local)
}

func docToItem(d itemDoc) (*engine.Item, error) {
	t, err := engine.ParseItemType(d.Type)
	if err != nil {
		return nil, err
	}
	i := &engine.Item{
		ID: d.ID, Type: t, Domain: d.Domain, Title: d.Title,
		Tags: d.Tags, EstMinutes: d.EstMinutes, CreatedAt: normalizeLocal(d.CreatedAt),
		Stability: d.Stability, Difficulty: d.Difficulty,
		ScheduledDays: d.ScheduledDays, ElapsedDays: d.ElapsedDays,
		Reps: d.Reps, Lapses: d.Lapses, State: d.State,
		SLADue:      normalizePtr(d.SLADue),
		LastReview:  normalizePtr(d.LastReview),
		LastDone:    normalizePtr(d.LastDone),
		TargetDate:  normalizePtr(d.TargetDate),
		CompletedAt: normalizePtr(d.CompletedAt),
	}
	if d.Due != nil {
		norm := normalizeLocal(*d.Due)
		if isDateOnly(*d.Due) {
			i.Due = norm
		} else {
			i.Due = *d.Due
		}
	} else {
		i.Due = time.Time{}
	}
	return i, nil
}

func isDateOnly(t time.Time) bool {
	return t.Location() == time.UTC && t.Hour() == 0 && t.Minute() == 0 && t.Second() == 0
}

func normalizePtr(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	if isDateOnly(*t) {
		n := normalizeLocal(*t)
		return &n
	}
	return t
}

func LoadItem(path string) (*engine.Item, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	content := string(raw)
	if !strings.HasPrefix(content, "---\n") {
		return nil, fmt.Errorf("missing frontmatter")
	}
	parts := strings.SplitN(content[4:], "\n---\n", 2)
	if len(parts) != 2 {
		return nil, fmt.Errorf("unterminated frontmatter")
	}
	var doc itemDoc
	if err := yaml.Unmarshal([]byte(parts[0]), &doc); err != nil {
		return nil, fmt.Errorf("frontmatter: %w", err)
	}
	item, err := docToItem(doc)
	if err != nil {
		return nil, err
	}
	item.Body = strings.TrimLeft(parts[1], "\n")
	return item, nil
}

func (s *Store) itemPath(i *engine.Item) string {
	name := fmt.Sprintf("%s-%s.md", i.ID, slugify(i.Title))
	return filepath.Join(s.root, "items", i.Domain, name)
}

func (s *Store) Save(item *engine.Item) error {
	doc := itemToDoc(item)
	fm, err := yaml.Marshal(doc)
	if err != nil {
		return err
	}
	path := s.itemPath(item)
	if old, ok := s.files[item.ID]; ok && old != path {
		os.Remove(old)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	full := fmt.Sprintf("---\n%s---\n\n%s", fm, item.Body)
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(full), 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		return err
	}
	s.items[item.ID] = item
	s.files[item.ID] = path
	return nil
}

func (s *Store) Get(id string) (*engine.Item, bool) {
	i, ok := s.items[id]
	return i, ok
}

func (s *Store) All() []*engine.Item {
	out := make([]*engine.Item, 0, len(s.items))
	for _, i := range s.items {
		out = append(out, i)
	}
	sort.Slice(out, func(a, b int) bool { return out[a].CreatedAt.Before(out[b].CreatedAt) })
	return out
}

func (s *Store) ByDomain(domain string) []*engine.Item {
	var out []*engine.Item
	for _, i := range s.All() {
		if i.Domain == domain {
			out = append(out, i)
		}
	}
	return out
}

// Delete removes an item from disk and the in-memory index.
func (s *Store) Delete(id string) error {
	path, ok := s.files[id]
	if !ok {
		return fmt.Errorf("unknown item %s", id)
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	delete(s.items, id)
	delete(s.files, id)
	return nil
}

// BadFiles returns the item files that failed to parse during Open.
func (s *Store) BadFiles() []BadFile { return s.bad }

// ForgetBad drops a quarantined/repaired path from the bad-file list.
func (s *Store) ForgetBad(path string) {
	out := s.bad[:0]
	for _, b := range s.bad {
		if b.Path != path {
			out = append(out, b)
		}
	}
	s.bad = out
}

const maxFuzzyMatches = 5

func (s *Store) FindByTitle(query string) []*engine.Item {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return nil
	}
	type scored struct {
		item  *engine.Item
		score float64
	}
	var matches []scored
	for _, i := range s.items {
		title := strings.ToLower(i.Title)
		var sc float64
		switch {
		case title == q:
			sc = 100
		case strings.Contains(title, q):
			sc = 60 + float64(len(q))/float64(len(title)+1)*20
		case titleContainsTokens(title, q):
			sc = 40 + tokenOverlap(title, q)
		default:
			sc = tokenOverlap(title, q)
		}
		if sc > 15 {
			matches = append(matches, scored{i, sc})
		}
	}
	sort.Slice(matches, func(a, b int) bool { return matches[a].score > matches[b].score })
	if len(matches) > maxFuzzyMatches {
		matches = matches[:maxFuzzyMatches]
	}
	out := make([]*engine.Item, 0, len(matches))
	for _, m := range matches {
		out = append(out, m.item)
	}
	return out
}

func titleContainsTokens(title, query string) bool {
	tokens := strings.Fields(query)
	for _, tok := range tokens {
		if strings.Contains(title, tok) {
			return true
		}
	}
	return false
}

func tokenOverlap(title, query string) float64 {
	qTokens := strings.Fields(query)
	titleTokens := strings.Fields(title)
	titleSet := map[string]bool{}
	for _, tt := range titleTokens {
		titleSet[strings.Trim(tt, "()-—:,")] = true
	}
	hits := 0
	for _, qt := range qTokens {
		if titleSet[strings.Trim(qt, "()-—:,")] {
			hits++
		}
	}
	if len(qTokens) == 0 {
		return 0
	}
	return float64(hits) / float64(len(qTokens)) * 35
}

func slugify(s string) string {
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
	out := strings.Trim(b.String(), "-")
	if len(out) > 48 {
		out = out[:48]
	}
	return out
}

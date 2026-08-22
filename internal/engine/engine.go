package engine

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"math"
	"sort"
	"time"

	fsrs "github.com/open-spaced-repetition/go-fsrs"
)

type ItemType string

const (
	TypeRecall    ItemType = "recall"
	TypeRedo      ItemType = "redo"
	TypeSLA       ItemType = "sla"
	TypeCadence   ItemType = "cadence"
	TypeMilestone ItemType = "milestone"
)

type Grade int

const (
	GradeAgain Grade = 1
	GradeHard  Grade = 2
	GradeGood  Grade = 3
	GradeEasy  Grade = 4
)

var AllTypes = []ItemType{TypeRecall, TypeRedo, TypeSLA, TypeCadence, TypeMilestone}

func ParseItemType(s string) (ItemType, error) {
	for _, t := range AllTypes {
		if string(t) == s {
			return t, nil
		}
	}
	return "", fmt.Errorf("unknown item type %q (want recall|redo|sla|cadence|milestone)", s)
}

func (t ItemType) IsSRS() bool { return t == TypeRecall || t == TypeRedo }

type Item struct {
	ID         string    `yaml:"id"`
	Type       ItemType  `yaml:"type"`
	Domain     string    `yaml:"domain"`
	Title      string    `yaml:"title"`
	Body       string    `yaml:"-"`
	Tags       []string  `yaml:"tags,omitempty"`
	EstMinutes int       `yaml:"est_minutes"`
	CreatedAt  time.Time `yaml:"created"`

	Stability     float64    `yaml:"stability,omitempty"`
	Difficulty    float64    `yaml:"difficulty,omitempty"`
	Due           time.Time  `yaml:"due,omitempty"`
	ScheduledDays uint64     `yaml:"scheduled_days,omitempty"`
	ElapsedDays   uint64     `yaml:"elapsed_days,omitempty"`
	Reps          uint64     `yaml:"reps,omitempty"`
	Lapses        uint64     `yaml:"lapses,omitempty"`
	State         int8       `yaml:"fsrs_state,omitempty"`
	LastReview    *time.Time `yaml:"last_review,omitempty"`

	SLADue *time.Time `yaml:"sla_due,omitempty"`

	PeriodDays int        `yaml:"period_days,omitempty"`
	Streak     int        `yaml:"streak,omitempty"`
	LastDone   *time.Time `yaml:"last_done,omitempty"`

	TargetDate  *time.Time `yaml:"target_date,omitempty"`
	CompletedAt *time.Time `yaml:"completed_at,omitempty"`
}

func (i *Item) IsSRS() bool { return i.Type.IsSRS() }

func (i *Item) IsDone() bool {
	if i.CompletedAt != nil {
		return true
	}
	return false
}

func (i *Item) DueAt() time.Time {
	switch i.Type {
	case TypeSLA:
		if i.SLADue != nil {
			return *i.SLADue
		}
	case TypeMilestone:
		if i.TargetDate != nil {
			return *i.TargetDate
		}
	default:
		return i.Due
	}
	return time.Time{}
}

func (i *Item) Overdue(now time.Time) bool {
	if i.IsDone() {
		return false
	}
	if i.IsSRS() {
		return !i.Due.IsZero() && i.Due.Before(now) && i.Reps > 0
	}
	d := i.DueAt()
	return !d.IsZero() && d.Before(now)
}

func (i *Item) ToCard() fsrs.Card {
	c := fsrs.NewCard()
	c.Stability = i.Stability
	c.Difficulty = i.Difficulty
	c.Due = i.Due
	c.ScheduledDays = i.ScheduledDays
	c.ElapsedDays = i.ElapsedDays
	c.Reps = i.Reps
	c.Lapses = i.Lapses
	c.State = fsrs.State(i.State)
	if i.LastReview != nil {
		c.LastReview = *i.LastReview
	}
	return c
}

func (i *Item) FromCard(c fsrs.Card) {
	i.Stability = c.Stability
	i.Difficulty = c.Difficulty
	i.Due = c.Due
	i.ScheduledDays = c.ScheduledDays
	i.ElapsedDays = c.ElapsedDays
	i.Reps = c.Reps
	i.Lapses = c.Lapses
	i.State = int8(c.State)
	lr := c.LastReview
	i.LastReview = &lr
}

func NewID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

const decay = -0.5

func factor() float64 { return math.Pow(0.9, 1/decay) - 1 }

type Scheduler struct {
	retention     map[string]float64
	params        map[string]*fsrs.Parameters
	weights       *fsrs.Weights
	domainWeights map[string]fsrs.Weights
}

func NewScheduler(retention map[string]float64) *Scheduler {
	s := &Scheduler{retention: map[string]float64{}, params: map[string]*fsrs.Parameters{}}
	for domain, r := range retention {
		s.retention[domain] = r
	}
	return s
}

// SetWeights overrides the default FSRS weights globally (from the optimizer)
// and invalidates cached per-domain parameters.
func (s *Scheduler) SetWeights(w fsrs.Weights) {
	s.weights = &w
	s.params = map[string]*fsrs.Parameters{}
}

// SetDomainWeights pins fitted weights for one domain only; it wins over both
// defaults and the global fit for that domain's items (math vs dsa genuinely
// have different memory profiles). Invalidates that domain's cached params.
func (s *Scheduler) SetDomainWeights(domain string, w fsrs.Weights) {
	if s.domainWeights == nil {
		s.domainWeights = map[string]fsrs.Weights{}
	}
	s.domainWeights[domain] = w
	delete(s.params, domain)
}

// DomainWeights reports whether domain-specific weights are active.
func (s *Scheduler) DomainWeights(domain string) (fsrs.Weights, bool) {
	w, ok := s.domainWeights[domain]
	return w, ok
}

func (s *Scheduler) HasCustomWeights() bool { return s.weights != nil }

func (s *Scheduler) CustomWeights() (fsrs.Weights, bool) {
	if s.weights == nil {
		return fsrs.Weights{}, false
	}
	return *s.weights, true
}

func (s *Scheduler) paramsFor(domain string) *fsrs.Parameters {
	if p, ok := s.params[domain]; ok {
		return p
	}
	p := fsrs.DefaultParam()
	if r, ok := s.retention[domain]; ok && r > 0.5 && r < 1.0 {
		p.RequestRetention = r
	}
	switch {
	case s.domainWeights != nil:
		if w, ok := s.domainWeights[domain]; ok {
			p.W = w
		} else if s.weights != nil {
			p.W = *s.weights
		}
	case s.weights != nil:
		p.W = *s.weights
	}
	s.params[domain] = &p
	return s.params[domain]
}

func (s *Scheduler) RetentionFor(domain string) float64 {
	if r, ok := s.retention[domain]; ok {
		return r
	}
	return 0.90
}

func (s *Scheduler) NewItem(t ItemType, domain, title, body string, est int, now time.Time) *Item {
	item := &Item{
		ID:         NewID(),
		Type:       t,
		Domain:     domain,
		Title:      title,
		Body:       body,
		Tags:       []string{},
		EstMinutes: est,
		CreatedAt:  now,
	}
	if t.IsSRS() {
		item.FromCard(fsrs.NewCard())
	}
	return item
}

func (s *Scheduler) Review(item *Item, g Grade, now time.Time) error {
	if !item.IsSRS() {
		return fmt.Errorf("item %s is %s, not reviewable", item.ID, item.Type)
	}
	card := item.ToCard()
	info := s.paramsFor(item.Domain).Repeat(card, now)
	item.FromCard(info[fsrs.Rating(g)].Card)
	return nil
}

func (s *Scheduler) Retrievability(item *Item, now time.Time) (float64, bool) {
	if !item.IsSRS() || item.LastReview == nil || item.Stability <= 0 {
		return 0, false
	}
	elapsed := now.Sub(*item.LastReview).Hours() / 24
	if elapsed < 0 {
		elapsed = 0
	}
	r := math.Pow(1+factor()*elapsed/item.Stability, decay)
	if r > 1 {
		r = 1
	}
	return r, true
}

func (s *Scheduler) DecayForecast(item *Item, threshold float64, now time.Time) (time.Time, bool) {
	if !item.IsSRS() || item.Stability <= 0 {
		return time.Time{}, false
	}
	if threshold >= 1 {
		threshold = 0.99
	}
	t := item.Stability * (math.Pow(threshold, 1/decay) - 1) / factor()
	if item.LastReview == nil {
		return now.Add(time.Duration(t * 24 * float64(time.Hour))), true
	}
	return item.LastReview.Add(time.Duration(t * 24 * float64(time.Hour))), true
}

func (s *Scheduler) Complete(item *Item, now time.Time) error {
	switch item.Type {
	case TypeSLA:
		if item.SLADue == nil {
			return fmt.Errorf("sla item %s has no due date", item.ID)
		}
		t := now
		item.CompletedAt = &t
	case TypeCadence:
		if item.PeriodDays <= 0 {
			return fmt.Errorf("cadence item %s has no period", item.ID)
		}
		if item.LastDone != nil {
			if sameDay(*item.LastDone, now) {
				return nil
			}
			gap := calendarDaysBetween(*item.LastDone, now)
			if gap > item.PeriodDays+cadenceGraceDays {
				item.Streak = 1
			} else {
				item.Streak++
			}
		} else {
			item.Streak = 1
		}
		t := now
		item.LastDone = &t
	case TypeMilestone:
		if item.TargetDate == nil {
			return fmt.Errorf("milestone item %s has no target date", item.ID)
		}
		t := now
		item.CompletedAt = &t
	default:
		return fmt.Errorf("item %s is %s; use review grading instead", item.ID, item.Type)
	}
	return nil
}

type SLAStatus struct {
	Item         *Item
	Overdue      bool
	HoursOverdue float64
	DueToday     bool
}

func (x SLAStatus) Tier() int {
	switch {
	case x.Overdue && x.HoursOverdue >= 24:
		return 3
	case x.Overdue:
		return 2
	case x.DueToday:
		return 1
	}
	return 0
}

type QueueEntry struct {
	Item   *Item
	Reason string
	Slips  bool
}

type CadenceStatus struct {
	Item     *Item
	DueToday bool
	Broken   bool
	DaysLate int
}

type MilestoneStatus struct {
	Item     *Item
	DaysLeft int
	Overdue  bool
}

type Snapshot struct {
	Now           time.Time
	BudgetMinutes int
	UsedMinutes   int

	SLAs       []SLAStatus
	Queue      []QueueEntry
	Slipped    []QueueEntry
	Cadences   []CadenceStatus
	Milestones []MilestoneStatus
	Upcoming   []*Item
}

func (s *Scheduler) BuildSnapshot(items []*Item, now time.Time, budgetMinutes int) *Snapshot {
	snap := &Snapshot{Now: now, BudgetMinutes: budgetMinutes}

	var slas []*Item
	type dueSRS struct {
		item *Item
		r    float64
	}
	var dueSRIs []dueSRS
	var upcoming []dueSRS

	for _, it := range items {
		if it.IsDone() {
			continue
		}
		switch it.Type {
		case TypeSLA:
			slas = append(slas, it)
		case TypeRecall, TypeRedo:
			due := it.Due
			if due.IsZero() {
				due = it.CreatedAt
			}
			daysOver := now.Sub(due).Hours() / 24
			r, ok := s.Retrievability(it, now)
			if !ok {
				r = 1
			}
			if daysOver >= 0 {
				dueSRIs = append(dueSRIs, dueSRS{it, r - daysOver*0.01})
			} else if -daysOver <= 3 {
				upcoming = append(upcoming, dueSRS{it, r})
			}
		}
	}

	sort.Slice(slas, func(a, b int) bool { return slas[a].DueAt().Before(slas[b].DueAt()) })
	for _, it := range slas {
		st := SLAStatus{Item: it}
		due := it.DueAt()
		st.Overdue = due.Before(now)
		if st.Overdue {
			st.HoursOverdue = now.Sub(due).Hours()
		}
		st.DueToday = sameDay(due, now)
		snap.SLAs = append(snap.SLAs, st)
	}

	sort.Slice(dueSRIs, func(a, b int) bool { return dueSRIs[a].r < dueSRIs[b].r })
	used := 0
	for _, d := range dueSRIs {
		mins := d.item.EstMinutes
		if mins <= 0 {
			mins = 10
		}
		e := QueueEntry{Item: d.item}
		if d.item.Reps == 0 {
			e.Reason = "new"
		} else if d.item.Overdue(now) {
			e.Reason = "overdue"
		} else {
			e.Reason = "due"
		}
		if used+mins > budgetMinutes && used > 0 {
			e.Slips = true
			snap.Slipped = append(snap.Slipped, e)
			continue
		}
		used += mins
		snap.Queue = append(snap.Queue, e)
	}
	snap.UsedMinutes = used

	sort.Slice(upcoming, func(a, b int) bool { return upcoming[a].item.Due.Before(upcoming[b].item.Due) })
	for _, u := range upcoming {
		snap.Upcoming = append(snap.Upcoming, u.item)
	}

	for _, it := range items {
		if it.IsDone() {
			continue
		}
		switch it.Type {
		case TypeCadence:
			st := CadenceStatus{Item: it}
			if it.LastDone == nil {
				st.DueToday = true
				st.DaysLate = calendarDaysBetween(it.CreatedAt, now)
			} else {
				next := it.LastDone.Add(time.Duration(it.PeriodDays) * 24 * time.Hour)
				if !now.Before(next) && !sameDay(next, now) {
					st.DueToday = true
					st.DaysLate = calendarDaysBetween(next, now)
				} else if sameDay(next, now) {
					st.DueToday = true
				}
			}
			if st.DaysLate > cadenceGraceDays {
				st.Broken = true
			}
			snap.Cadences = append(snap.Cadences, st)
		case TypeMilestone:
			days := int(it.DueAt().Sub(now).Hours() / 24)
			if it.DueAt().Before(now) && !sameDay(it.DueAt(), now) {
				snap.Milestones = append(snap.Milestones, MilestoneStatus{Item: it, DaysLeft: days, Overdue: true})
			} else {
				snap.Milestones = append(snap.Milestones, MilestoneStatus{Item: it, DaysLeft: days})
			}
		}
	}
	sort.Slice(snap.Milestones, func(a, b int) bool {
		return snap.Milestones[a].Item.DueAt().Before(snap.Milestones[b].Item.DueAt())
	})
	return snap
}

const cadenceGraceDays = 1

func calendarDaysBetween(from, to time.Time) int {
	fy, fm, fd := from.Date()
	ty, tm, td := to.Date()
	f := time.Date(fy, fm, fd, 0, 0, 0, 0, from.Location())
	t := time.Date(ty, tm, td, 0, 0, 0, 0, to.Location())
	return int(t.Sub(f).Hours() / 24)
}

func sameDay(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}

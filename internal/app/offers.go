package app

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Offer models an Indian tech offer: all figures in LPA (₹ lakhs per annum).
type Offer struct {
	Company   string  `json:"company"`
	Base      float64 `json:"base_lpa"`
	Bonus     float64 `json:"bonus_lpa"`     // annual, cash
	RSU       float64 `json:"rsu_per_year"`  // annualized vest value
	JoinBonus float64 `json:"joining_bonus"` // one-time
	Location  string  `json:"location,omitempty"`
}

func (a *App) offersPath() string {
	return filepath.Join(a.Cfg.DataDir, "state", "offers.json")
}

func (a *App) loadOffers() []Offer {
	raw, err := os.ReadFile(a.offersPath())
	if err != nil {
		return nil
	}
	var out []Offer
	json.Unmarshal(raw, &out)
	return out
}

func (a *App) saveOffers(offers []Offer) error {
	b, err := json.MarshalIndent(offers, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(a.offersPath()), 0o755); err != nil {
		return err
	}
	tmp := a.offersPath() + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, a.offersPath())
}

func (o Offer) Year1() float64 { return o.Base + o.Bonus + o.JoinBonus }
func (o Offer) Year2() float64 { return o.Base + o.Bonus + o.RSU }

// Effective annual comp: Y1 includes joining bonus; steady-state = base+bonus+RSU.
func (o Offer) TotalComp() float64 { return o.Year2() }

// InHandMonthly approximates monthly take-home in ₹: new-regime style flat
// deduction of ~18% for tax+PF on cash components; RSU taxed as income at vest.
func (o Offer) InHandMonthly() float64 {
	cash := o.Base + o.Bonus
	net := cash * 0.82
	return net * 100000 / 12
}

// OfferAdd parses "company base bonus rsu [join] [loc]" and stores it.
func (a *App) OfferAdd(args string, w io.Writer) error {
	fields := strings.Fields(args)
	if len(fields) < 4 {
		return fmt.Errorf("usage: offer add <company> <base> <bonus> <rsu> [joinbonus] [location]")
	}
	nums := make([]float64, 4)
	for i := 0; i < 4 && i+1 < len(fields); i++ {
		if _, err := fmt.Sscanf(fields[i+1], "%f", &nums[i]); err != nil {
			return fmt.Errorf("%q is not a number", fields[i+1])
		}
	}
	o := Offer{Company: fields[0], Base: nums[0], Bonus: nums[1], RSU: nums[2]}
	if len(fields) > 5 {
		fmt.Sscanf(fields[5], "%f", &o.JoinBonus)
	}
	if len(fields) > 6 {
		o.Location = fields[6]
	}
	offers := a.loadOffers()
	replaced := false
	for i := range offers {
		if strings.EqualFold(offers[i].Company, o.Company) {
			offers[i] = o
			replaced = true
		}
	}
	if !replaced {
		offers = append(offers, o)
	}
	if err := a.saveOffers(offers); err != nil {
		return err
	}
	fmt.Fprintf(w, "%s · y1 %.1f LPA · steady %.1f LPA · in-hand ≈ ₹%.1fL/mo\n",
		o.Company, o.Year1(), o.TotalComp(), o.InHandMonthly()/100000)
	a.journalSection("offer", fmt.Sprintf("%s steady %.1f LPA", o.Company, o.TotalComp()))
	return nil
}

// OffersCompare renders a ranked comparison table with negotiation deltas.
func (a *App) OffersCompare(w io.Writer) error {
	offers := a.loadOffers()
	if len(offers) == 0 {
		fmt.Fprintln(w, "no offers recorded — 'offer add <company> <base> <bonus> <rsu>'")
		return nil
	}
	sort.Slice(offers, func(i, j int) bool { return offers[i].TotalComp() > offers[j].TotalComp() })
	best := offers[0]
	fmt.Fprintf(w, "OFFERS (ranked by steady-state comp)\n")
	fmt.Fprintf(w, " %-14s %7s %7s %7s %9s %9s\n", "company", "base", "bonus", "rsu/yr", "steady", "y1")
	for _, o := range offers {
		fmt.Fprintf(w, " %-14s %7.1f %7.1f %7.1f %8.1fL %8.1fL\n",
			o.Company, o.Base, o.Bonus, o.RSU, o.TotalComp(), o.Year1())
	}
	top := best.TotalComp()
	fmt.Fprintln(w)
	for _, o := range offers[1:] {
		gap := top - o.TotalComp()
		pct := gap / o.TotalComp() * 100
		fmt.Fprintf(w, " ⚡ leverage: %s is %.1fL (%.0f%%) behind %s — ask them to close this\n",
			o.Company, gap, pct, best.Company)
	}
	fmt.Fprintf(w, " leader: %s at %.1f LPA steady (in-hand ≈ ₹%.2fL/mo)\n",
		best.Company, top, best.InHandMonthly()/100000)
	return nil
}

package sync

import (
	"fmt"
	"strings"
	"time"
)

type CalendarEvent struct {
	Summary string
	Start   time.Time
	End     time.Time
}

// ParseICS handles the subset of RFC 5545 that calendar exports actually use:
// folded lines, VEVENT blocks (nested components like VALARM are ignored),
// DATE and DATE-TIME DTSTART/DTEND values, TZID-qualified and floating times.
func ParseICS(raw string) ([]CalendarEvent, error) {
	unfolded := unfoldLines(strings.ReplaceAll(raw, "\r\n", "\n"))
	var events []CalendarEvent
	var cur *CalendarEvent
	nested := 0
	for _, line := range unfolded {
		name, params, value := splitICalLine(line)
		switch name {
		case "BEGIN":
			if strings.EqualFold(value, "VEVENT") && cur == nil {
				cur = &CalendarEvent{}
			} else if cur != nil {
				nested++
			}
		case "END":
			if strings.EqualFold(value, "VEVENT") && cur != nil {
				if nested > 0 {
					nested--
				} else {
					events = append(events, *cur)
					cur = nil
				}
			}
		case "SUMMARY":
			if cur != nil && nested == 0 {
				cur.Summary = unescapeICalText(value)
			}
		case "DTSTART":
			if cur != nil && nested == 0 {
				t, err := parseICalDate(value, params["TZID"])
				if err != nil {
					return nil, fmt.Errorf("DTSTART %q: %w", value, err)
				}
				cur.Start = t
			}
		case "DTEND":
			if cur != nil && nested == 0 {
				t, err := parseICalDate(value, params["TZID"])
				if err != nil {
					return nil, fmt.Errorf("DTEND %q: %w", value, err)
				}
				cur.End = t
			}
		}
	}
	return events, nil
}

func unfoldLines(s string) []string {
	var out []string
	for _, line := range strings.Split(s, "\n") {
		if len(line) > 0 && (line[0] == ' ' || line[0] == '\t') && len(out) > 0 {
			out[len(out)-1] += line[1:]
			continue
		}
		out = append(out, line)
	}
	return out
}

func splitICalLine(line string) (string, map[string]string, string) {
	i := strings.IndexByte(line, ':')
	if i < 0 {
		return "", nil, ""
	}
	namePart := line[:i]
	value := line[i+1:]
	params := map[string]string{}
	parts := strings.Split(namePart, ";")
	name := strings.ToUpper(parts[0])
	for _, p := range parts[1:] {
		if eq := strings.IndexByte(p, '='); eq > 0 {
			params[strings.ToUpper(p[:eq])] = p[eq+1:]
		}
	}
	return name, params, value
}

var icalLayoutsUTC = []string{"20060102T150405Z"}
var icalLayoutsLocal = []string{"20060102T150405"}

func parseICalDate(value string, tzid string) (time.Time, error) {
	value = strings.TrimSpace(value)
	if t, err := time.Parse(icalLayoutsUTC[0], value); err == nil {
		return t.UTC(), nil
	}
	if tzid != "" {
		loc, err := time.LoadLocation(tzid)
		if err == nil {
			if t, err := time.ParseInLocation(icalLayoutsLocal[0], value, loc); err == nil {
				return t, nil
			}
		}
	}
	for _, layout := range append(icalLayoutsLocal, "20060102") {
		if t, err := time.ParseInLocation(layout, value, time.Local); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("unrecognized date format")
}

func unescapeICalText(s string) string {
	r := strings.NewReplacer(`\,`, ",", `\;`, ";", `\n`, "\n", `\N`, "\n", `\\`, "\\")
	return r.Replace(s)
}

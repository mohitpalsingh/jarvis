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
// folded lines, VEVENT blocks, DATE and DATE-TIME DTSTART/DTEND values.
func ParseICS(raw string) ([]CalendarEvent, error) {
	unfolded := unfoldLines(strings.ReplaceAll(raw, "\r\n", "\n"))
	var events []CalendarEvent
	var cur *CalendarEvent
	for _, line := range unfolded {
		name, value := splitICalLine(line)
		switch name {
		case "BEGIN":
			if strings.EqualFold(value, "VEVENT") && cur == nil {
				cur = &CalendarEvent{}
			}
		case "END":
			if strings.EqualFold(value, "VEVENT") && cur != nil {
				events = append(events, *cur)
				cur = nil
			}
		case "SUMMARY":
			if cur != nil {
				cur.Summary = unescapeICalText(value)
			}
		case "DTSTART":
			if cur != nil {
				t, err := parseICalDate(value)
				if err != nil {
					return nil, fmt.Errorf("DTSTART %q: %w", value, err)
				}
				cur.Start = t
			}
		case "DTEND":
			if cur != nil {
				t, err := parseICalDate(value)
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

func splitICalLine(line string) (string, string) {
	i := strings.IndexByte(line, ':')
	if i < 0 {
		return "", ""
	}
	namePart := line[:i]
	if j := strings.IndexByte(namePart, ';'); j >= 0 {
		namePart = namePart[:j]
	}
	return strings.ToUpper(namePart), line[i+1:]
}

var icalLayouts = []string{
	"20060102T150405Z",
	"20060102T150405",
	"20060102",
}

func parseICalDate(value string) (time.Time, error) {
	value = strings.TrimSpace(value)
	for _, layout := range icalLayouts {
		if t, err := time.Parse(layout, value); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("unrecognized date format")
}

func unescapeICalText(s string) string {
	r := strings.NewReplacer(`\,`, ",", `\;`, ";", `\n`, "\n", `\N`, "\n", `\\`, "\\")
	return r.Replace(s)
}

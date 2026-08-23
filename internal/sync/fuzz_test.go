package sync

import (
	"testing"
)

// FuzzParseICS ensures the calendar parser never panics on hostile input.
func FuzzParseICS(f *testing.F) {
	f.Add("BEGIN:VEVENT\r\nDTSTART:20260824T103000Z\r\nSUMMARY:x\r\nEND:VEVENT")
	f.Add("BEGIN:VEVENT\nDTSTART;TZID=Asia/Kolkata:20260823T0900\nEND:VEVENT")
	f.Add("BEGIN:VEVENT\nDTSTART:garbage\nSUMMARY:y\nEND:VEVENT")
	f.Add(string([]byte{0xff, 0xfe, '\n'}))
	f.Add("")
	f.Fuzz(func(t *testing.T, data string) {
		_, _ = ParseICS(data)
	})
}

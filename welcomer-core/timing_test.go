package welcomer

import (
	"strings"
	"testing"
)

func TestTimingString(t *testing.T) {
	timing := &Timing{
		entries: []TimingEntry{
			{Name: "database", Value: 12},
			{Name: "render", Value: 3},
		},
	}

	if got, want := timing.String(), "database;dur=12,render;dur=3"; got != want {
		t.Errorf("Timing.String() = %q, want %q", got, want)
	}

	if got := (&Timing{}).String(); got != "" {
		t.Errorf("empty Timing.String() = %q, want empty string", got)
	}
}

func TestTimingTrack(t *testing.T) {
	timing := NewTiming()
	timing.Track("first")
	timing.Track("second")

	if len(timing.entries) != 2 {
		t.Fatalf("Track() added %d entries, want 2", len(timing.entries))
	}
	if got := strings.Join([]string{timing.entries[0].Name, timing.entries[1].Name}, ","); got != "first,second" {
		t.Errorf("tracked entry names = %q, want %q", got, "first,second")
	}
	for _, entry := range timing.entries {
		if entry.Value < 0 {
			t.Errorf("Track(%q) recorded negative duration %d", entry.Name, entry.Value)
		}
	}
}

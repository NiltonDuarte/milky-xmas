package core

import (
	"testing"
	"time"
)

func TestRandomEventsOpenUntilTheEnd(t *testing.T) {
	end := time.Date(2026, time.December, 26, 5, 0, 0, 0, time.UTC)
	for _, step := range []struct {
		name string
		end  time.Time
		now  time.Time
		want bool
	}{
		{"no end never stops", time.Time{}, end.AddDate(5, 0, 0), true},
		{"a second before", end, end.Add(-time.Second), true},
		{"at the end", end, end, false},
		{"after the end", end, end.Add(time.Hour), false},
	} {
		if got := RandomEventsOpen(step.end, step.now); got != step.want {
			t.Errorf("%s: open = %v, want %v", step.name, got, step.want)
		}
	}
}

func TestGrinchDoesNotAppearByItselfAfterTheEnd(t *testing.T) {
	end := time.Date(2026, time.December, 26, 5, 0, 0, 0, time.UTC)
	rules := DefaultTuning().Grinch
	rules.RandomEventsEnd = end
	var fresh Grinch
	before, after := end.Add(-time.Minute), end.Add(time.Minute)
	if !fresh.CanSpawn(rules, before, before, 0, false) {
		t.Error("the Grinch did not appear before the end with a winning roll")
	}
	if fresh.CanSpawn(rules, after, after, 0, false) {
		t.Error("the Grinch appeared by itself after the end")
	}
	if !fresh.CanSpawn(rules, after, time.Time{}, 99, true) {
		t.Error("a moderator could not start a fight by hand after the end")
	}
	running := Grinch{ID: "running"}
	if running.CanSpawn(rules, before, before, 0, true) {
		t.Error("a second fight started over a running one")
	}
}

func TestQuotesStopAtTheEnd(t *testing.T) {
	end := time.Date(2026, time.December, 26, 5, 0, 0, 0, time.UTC)
	rules := QuoteRules{EveryMessages: 1, MinInterval: time.Hour, RandomEventsEnd: end}
	if _, due := rules.Observe(QuoteActivity{}, end.Add(-time.Minute)); !due {
		t.Error("no quote before the end")
	}
	activity, due := rules.Observe(QuoteActivity{Messages: 5}, end)
	if due || activity.Messages != 5 {
		t.Errorf("at the end: due = %v, activity = %+v, want no quote and no counting", due, activity)
	}
}

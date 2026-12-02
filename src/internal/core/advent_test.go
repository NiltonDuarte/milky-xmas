package core

import (
	"testing"
	"time"
)

func TestAdventStatus(t *testing.T) {
	for _, step := range []struct {
		when string
		day  int
		want DoorStatus
	}{
		{"2026-12-01T04:59:59Z", 1, DoorLocked},
		{"2026-12-01T05:00:00Z", 1, DoorAvailable},
		{"2026-12-04T01:00:00+02:00", 4, DoorLocked},
		{"2026-12-25T04:59:59.999999999Z", 1, DoorAvailable},
		{"2026-12-25T05:00:00Z", 24, DoorExpired},
		{"2027-12-01T00:00:00Z", 25, DoorInvalid},
	} {
		now, err := time.Parse(time.RFC3339Nano, step.when)
		if err != nil {
			t.Fatal(err)
		}
		if got := AdventStatus(now, step.day, false, time.Time{}); got != step.want {
			t.Errorf("day %d at %s = %s, want %s", step.day, step.when, got, step.want)
		}
	}
	order := AdventOrder("player")
	view := AdventView(time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC), 1, order, time.Time{})
	if view.Year != 2026 || view.Order != order || view.Doors[0] != DoorOpened ||
		view.Doors[1] != DoorAvailable || view.Doors[3] != DoorAvailable || view.Doors[4] != DoorLocked {
		t.Errorf("calendar = %+v", view)
	}
}

func TestAdventTestWindow(t *testing.T) {
	for _, tt := range []struct {
		at     time.Time
		window bool
		status DoorStatus
		key    int
	}{
		{time.Date(2026, 11, 23, 23, 59, 0, 0, time.UTC), false, DoorLocked, 2026},
		{time.Date(2026, 11, 24, 0, 0, 0, 0, time.UTC), true, DoorAvailable, 1},
		{time.Date(2026, 11, 29, 23, 59, 0, 0, time.UTC), true, DoorAvailable, 1},
		{time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC), false, DoorLocked, 2026},
		{time.Date(2026, 12, 1, 4, 59, 0, 0, time.UTC), false, DoorLocked, 2026},
		{time.Date(2026, 12, 1, 5, 0, 0, 0, time.UTC), false, DoorAvailable, 2026},
	} {
		if got := AdventTestWindow(tt.at); got != tt.window {
			t.Errorf("window at %s = %v, want %v", tt.at, got, tt.window)
		}
		day := 24
		if tt.at.Month() == time.December {
			day = 1
		}
		if got := AdventStatus(tt.at, day, false, time.Time{}); got != tt.status {
			t.Errorf("door %d at %s = %s, want %s", day, tt.at, got, tt.status)
		}
		if got := AdventYearKey(tt.at); got != tt.key {
			t.Errorf("year key at %s = %d, want %d", tt.at, got, tt.key)
		}
	}
	if got := AdventStatus(time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC), 7, true, time.Time{}); got != DoorOpened {
		t.Errorf("opened door in the window = %s", got)
	}
}

func TestAdventOrderIsAStableShufflePerSeed(t *testing.T) {
	alice, bob := AdventOrder("buttons|server|alice|2026"), AdventOrder("buttons|server|bob|2026")
	if alice != AdventOrder("buttons|server|alice|2026") {
		t.Error("the same seed gave a different order")
	}
	var straight [AdventDays]int
	for i := range straight {
		straight[i] = i
	}
	if alice == bob || alice == straight || bob == straight {
		t.Errorf("orders are not shuffled per player: %v and %v", alice, bob)
	}
	for _, order := range [][AdventDays]int{alice, bob} {
		var seen uint32
		for _, value := range order {
			seen |= 1 << value
		}
		if seen != 1<<AdventDays-1 {
			t.Errorf("order %v does not hold every number once", order)
		}
	}
}

func TestAdventPictureFollowsTheOpenedDoors(t *testing.T) {
	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	for _, tt := range []struct {
		name   string
		opened uint32
		want   int
	}{
		{"nothing opened", 0, 1},
		{"door 1", 1 << 0, 2},
		{"doors 1 and 2", 1<<0 | 1<<1, 3},
		{"only door 3", 1 << 2, 4},
		{"door 3 then the missed door 1", 1<<2 | 1<<0, 4},
		{"door 24", 1 << 23, 25},
	} {
		if got := AdventView(now, tt.opened, AdventOrder("player"), time.Time{}).Picture; got != tt.want {
			t.Errorf("%s: picture = %d, want %d", tt.name, got, tt.want)
		}
	}
}

func TestAdventDoorsFollowEasternStandardTime(t *testing.T) {
	for _, tt := range []struct {
		at     time.Time
		day    int
		status DoorStatus
	}{
		{time.Date(2026, 12, 4, 4, 59, 0, 0, time.UTC), 4, DoorLocked},     // 23:59 on December 3 in EST
		{time.Date(2026, 12, 4, 5, 0, 0, 0, time.UTC), 4, DoorAvailable},   // midnight on December 4 in EST
		{time.Date(2026, 12, 25, 4, 59, 0, 0, time.UTC), 3, DoorAvailable}, // still December 24 in EST
		{time.Date(2026, 12, 25, 5, 0, 0, 0, time.UTC), 3, DoorExpired},    // December 25 begins in EST
	} {
		if got := AdventStatus(tt.at, tt.day, false, time.Time{}); got != tt.status {
			t.Errorf("door %d at %s = %s, want %s", tt.day, tt.at, got, tt.status)
		}
	}
	if got := AdventYearKey(time.Date(2027, 1, 1, 4, 0, 0, 0, time.UTC)); got != 2026 {
		t.Errorf("year key at 23:00 on December 31 in EST = %d, want 2026", got)
	}
}

func TestAdventDoorsStayOpenUntilTheEventEnds(t *testing.T) {
	end := time.Date(2027, 1, 5, 1, 0, 0, 0, time.UTC) // January 4 at 20:00 EST
	for _, tt := range []struct {
		at     time.Time
		day    int
		opened bool
		status DoorStatus
	}{
		{time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC), 3, false, DoorAvailable}, // after December 24
		{time.Date(2027, 1, 5, 0, 59, 0, 0, time.UTC), 24, false, DoorAvailable},  // just before the end
		{time.Date(2027, 1, 5, 1, 0, 0, 0, time.UTC), 24, false, DoorExpired},     // the event ended
		{time.Date(2027, 1, 5, 1, 0, 0, 0, time.UTC), 24, true, DoorOpened},       // still readable
		{time.Date(2026, 12, 10, 4, 0, 0, 0, time.UTC), 10, false, DoorLocked},    // 23:00 EST on December 9
	} {
		if got := AdventStatus(tt.at, tt.day, tt.opened, end); got != tt.status {
			t.Errorf("door %d at %s = %s, want %s", tt.day, tt.at, got, tt.status)
		}
	}
	if year, key := AdventYear(time.Date(2027, 1, 3, 12, 0, 0, 0, time.UTC)), AdventYearKey(time.Date(2027, 1, 3, 12, 0, 0, 0, time.UTC)); year != 2026 || key != 2026 {
		t.Errorf("in January the calendar is still 2026: year %d, key %d", year, key)
	}
}

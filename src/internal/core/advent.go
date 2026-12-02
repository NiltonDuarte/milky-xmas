package core

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/bits"
	"time"
)

const AdventDays = 24

// EventZone is the clock of the event: Eastern Standard Time, UTC-5 all year. A day starts at
// midnight there: Advent doors open and the aura's daily limit starts over at that time.
var EventZone = time.FixedZone("EST", -5*60*60)

// AdventPictures is the number of calendar pictures: the closed calendar and one for each door.
const AdventPictures = 25

type DoorStatus string

const (
	DoorAvailable DoorStatus = "available"
	DoorOpened    DoorStatus = "opened"
	DoorLocked    DoorStatus = "locked"
	DoorExpired   DoorStatus = "expired"
	DoorInvalid   DoorStatus = "invalid"
)

type AdventCalendar struct {
	Year int
	// Doors holds the status of each door: Doors[0] is door 1.
	Doors [AdventDays]DoorStatus
	// Order lists the door indexes in the order this player sees them.
	Order [AdventDays]int
	// Picture is the calendar picture to show, from 1 to AdventPictures.
	Picture int
}

// AdventOrder shuffles the numbers 0 to AdventDays-1. The result depends only on the seed, so
// a player keeps the same order every time without it being stored.
func AdventOrder(seed string) [AdventDays]int {
	var order [AdventDays]int
	for i := range order {
		order[i] = i
	}
	for i := AdventDays - 1; i > 0; i-- {
		sum := sha256.Sum256(fmt.Appendf(nil, "%s|%d", seed, i))
		j := binary.BigEndian.Uint64(sum[:8]) % uint64(i+1)
		order[i], order[j] = order[j], order[i]
	}
	return order
}

// TEMPORARY: a test window that opens every door from November 24 through November 29, 2026 (UTC),
// so the Advent calendar can be tried before December. Remove it after the test.
var (
	adventTestStart = time.Date(2026, time.November, 24, 0, 0, 0, 0, time.UTC)
	adventTestEnd   = time.Date(2026, time.November, 30, 0, 0, 0, 0, time.UTC)
)

// AdventTestWindow reports whether the temporary test window is open.
func AdventTestWindow(now time.Time) bool {
	now = now.UTC()
	return !now.Before(adventTestStart) && now.Before(adventTestEnd)
}

// AdventYearKey is the year under which openings are stored. The test window uses its own key,
// so doors opened while testing do not count as opened in December.
func AdventYearKey(now time.Time) int {
	if AdventTestWindow(now) {
		return 1
	}
	return AdventYear(now)
}

// AdventYear is the year of the calendar running at the time: the December one, still in January
// while the event finishes.
func AdventYear(now time.Time) int {
	date := now.In(EventZone)
	if date.Month() == time.January {
		return date.Year() - 1
	}
	return date.Year()
}

// AdventStatus is the state of a door. A door opens at midnight EST on its December date and can be
// opened until the event ends (end), or until December 24 ends when there is no end or it belongs to
// another year's event. An opened door can always be read again.
func AdventStatus(now time.Time, day int, opened bool, end time.Time) DoorStatus {
	if day < 1 || day > AdventDays {
		return DoorInvalid
	}
	if opened {
		return DoorOpened
	}
	if AdventTestWindow(now) {
		return DoorAvailable
	}
	year := AdventYear(now)
	if now.Before(time.Date(year, time.December, day, 0, 0, 0, 0, EventZone)) {
		return DoorLocked
	}
	if end.IsZero() || AdventYear(end) != year {
		end = time.Date(year, time.December, AdventDays+1, 0, 0, 0, 0, EventZone) // Another year's event
	}
	if !now.Before(end) {
		return DoorExpired
	}
	return DoorAvailable
}

// AdventPicture is the calendar picture for the opened doors. Picture N+1 has days 1 to N
// ticked, so it follows the highest door the player opened; picture 1 has no ticks.
func AdventPicture(opened uint32) int {
	return bits.Len32(opened&(1<<AdventDays-1)) + 1
}

func AdventView(now time.Time, opened uint32, order [AdventDays]int, end time.Time) AdventCalendar {
	calendar := AdventCalendar{Year: AdventYear(now), Order: order, Picture: AdventPicture(opened)}
	for i := range calendar.Doors {
		calendar.Doors[i] = AdventStatus(now, i+1, opened&(1<<i) != 0, end)
	}
	return calendar
}

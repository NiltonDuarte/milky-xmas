package core

import (
	"errors"
	"testing"
	"time"
)

var treeStart = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

// treeRules keeps the 3% loss of the earlier default, so the numbers in these tests stay readable.
var treeRules = func() TreeRules {
	rules := DefaultTreeRules()
	rules.DecayPercent = 3
	return rules
}()

func TestTreeStartsDryAndDecaysByTheHour(t *testing.T) {
	var tree Tree
	if got := tree.At(treeRules, treeStart); got.Level != TreeStartLevel || TreeStage(got.Level) != 0 {
		t.Fatalf("new tree = %+v", got)
	}
	watered, err := tree.Water(treeRules, treeStart, "alice")
	if err != nil || watered.Level != TreeStartLevel+TreeWaterPoints || watered.Waters["alice"] != 1 {
		t.Fatalf("first watering = %+v, %v", watered, err)
	}
	for _, tt := range []struct {
		after time.Duration
		want  int
	}{
		{59 * time.Minute, 12}, {time.Hour, 11}, {5*time.Hour + 30*time.Minute, 7}, {12 * time.Hour, 0}, {100 * time.Hour, 0},
	} {
		if got := watered.At(treeRules, treeStart.Add(tt.after)).Level; got != tt.want {
			t.Errorf("level after %s = %d, want %d", tt.after, got, tt.want)
		}
	}
	// Decay keeps the part of an hour that has not passed yet.
	later := watered.At(treeRules, treeStart.Add(90*time.Minute))
	if again := later.At(treeRules, treeStart.Add(2*time.Hour)); again.Level != 10 {
		t.Errorf("level after 2h through two reads = %d, want 10", again.Level)
	}
}

func TestTreeWateringRules(t *testing.T) {
	tree, err := Tree{Level: 109, Since: treeStart}.Water(treeRules, treeStart, "alice")
	if err != nil || tree.Level != 110 {
		t.Fatalf("watering to the cap = %+v, %v", tree, err)
	}
	if _, err := tree.Water(treeRules, treeStart.Add(time.Minute), "bob"); !errors.Is(err, ErrTreeFull) {
		t.Fatalf("watering a full tree = %v", err)
	}
	tree = tree.At(treeRules, treeStart.Add(3*time.Hour)) // 110, then 107, 104 and 101%
	if tree.Level != 101 {
		t.Fatalf("level = %d", tree.Level)
	}
	_, err = tree.Water(treeRules, treeStart.Add(3*time.Hour), "alice") // watered 3 hours ago, so allowed
	if err != nil {
		t.Fatalf("watering after the cooldown = %v", err)
	}
	recent, err := Tree{Level: 50, Since: treeStart}.Water(treeRules, treeStart, "alice")
	if err != nil {
		t.Fatal(err)
	}
	_, err = recent.Water(treeRules, treeStart.Add(4*time.Minute), "alice")
	var cooldown TreeCooldownError
	if !errors.Is(err, ErrTreeCooldown) || !errors.As(err, &cooldown) || cooldown.Remaining != 56*time.Minute {
		t.Fatalf("early watering = %v", err)
	}
	if _, err := recent.Water(treeRules, treeStart.Add(4*time.Minute), "bob"); err != nil {
		t.Fatalf("another player's watering = %v", err)
	}
	if _, err := recent.Water(treeRules, treeStart.Add(TreeWaterCooldown), "alice"); err != nil {
		t.Fatalf("watering at the cooldown boundary = %v", err)
	}
	if recent.Waterings["alice"] != treeStart || len(recent.Waters) != 1 {
		t.Fatalf("watering changed the original tree: %+v", recent)
	}
}

func TestTreeStagesAndTopWaterers(t *testing.T) {
	for level, want := range map[int]int{0: 0, 25: 0, 26: 1, 50: 1, 51: 2, 75: 2, 76: 3, 99: 3, 100: 4, 101: 4, 110: 4} {
		if got := TreeStage(level); got != want {
			t.Errorf("stage at %d%% = %d, want %d", level, got, want)
		}
	}
	tree := Tree{Waters: map[string]int{"b": 3, "a": 3, "c": 5, "d": 1}}
	top := tree.TopWaterers(3)
	if len(top) != 3 || top[0].Member != "c" || top[1].Member != "a" || top[2].Member != "b" {
		t.Fatalf("top waterers = %+v", top)
	}
	if len((Tree{}).TopWaterers(3)) != 0 {
		t.Error("an unwatered tree has no top waterers")
	}
}

func TestTreeCooldownIsOneHour(t *testing.T) {
	if TreeWaterCooldown != time.Hour {
		t.Fatalf("cooldown = %s", TreeWaterCooldown)
	}
	tree, err := Tree{Level: 50, Since: treeStart}.Water(treeRules, treeStart, "alice")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tree.Water(treeRules, treeStart.Add(59*time.Minute), "alice"); !errors.Is(err, ErrTreeCooldown) {
		t.Fatalf("watering after 59 minutes = %v", err)
	}
	if _, err := tree.Water(treeRules, treeStart.Add(time.Hour), "alice"); err != nil {
		t.Fatalf("watering after an hour = %v", err)
	}
}

func TestTreeStopsAtTheEndOfTheEvent(t *testing.T) {
	if want := time.Date(2027, 1, 5, 1, 0, 0, 0, time.UTC); !TreeEventEnd.Equal(want) {
		t.Fatalf("event end = %s", TreeEventEnd)
	}
	before := TreeEventEnd.Add(-90 * time.Minute)
	tree, err := Tree{Level: 60, Since: before}.Water(treeRules, before, "alice")
	if err != nil || tree.Level != 62 {
		t.Fatalf("watering before the end = %+v, %v", tree, err)
	}
	// The event ends 90 minutes after that watering, which cost one hour of water: 61%. Decay stops at the end.
	for _, after := range []time.Duration{0, time.Hour, 200 * time.Hour} {
		at := TreeEventEnd.Add(after)
		got, err := tree.Water(treeRules, at, "bob")
		if !errors.Is(err, ErrTreeEventOver) || got.Level != tree.At(treeRules, TreeEventEnd).Level || got.Level != 61 {
			t.Errorf("watering %s after the end = level %d, %v", after, got.Level, err)
		}
		if view := tree.At(treeRules, at); view.Level != 61 || !treeRules.EventOver(at) {
			t.Errorf("view %s after the end = %+v", after, view)
		}
	}
	if treeRules.EventOver(TreeEventEnd.Add(-time.Nanosecond)) || !treeRules.EventOver(TreeEventEnd) {
		t.Error("the event does not end exactly at the end time")
	}
	if fresh := (Tree{}).At(treeRules, TreeEventEnd.Add(time.Hour)); fresh.Level != TreeStartLevel {
		t.Errorf("an untouched tree after the end = %+v", fresh)
	}
}

func TestTreeWateringDoesNotDelayDecay(t *testing.T) {
	// 50%, with the next loss one minute away.
	tree, err := Tree{Level: 50, Since: treeStart}.Water(treeRules, treeStart.Add(59*time.Minute), "alice")
	if err != nil || tree.Level != 52 {
		t.Fatalf("watering just before a loss = %+v, %v", tree, err)
	}
	if got := tree.At(treeRules, treeStart.Add(61*time.Minute)).Level; got != 51 {
		t.Errorf("level two minutes later = %d, want 51", got)
	}

	// A watering every 30 minutes, half an hour off the losses at first.
	tree = Tree{Level: 50, Since: treeStart}
	for i, member := range []string{"a", "b", "c", "d", "e", "f"} {
		if tree, err = tree.Water(treeRules, treeStart.Add(time.Duration(i+1)*30*time.Minute), member); err != nil {
			t.Fatal(err)
		}
	}
	if got := tree.At(treeRules, treeStart.Add(3*time.Hour)).Level; got != 59 {
		t.Errorf("level after three hours and six waterings = %d, want 59", got)
	}

	// A dry tree owes nothing for the time it was dry, and its clock starts with the watering.
	dry, err := Tree{Level: 3, Since: treeStart}.Water(treeRules, treeStart.Add(40*time.Hour+20*time.Minute), "alice")
	if err != nil || dry.Level != 2 {
		t.Fatalf("watering a dry tree = %+v, %v", dry, err)
	}
	for after, want := range map[time.Duration]int{59 * time.Minute: 2, time.Hour: 1} {
		if got := dry.At(treeRules, treeStart.Add(40*time.Hour+20*time.Minute+after)).Level; got != want {
			t.Errorf("dry tree %s after the watering = %d, want %d", after, got, want)
		}
	}

	// Waterings up to the end leave the clock running to the end, and no further.
	tree, err = Tree{Level: 60, Since: TreeEventEnd.Add(-2 * time.Hour)}.Water(treeRules, TreeEventEnd.Add(-30*time.Minute), "alice")
	if err != nil || tree.Level != 61 {
		t.Fatalf("watering before the end = %+v, %v", tree, err)
	}
	for _, after := range []time.Duration{0, 100 * time.Hour} {
		if got := tree.At(treeRules, TreeEventEnd.Add(after)).Level; got != 60 {
			t.Errorf("level %s after the end = %d, want 60", after, got)
		}
	}
}

func TestTreeReserve(t *testing.T) {
	for level, want := range map[int]int{98: 100, 100: 102, 108: 110, 109: 110} {
		got, err := Tree{Level: level, Since: treeStart}.Water(treeRules, treeStart, "alice")
		if err != nil || got.Level != want {
			t.Errorf("watering at %d%% = %+v, %v, want %d", level, got, err, want)
		}
	}
	full := Tree{Level: TreeMaxLevel, Since: treeStart}
	refused, err := full.Water(treeRules, treeStart, "alice")
	if !errors.Is(err, ErrTreeFull) || refused.Level != TreeMaxLevel || len(refused.Waterings) != 0 || len(refused.Waters) != 0 {
		t.Errorf("watering at the limit = %+v, %v, want a refusal without a wait", refused, err)
	}
	for hours, want := range map[int]struct{ level, stage int }{0: {110, 4}, 3: {101, 4}, 4: {98, 3}} {
		got := full.At(treeRules, treeStart.Add(time.Duration(hours)*time.Hour))
		if got.Level != want.level || TreeStage(got.Level) != want.stage {
			t.Errorf("after %d hours = %d%% at stage %d, want %+v", hours, got.Level, TreeStage(got.Level), want)
		}
	}
}

func TestTreeLosesAShareOfItsWater(t *testing.T) {
	oldRule := treeRules
	oldRule.DecayPercent = 0
	for _, tt := range []struct {
		name         string
		rules        TreeRules
		level, hours int
		want         int
	}{
		{"full tree loses 3% of 105, rounded down", treeRules, 105, 1, 102},
		{"middle of the bar loses 3% of 80, rounded down", treeRules, 80, 1, 78},
		{"the loss is at least 1", treeRules, 20, 1, 19},
		{"the last point", treeRules, 1, 1, 0},
		{"each loss takes the level left by the one before", treeRules, 110, 8, 90},
		{"a tree that runs dry stops at 0", treeRules, 3, 10, 0},
		{"zero percent is the old fixed loss", oldRule, 105, 1, 104},
	} {
		got := Tree{Level: tt.level, Since: treeStart}.At(tt.rules, treeStart.Add(time.Duration(tt.hours)*time.Hour))
		if got.Level != tt.want {
			t.Errorf("%s: %d%% after %d hours = %d%%, want %d%%", tt.name, tt.level, tt.hours, got.Level, tt.want)
		}
	}
	for level, want := range map[int]int{0: 0, 1: 1, 33: 1, 66: 1, 67: 2, 99: 2, 100: 3, 110: 3} {
		if got := treeRules.Loss(level); got != want {
			t.Errorf("loss at %d%% = %d, want %d", level, got, want)
		}
	}
}

func TestTreeWateringsAndLevelLosses(t *testing.T) {
	// Watered one minute before a loss: 50 + 2, then 3% of 52 rounded down.
	tree, err := Tree{Level: 50, Since: treeStart}.Water(treeRules, treeStart.Add(59*time.Minute), "alice")
	if err != nil {
		t.Fatal(err)
	}
	if got := tree.At(treeRules, treeStart.Add(61*time.Minute)).Level; got != 51 {
		t.Errorf("level after a watering just before the loss = %d, want 51", got)
	}

	// Six players watering every 30 minutes for three hours: 12 points gained, 3 lost.
	tree = Tree{Level: 50, Since: treeStart}
	for i, player := range []string{"a", "b", "c", "d", "e", "f"} {
		if tree, err = tree.Water(treeRules, treeStart.Add(time.Duration(i+1)*30*time.Minute), player); err != nil {
			t.Fatal(err)
		}
	}
	if got := tree.At(treeRules, treeStart.Add(3*time.Hour)).Level; got != 59 {
		t.Errorf("level after six waterings in three hours = %d, want 59", got)
	}
}

func TestDefaultTreeLosesTenPercentAnHour(t *testing.T) {
	rules := DefaultTreeRules()
	for level, want := range map[int]int{110: 11, 100: 10, 50: 5, 19: 1} {
		if got := rules.Loss(level); got != want {
			t.Errorf("default loss at %d%% = %d, want %d", level, got, want)
		}
	}
	full := Tree{Level: TreeMaxLevel, Since: treeStart}
	if got := full.At(rules, treeStart.Add(time.Hour)).Level; got >= TreeFullLevel {
		t.Errorf("a full tree one hour later = %d%%, want it below %d%%", got, TreeFullLevel)
	}
}

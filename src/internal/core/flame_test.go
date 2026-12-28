package core

import (
	"errors"
	"testing"
	"time"
)

var flameStart = time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)

func TestFlameStartsLitAndBurnsDown(t *testing.T) {
	rules := DefaultFlameRules()
	rules.StartLevel = 50
	if got := (Flame{}).At(rules, flameStart); got.Level != 50 {
		t.Fatalf("new flame = %d%%, want 50%%", got.Level)
	}
	lit := Flame{Level: 50, Since: flameStart}
	for after, want := range map[time.Duration]int{59 * time.Minute: 50, time.Hour: 48, 3 * time.Hour: 44, 90 * time.Minute: 48} {
		if got := lit.At(rules, flameStart.Add(after)).Level; got != want {
			t.Errorf("after %s = %d%%, want %d%%", after, got, want)
		}
	}
}

func TestFlameGoesOutAndDoesNotOweTheHoursItWasOut(t *testing.T) {
	rules := DefaultFlameRules()
	low := Flame{Level: 3, Since: flameStart}
	out := low.At(rules, flameStart.Add(10*time.Hour))
	if out.Level != 0 || !out.Since.Equal(flameStart.Add(10*time.Hour)) {
		t.Fatalf("flame after 10 hours = %+v, want out and Since at the read", out)
	}
	relit, used, err := out.Burn(rules, flameStart.Add(10*time.Hour), "alice", 2)
	if err != nil || used != 2 || relit.Level != 10 {
		t.Fatalf("burn on a flame that was out = %+v, %d, %v", relit, used, err)
	}
	if got := relit.At(rules, flameStart.Add(11*time.Hour)).Level; got != 8 {
		t.Errorf("one hour after relighting = %d%%, want 8%%", got)
	}
}

func TestFlameStopsFallingWhenTheEventEnds(t *testing.T) {
	rules := DefaultFlameRules()
	before := Flame{Level: 20, Since: rules.EventEnd.Add(-90 * time.Minute)}
	for _, after := range []time.Duration{0, time.Hour, 200 * time.Hour} {
		if got := before.At(rules, rules.EventEnd.Add(after)).Level; got != 18 {
			t.Errorf("%s after the end = %d%%, want 18%%", after, got)
		}
	}
	if _, _, err := before.Burn(rules, rules.EventEnd, "alice", 1); !errors.Is(err, ErrFlameEventOver) {
		t.Errorf("burn at the end = %v, want ErrFlameEventOver", err)
	}
}

func TestFlameDecayPointsZeroKeepsItFromFalling(t *testing.T) {
	rules := DefaultFlameRules()
	rules.DecayPoints = 0
	if got := (Flame{Level: 40, Since: flameStart}).At(rules, flameStart.Add(100*time.Hour)).Level; got != 40 {
		t.Errorf("flame with no decay = %d%%, want 40%%", got)
	}
}

func TestFlameBurn(t *testing.T) {
	rules := DefaultFlameRules()
	for _, tt := range []struct {
		name            string
		level, quantity int
		wantLevel, used int
	}{
		{"one piece", 50, 1, 55, 1},
		{"several pieces", 20, 4, 40, 4},
		{"only what fits", 92, 5, 100, 2},
		{"the last piece is worth less", 99, 3, 100, 1},
		{"the most one burning takes", 0, 10, 50, 10},
	} {
		got, used, err := (Flame{Level: tt.level, Since: flameStart}).Burn(rules, flameStart, "alice", tt.quantity)
		if err != nil || got.Level != tt.wantLevel || used != tt.used {
			t.Errorf("%s: burn = %d%%, %d pieces, %v; want %d%%, %d", tt.name, got.Level, used, err, tt.wantLevel, tt.used)
		}
		if got.Burned["alice"] != int64(tt.used) {
			t.Errorf("%s: alice burned %d, want %d", tt.name, got.Burned["alice"], tt.used)
		}
	}
}

func TestFlameBurnRefusals(t *testing.T) {
	rules := DefaultFlameRules()
	full := Flame{Level: 100, Since: flameStart}
	if next, used, err := full.Burn(rules, flameStart, "alice", 1); !errors.Is(err, ErrFlameFull) || used != 0 || next.Burned["alice"] != 0 {
		t.Errorf("burn on a full flame = %+v, %d, %v", next, used, err)
	}
	for _, quantity := range []int{0, -1} {
		if _, _, err := full.Burn(rules, flameStart, "alice", quantity); !errors.Is(err, ErrBurnQuantity) {
			t.Errorf("quantity %d = %v, want ErrBurnQuantity", quantity, err)
		}
	}
}

func TestFlameBurnDoesNotChangeTheReceiversMap(t *testing.T) {
	rules := DefaultFlameRules()
	flame := Flame{Level: 30, Since: flameStart, Burned: map[string]int64{"alice": 2}}
	if _, _, err := flame.Burn(rules, flameStart, "alice", 1); err != nil {
		t.Fatal(err)
	}
	if flame.Burned["alice"] != 2 {
		t.Errorf("the receiver's map changed to %v", flame.Burned)
	}
}

func TestTopBurners(t *testing.T) {
	flame := Flame{Burned: map[string]int64{"c": 3, "a": 12, "b": 7, "d": 3, "z": 0}}
	got := flame.TopBurners(3)
	want := []FlameBurner{{"a", 12}, {"b", 7}, {"c", 3}}
	if len(got) != len(want) {
		t.Fatalf("top = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("top[%d] = %v, want %v", i, got[i], want[i])
		}
	}
	if got := (Flame{}).TopBurners(5); len(got) != 0 {
		t.Errorf("empty flame top = %v", got)
	}
}

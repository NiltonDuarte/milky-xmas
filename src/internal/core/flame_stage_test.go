package core

import "testing"

func TestFlameStageFollowsTheLevel(t *testing.T) {
	for level, want := range map[int]FlameStage{
		-1: FlameOut, 0: FlameOut, 1: FlameLow, 24: FlameLow, 25: FlameSteady, 74: FlameSteady,
		75: FlameRoaring, 99: FlameRoaring, 100: FlameFull, 110: FlameFull,
	} {
		if got := FlameStageAt(level); got != want {
			t.Errorf("level %d = stage %d, want %d", level, got, want)
		}
	}
	if len(FlameStages) != 5 {
		t.Errorf("%d stages, want 5", len(FlameStages))
	}
}

package gifttext

import (
	"strings"
	"testing"

	"github.com/NiltonDuarte/milky-xmas/src/internal/core"
)

func TestTreeBarKeepsTenSquares(t *testing.T) {
	rules := core.DefaultTreeRules()
	now := rules.EventEnd.AddDate(0, -1, 0)
	for _, tt := range []struct {
		level, filled int
		percent       string
		alive         bool
	}{
		{0, 0, "**0%**", false}, {99, 9, "**99%**", false}, {100, 10, "**100%**", true},
		{105, 10, "**105%**", true}, {110, 10, "**110%**", true},
	} {
		text := treeText(core.Tree{Level: tt.level}, rules, now)
		if blue, white := strings.Count(text, "🟦"), strings.Count(text, "⬜"); blue != tt.filled || white != 10-tt.filled {
			t.Errorf("%d%%: %d blue and %d white squares, want %d blue of 10", tt.level, blue, white, tt.filled)
		}
		if !strings.Contains(text, tt.percent) || strings.Contains(text, "full and alive") != tt.alive {
			t.Errorf("%d%%: text = %q", tt.level, text)
		}
	}
}

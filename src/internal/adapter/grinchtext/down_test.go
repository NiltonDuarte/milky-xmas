package grinchtext

import (
	"strings"
	"testing"

	"github.com/NiltonDuarte/milky-xmas/src/internal/core"
)

func TestBossLinesAnnounceADeath(t *testing.T) {
	lines := BossLines([]core.GrinchEvent{{Kind: core.EventDown, Member: "alice", Roll: -3}}, func(id string) string { return "@" + id }, BossEvents)
	if len(lines) != 2 || !strings.HasPrefix(lines[0], "💀 “") || lines[1] != "↳ @alice died!" {
		t.Fatalf("lines = %q", lines)
	}
}

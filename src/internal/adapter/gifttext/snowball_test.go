package gifttext

import (
	"strings"
	"testing"

	"github.com/NiltonDuarte/milky-xmas/src/internal/app"
	"github.com/NiltonDuarte/milky-xmas/src/internal/core"
)

func TestOnlyAYellowSnowballSpeaksOfTheAura(t *testing.T) {
	for _, tt := range []struct {
		kind core.SnowballType
		aura app.AuraEffect
		want string
	}{
		{core.NormalSnowball, app.AuraMoved, "at Bob. 🥶"},
		{core.YellowSnowball, app.AuraMoved, "Your 😈 bad deeds are increasing. Beware!"},
		{core.YellowSnowball, app.AuraRepeated, "counted a bad deed on them in the last 24 hours."},
		{core.YellowSnowball, app.AuraLimited, "moved as much as it can today."},
	} {
		if got := SnowballThrown("Bob", tt.kind, tt.aura); !strings.HasSuffix(got, tt.want) {
			t.Errorf("throw %s, effect %d = %q", tt.kind, tt.aura, got)
		}
	}
}

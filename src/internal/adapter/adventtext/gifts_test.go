package adventtext

import (
	"testing"

	"github.com/NiltonDuarte/milky-xmas/src/internal/app"
	"github.com/NiltonDuarte/milky-xmas/src/internal/core"
)

func TestEveryDoorHasItsOwnGift(t *testing.T) {
	names, pictures := map[string]bool{}, map[string]bool{}
	for item := range core.AdventDays {
		gift, ok := GiftFor(item)
		if !ok || gift.Name == "" || gift.Picture == "" || names[gift.Name] || pictures[gift.Picture] {
			t.Errorf("gift %d is missing or repeated: %+v", item, gift)
		}
		names[gift.Name], pictures[gift.Picture] = true, true
	}
	if _, ok := GiftFor(core.AdventDays); ok {
		t.Error("there is a gift past the last door")
	}
	got := Opening(3, app.AdventOpening{Status: core.DoorOpened, Item: 14})
	if want := "**🎁 Door 3**\n\n🎄 You received a Furby!"; got != want {
		t.Errorf("opening = %q, want %q", got, want)
	}
}

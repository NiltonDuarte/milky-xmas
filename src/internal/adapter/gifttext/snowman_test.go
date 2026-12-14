package gifttext

import (
	"errors"
	"strings"
	"testing"

	"github.com/NiltonDuarte/milky-xmas/src/internal/app"
	"github.com/NiltonDuarte/milky-xmas/src/internal/core"
)

func TestSnowmanRejections(t *testing.T) {
	for _, step := range []struct {
		err  error
		want string
	}{
		{core.SnowmanLockedError{Part: core.SnowmanArms, Option: core.SnowmanOption{ID: "fairy", Name: "Fairy wings"}}, "You have not found the fairy wings yet. Items drop from the gifts you open with `/open gift`."},
		{core.SnowmanListError{Part: core.SnowmanHat, Option: core.SnowmanOption{ID: "angel", Name: "Angel horns", Only: core.NiceList}}, "Only the Nice list can wear the angel horns."},
		{core.SnowmanListError{Part: core.SnowmanHat, Option: core.SnowmanOption{ID: "horns", Name: "Little horns", Only: core.NaughtyList}}, "Only the Naughty list can wear the little horns."},
		{core.SnowmanPriceError{Price: 5, Have: 1}, "A snowman costs 5 Snowballs and you have 1."},
		{core.ErrSnowmanOption, "Choose a part and an option from the list."},
		{errors.New("disk gone"), ""},
	} {
		if got := SnowmanRejection(step.err); !strings.HasPrefix(got, step.want) {
			t.Errorf("SnowmanRejection(%v) = %q, want %q", step.err, got, step.want)
		}
	}
}

func TestSnowmanBuilderTextSaysWhatSavingCosts(t *testing.T) {
	for _, step := range []struct {
		sheet app.SnowmanSheet
		want  string
	}{
		{app.SnowmanSheet{Price: 5, Snowballs: 7}, "Building costs 5 Snowballs and you have 7. Press Build"},
		{app.SnowmanSheet{Price: 5, Snowballs: 2}, "you have 2. Get more from your gifts"},
		{app.SnowmanSheet{Saved: true, Price: 5}, "Changing your snowman is free."},
	} {
		if got := SnowmanBuilder(step.sheet, ""); !strings.Contains(got, step.want) {
			t.Errorf("builder text = %q, want %q", got, step.want)
		}
	}
}

func TestSnowmanSavedTexts(t *testing.T) {
	if got := SnowmanSaved(app.SnowmanBuilt{First: true, Charged: 5, Snowballs: 2}); !strings.Contains(got, "cost 5 Snowballs, and you have 2 left") {
		t.Errorf("first = %q", got)
	}
	if got := SnowmanSaved(app.SnowmanBuilt{First: true, Charged: 1, Snowballs: 0}); !strings.Contains(got, "cost 1 Snowball,") {
		t.Errorf("one snowball = %q", got)
	}
	if got := SnowmanSaved(app.SnowmanBuilt{}); !strings.Contains(got, "That was free.") {
		t.Errorf("change = %q", got)
	}
}

func TestOpenedGiftTellsAboutSnowmanItems(t *testing.T) {
	wings := core.SnowmanItem{Part: core.SnowmanArms, Option: "fairy"}
	corset := core.SnowmanItem{Part: core.SnowmanButtons, Option: "corset"}
	one := OpenedGift(core.EpicGift, app.OpenedGift{Surprises: []core.Surprise{core.SurpriseSnowball}, Items: []core.SnowmanItem{wings}})
	if !strings.HasSuffix(one, "\n⛄ You also found a snowman item: **Fairy wings (arms)**! Use it in `/snowman build`.") || !strings.Contains(one, "You found 1 Snowball.") {
		t.Errorf("one gift = %q", one)
	}
	many := OpenedGift(core.EpicGift, app.OpenedGift{Surprises: []core.Surprise{core.SurpriseSnowball, core.SurpriseCoal}, Items: []core.SnowmanItem{wings, corset}})
	if !strings.HasSuffix(many, "\n⛄ You also found 2 snowman items: **Fairy wings (arms)**, **Corset (chest)**. Use them in `/snowman build`.") {
		t.Errorf("two gifts = %q", many)
	}
	if none := OpenedGift(core.EpicGift, app.OpenedGift{Surprises: []core.Surprise{core.SurpriseSnowball}}); strings.Contains(none, "snowman item") {
		t.Errorf("no items = %q", none)
	}
}

func TestSnowmanChoicesMarkWhatIsNotFoundYet(t *testing.T) {
	got := SnowmanChoices(core.SnowmanItems{{Part: core.SnowmanHat, Option: "santa"}: true})
	if !strings.Contains(got, "hat: none, santa, antlers (not found yet)") || !strings.Contains(got, "angel (Nice list)") {
		t.Errorf("choices = %q", got)
	}
}

func TestEveryItemHasItsOwnEmoji(t *testing.T) {
	for _, part := range core.SnowmanParts {
		for _, option := range core.SnowmanOptions(part) {
			if option.ID == core.SnowmanNone {
				continue
			}
			if _, ok := snowmanItemEmojis[core.SnowmanItem{Part: part, Option: option.ID}]; !ok {
				t.Errorf("%s %q has no emoji", part, option.ID)
			}
		}
	}
}

func TestBareSnowmanListsNothingAndPartsLeftBareAreSkipped(t *testing.T) {
	if got := SnowmanParts(core.DefaultSnowman()); !strings.Contains(got, "bare snowman") {
		t.Errorf("bare = %q", got)
	}
	got := SnowmanParts(core.DefaultSnowman().With(core.SnowmanHat, "santa"))
	if !strings.Contains(got, "Santa hat") || strings.Contains(got, "Eyes") {
		t.Errorf("one hat = %q", got)
	}
}

func TestBuilderTextSaysHowToFindNewItems(t *testing.T) {
	text := SnowmanBuilder(app.SnowmanSheet{Price: 5, Snowballs: 7}, "")
	if !strings.Contains(text, "Open gifts for a chance to find a new item.") {
		t.Errorf("text = %q", text)
	}
}

package gifttext

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/NiltonDuarte/milky-xmas/src/internal/core"
)

func TestModGuideTopics(t *testing.T) {
	var all strings.Builder
	for _, topic := range ModGuideTopics {
		blocks, ok := ModGuide(topic.Value, core.DefaultTuning())
		if !ok || len(blocks) == 0 {
			t.Fatalf("topic %q has no text", topic.Value)
		}
		text := strings.Join(blocks, "\n")
		// The plain reply used when the box is refused takes at most 2000 characters.
		if length := utf8.RuneCountInString(text); length > 1900 {
			t.Errorf("topic %q is too long: %d characters", topic.Value, length)
		}
		if strings.Contains(text, "%!") {
			t.Errorf("topic %q has a formatting mistake:\n%s", topic.Value, text)
		}
		all.WriteString(text)
	}
	for _, command := range []string{
		"/daily claim", "/look in-your-stocking", "/send gift", "/open gift", "/naughty or-nice-list", "/throw snowball",
		"/advent calendar", "/water", "/stats", "/guide", "/help me-milky", "/grinch summon", "/spirit",
		"/mod-guide", "/elf-army", "/setup view", "/setup channel", "/snowman build", "/snowman view",
	} {
		if !strings.Contains(all.String(), command) {
			t.Errorf("the moderator guide does not mention %s", command)
		}
	}
	if _, ok := ModGuide("nothing", core.DefaultTuning()); ok {
		t.Error("an unknown topic should be refused")
	}
}

func TestModGuideFollowsTuning(t *testing.T) {
	tuning := core.DefaultTuning()
	tuning.Grinch.HitsPerPlayer, tuning.Grinch.MinHits, tuning.Grinch.SpawnChancePercent = 5, 12, 33
	fight, _ := ModGuide("fight", tuning)
	for _, want := range []string{"5 hits per player, at least 12", "1: 12 hits", "10: 50 hits", "🧊 hits about 20% harder than ☃️"} {
		if text := strings.Join(fight, "\n"); !strings.Contains(text, want) {
			t.Errorf("fight numbers are missing %q:\n%s", want, text)
		}
	}
	world, _ := ModGuide("world", tuning)
	if text := strings.Join(world, "\n"); !strings.Contains(text, "is refused at 110%. It is alive from 100%.") {
		t.Errorf("the tree limit is missing:\n%s", text)
	}
	grinch, _ := ModGuide("grinch", tuning)
	if text := strings.Join(grinch, "\n"); !strings.Contains(text, "33% chance") {
		t.Errorf("the spawn chance in use is missing:\n%s", text)
	}
}

func TestBothGuidesShowTheUpdatesAndKnownIssues(t *testing.T) {
	player, ok := Guide(UpdatesTopic, core.DefaultTuning())
	moderator, modOK := ModGuide(UpdatesTopic, core.DefaultTuning())
	text := strings.Join(player, "\n")
	if !ok || !modOK || text != strings.Join(moderator, "\n") {
		t.Fatalf("the guides differ: %q, %v / %q, %v", text, ok, moderator, modOK)
	}
	for _, want := range []string{"Updates & Known issues", "December 28", "December 26", "demon's flame is burning", "Grinch has gone home", "Discord phone app", "Discord limitation"} {
		if !strings.Contains(text, want) {
			t.Errorf("updates do not say %q:\n%s", want, text)
		}
	}
}

func TestUpdatesKeepOnlyTheTwoNewestDates(t *testing.T) {
	text := strings.Join(updatesAndIssues(), "\n")
	if dates := strings.Count(text, "### 🆕 "); dates != 2 {
		t.Errorf("the updates show %d dates, want the 2 most recent:\n%s", dates, text)
	}
	if strings.Contains(text, "December 22") {
		t.Errorf("the updates still show December 22:\n%s", text)
	}
}

package gifttext

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/NiltonDuarte/milky-xmas/src/internal/app"
	"github.com/NiltonDuarte/milky-xmas/src/internal/core"
)

func TestGuideTopics(t *testing.T) {
	var all strings.Builder
	for _, topic := range GuideTopics {
		blocks, ok := Guide(topic.Value, core.DefaultTuning())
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
		"/daily claim", "/look in-your-stocking", "/send gift", "/open gift", "/naughty or-nice-list",
		"/throw snowball", "/snowman build", "/snowman view", "/advent calendar", "/water", "/fire festival", "/stats", "/help me-milky",
	} {
		if !strings.Contains(all.String(), command) {
			t.Errorf("the guide does not mention %s", command)
		}
	}
	// The updates may say that /give gift was removed, so it is the only mention allowed.
	listed := strings.ReplaceAll(all.String(), "`/give gift` won't exist anymore", "")
	if strings.Contains(listed, "/give") || strings.Contains(listed, "/setup") {
		t.Error("the guide should not list moderator commands")
	}
	if _, ok := Guide("nothing", core.DefaultTuning()); ok {
		t.Error("an unknown topic should be refused")
	}
}

func TestGuideFollowsTuning(t *testing.T) {
	tuning := core.DefaultTuning()
	tuning.Tree.WaterPoints = 7
	tuning.Tree.WaterCooldown = 90 * time.Second
	tuning.Grinch.CounterattackPercent = 0
	tree, _ := Guide("tree", tuning)
	if text := strings.Join(tree, "\n"); !strings.Contains(text, "adds 7% of water, once every 90 seconds") {
		t.Errorf("the tree topic ignores the numbers in use:\n%s", text)
	}
	if text := strings.Join(tree, "\n"); !strings.Contains(text, "alive from 100% water, holds up to 110%") {
		t.Errorf("the tree topic does not explain the reserve:\n%s", text)
	}
	grinch, _ := Guide("grinch", tuning)
	if text := strings.Join(grinch, "\n"); strings.Contains(text, "hits you back") {
		t.Errorf("a turned off counterattack should not be mentioned:\n%s", text)
	}
}

func TestGuideWordsTheEventClockInEST(t *testing.T) {
	text := ""
	for _, topic := range []string{"aura", "tree", "advent"} {
		blocks, _ := Guide(topic, core.DefaultTuning())
		text += strings.Join(blocks, "\n")
	}
	for _, want := range []string{"a day (EST)", "until January 4, 2027 at 20:00 EST", "00:00 EST", "until the event ends, on January 4, 2027 at 20:00 EST"} {
		if !strings.Contains(text, want) {
			t.Errorf("the guide does not say %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "UTC") {
		t.Errorf("the guide still names UTC:\n%s", text)
	}
}

func TestTreeTextsDescribeTheLoss(t *testing.T) {
	tuning := core.DefaultTuning()
	tuning.Tree.DecayPercent = 3
	want := "loses 3% of its water every hour (at least 1%)"
	for name, text := range map[string]string{
		"guide":     strings.Join(guideTree(tuning), "\n"),
		"mod guide": strings.Join(modWorld(tuning), "\n"),
		"water":     treeText(core.Tree{Level: 50}, tuning.Tree, tuning.Tree.EventEnd.Add(-time.Hour)),
	} {
		if !strings.Contains(text, want) {
			t.Errorf("%s = %q, want %q", name, text, want)
		}
	}
	tuning.Tree.DecayPercent = 0
	if text := strings.Join(guideTree(tuning), "\n"); !strings.Contains(text, "loses 1% every hour.") {
		t.Errorf("guide with the old rule = %q, want a fixed 1%%", text)
	}
}

func TestWateringDeedTexts(t *testing.T) {
	tuning := core.DefaultTuning()
	now := tuning.Tree.EventEnd.Add(-time.Hour)
	mention := func(user string) string { return user }
	for deeds, want := range map[int]string{1: "\n😇 Good deeds +1\n", -1: "\n😈 Bad deeds +1\n", 0: ""} {
		got := Watered("alice", app.Watering{Added: 2, Deeds: deeds}, core.Tree{Level: 12}, tuning.Tree, now, mention)
		if want == "" && strings.Contains(got, "deeds") || want != "" && !strings.Contains(got, want) {
			t.Errorf("watering with deeds %d = %q, want %q", deeds, got, want)
		}
	}
	for name, text := range map[string]string{
		"aura topic": strings.Join(guideAura(tuning), "\n"),
		"mod guide":  strings.Join(modAura(tuning), "\n"),
	} {
		for _, want := range []string{"+4 or more", "-4 or less", "From -3 to +3, watering does not move your aura."} {
			if !strings.Contains(text, want) {
				t.Errorf("%s does not say %q:\n%s", name, want, text)
			}
		}
	}
	if tree := strings.Join(guideTree(tuning), "\n"); !strings.Contains(tree, "moves your aura 1 point further toward your side, at +4 or more and -4 or less") {
		t.Errorf("tree topic = %q", tree)
	}
	tuning.Aura.WaterNeutral = 0
	if text := strings.Join(guideAura(tuning), "\n"); !strings.Contains(text, "+1 or more") || !strings.Contains(text, "At 0, watering does not move your aura.") {
		t.Errorf("aura topic without a middle zone = %q", text)
	}
}

func TestWateringTextsFollowTheTuning(t *testing.T) {
	tuning := core.DefaultTuning()
	tuning.Tree.WaterAura = 2
	if tree := strings.Join(guideTree(tuning), "\n"); !strings.Contains(tree, "moves your aura 2 points further") {
		t.Errorf("tree topic with water_aura 2 = %q", tree)
	}
	tuning.Tree.WaterAura = 0
	for name, text := range map[string]string{
		"aura topic": strings.Join(guideAura(tuning), "\n"),
		"mod guide":  strings.Join(modAura(tuning), "\n"),
		"tree topic": strings.Join(guideTree(tuning), "\n"),
	} {
		if strings.Contains(text, "watering at") || strings.Contains(text, "watering the tree at") ||
			strings.Contains(text, "does not move your aura") || strings.Contains(text, "moves your aura") {
			t.Errorf("%s with water_aura 0 still describes watering deeds:\n%s", name, text)
		}
	}

	// The /water reply and the guide word the loss interval the same way.
	tuning = core.DefaultTuning()
	tuning.Tree.DecayPercent = 3
	tuning.Tree.DecayInterval = 20 * time.Second
	reply := treeText(core.Tree{Level: 50}, tuning.Tree, tuning.Tree.EventEnd.Add(-time.Hour))
	guide := strings.Join(guideTree(tuning), "\n")
	for name, text := range map[string]string{"reply": reply, "guide": guide} {
		if !strings.Contains(text, "loses 3% of its water every 20 seconds") {
			t.Errorf("%s = %q, want every 20 seconds", name, text)
		}
	}
}

package gifttext

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/NiltonDuarte/milky-xmas/src/internal/app"
	"github.com/NiltonDuarte/milky-xmas/src/internal/core"
)

func name(id string) string { return id }

func TestFlameBarKeepsTenSquaresAndTheMoodFollowsTheLevel(t *testing.T) {
	rules := core.DefaultFlameRules()
	now := rules.EventEnd.AddDate(0, -1, 0)
	for _, tt := range []struct {
		level, lit int
		mood       string
	}{
		{0, 0, "The flame is out!"}, {1, 1, "The flame is low."}, {24, 3, "The flame is low."},
		{25, 3, "The flame is steady."}, {50, 5, "The flame is steady."}, {75, 8, "The flame is roaring!"},
		{99, 10, "The flame is roaring!"}, {100, 10, "The flame is at full strength!"},
	} {
		text := flameText(core.Flame{Level: tt.level}, rules, now, name, hintPanel)
		if lit, dark := strings.Count(text, "🟧"), strings.Count(text, "⬜"); lit != tt.lit || dark != 10-tt.lit {
			t.Errorf("%d%%: %d lit and %d dark squares, want %d lit of 10", tt.level, lit, dark, tt.lit)
		}
		if !strings.Contains(text, tt.mood) {
			t.Errorf("%d%%: text = %q, want %q", tt.level, text, tt.mood)
		}
	}
}

func TestFlameTextRanksTheBurnersAndNamesTheLoss(t *testing.T) {
	rules := core.DefaultFlameRules()
	now := rules.EventEnd.AddDate(0, -1, 0)
	empty := flameText(core.Flame{Level: 50}, rules, now, name, hintPanel)
	if !strings.Contains(empty, "Nobody has burned Coal for the demon yet.") || strings.Contains(empty, "Top burners") {
		t.Errorf("empty ranking = %q", empty)
	}
	if !strings.Contains(empty, "loses 2% every hour, and each piece of Coal adds 5%") {
		t.Errorf("text does not give the numbers: %q", empty)
	}
	ranked := flameText(core.Flame{Level: 50, Burned: map[string]int64{"ana": 3, "bia": 12, "cris": 7, "duda": 1}}, rules, now, name, hintPanel)
	if i, j, k := strings.Index(ranked, "🥇 bia · 12 Coal"), strings.Index(ranked, "🥈 cris · 7 Coal"), strings.Index(ranked, "🥉 ana · 3 Coal"); i < 0 || j < i || k < j || strings.Contains(ranked, "duda") {
		t.Errorf("ranking = %q", ranked)
	}
	rules.DecayPoints = 0
	if text := flameText(core.Flame{Level: 50}, rules, now, name, hintPanel); strings.Contains(text, "loses") {
		t.Errorf("a flame that never falls says it loses points: %q", text)
	}
	if over := flameText(core.Flame{Level: 20}, rules, rules.EventEnd, name, hintPanel); !strings.Contains(over, "final state") || strings.Contains(over, "Feed the flame") {
		t.Errorf("text after the event = %q", over)
	}
}

func TestFlameTextSaysHowToKeepItBurningWhereItIsShown(t *testing.T) {
	rules := core.DefaultFlameRules()
	now := rules.EventEnd.AddDate(0, -1, 0)
	flame := core.Flame{Level: 50}
	for name, text := range map[string]string{
		"the panel":   strings.Join(FlameBlocks(flame, rules, now, name2), "\n"),
		"the chat":    Flame(flame, rules, now, name2),
		"the channel": strings.Join(DedicatedPostBlocks("ana", "bia", 1, flame, rules, now, name2), "\n"),
	} {
		want := map[string]string{"the panel": "Press **Feed the flame**", "the chat": "Use /fire festival feed", "the channel": "Use /fire festival to keep it burning."}[name]
		if !strings.Contains(text, want) {
			t.Errorf("%s = %q, want %q", name, text, want)
		}
	}
}

func name2(id string) string { return id }

func TestBurnedTexts(t *testing.T) {
	rules := core.DefaultFlameRules()
	now := rules.EventEnd.AddDate(0, -1, 0)
	flame := core.Flame{Level: 100, Burned: map[string]int64{"ana": 2}}
	fed := strings.Join(BurnedBlocks(app.Burning{Used: 1, Added: 5}, "", flame, rules, now, name), "\n")
	for _, want := range []string{"You threw 1 Coal into the flame! +5%", "100%"} {
		if !strings.Contains(fed, want) {
			t.Errorf("fed text = %q, want %q", fed, want)
		}
	}
	dedicated := strings.Join(BurnedBlocks(app.Burning{Used: 1, Added: 2}, "bia", flame, rules, now, name), "\n")
	if !strings.Contains(dedicated, "You threw 1 Coal into the flame! +2%\n💝 1 Coal dedicated to bia") {
		t.Errorf("dedicated panel = %q", dedicated)
	}
	if chat := Burned(app.Burning{Used: 1, Added: 5}, "", flame, rules, now, name); !strings.Contains(chat, "Use /fire festival feed") {
		t.Errorf("chat text = %q", chat)
	}
	post := strings.Join(DedicatedPostBlocks("ana", "bia", 1, flame, rules, now, name), "\n")
	if !strings.Contains(post, "ana threw 1 Coal into the demon's flame and dedicated it to bia!") {
		t.Errorf("dedicated post = %q", post)
	}
}

func TestBurnRejections(t *testing.T) {
	rules := core.DefaultFlameRules()
	for err, want := range map[error]string{
		app.ErrNoCoal:                   "no Coal",
		app.NotEnoughCoalError{Have: 2}: "only have 2 Coal",
		core.ErrFlameFull:               "cannot burn any higher",
		core.ErrFlameEventOver:          "event is over",
	} {
		if got := BurnRejection(err, rules); !strings.Contains(got, want) {
			t.Errorf("%v = %q, want %q", err, got, want)
		}
	}
	if got := BurnRejection(errors.New("disk full"), rules); got != "" {
		t.Errorf("an unexpected error = %q, want no text", got)
	}
}

func TestDemonGuideFollowsTheTuning(t *testing.T) {
	tuning := core.DefaultTuning()
	tuning.Flame.CoalPoints, tuning.Flame.DecayPoints = 8, 3
	guide := strings.Join(guideDemon(tuning), "\n")
	mod := strings.Join(modWorld(tuning), "\n")
	for name, text := range map[string]string{"guide": guide, "mod guide": mod} {
		if !strings.Contains(text, "adds 8%") || !strings.Contains(text, "3% every hour") {
			t.Errorf("%s does not use the tuning: %q", name, text)
		}
	}
	if !strings.Contains(guide, "/fire festival") || !strings.Contains(guide, "Dedicate to someone") || !strings.Contains(mod, "/fire festival") {
		t.Errorf("the guides do not describe the festival panel:\n%s\n%s", guide, mod)
	}
	tuning.Flame.DecayPoints = 0
	if text := strings.Join(guideDemon(tuning), "\n"); !strings.Contains(text, "never falls") {
		t.Errorf("guide with no decay = %q", text)
	}
}

func TestFlameRankingListsEverybodyWithinTheLimit(t *testing.T) {
	if empty := FlameRanking(core.Flame{}, name); !strings.Contains(empty, "Nobody has burned Coal") {
		t.Errorf("empty ranking = %q", empty)
	}
	burned := map[string]int64{"ana": 3, "bia": 12, "cris": 7, "duda": 2, "eva": 1}
	if text := FlameRanking(core.Flame{Burned: burned}, name); !strings.Contains(text, "🥇 bia · 12 Coal") || !strings.HasSuffix(text, "4. duda · 2 Coal\n5. eva · 1 Coal") {
		t.Errorf("ranking = %q", text)
	}
	many := make(map[string]int64)
	for i := range 500 {
		many[fmt.Sprintf("%019d", i)] = 1
	}
	flame := core.Flame{Burned: many}
	ranking := FlameRanking(flame, func(id string) string { return "<@" + id + ">" })
	blocks, _ := Guide(GuideDemon, core.DefaultTuning())
	if size := utf8.RuneCountInString(strings.Join(append(blocks, ranking), "")); size > 4000 {
		t.Errorf("the topic has %d characters, over Discord's 4000", size)
	}
	if shown := strings.Count(ranking, "<@"); !strings.HasSuffix(ranking, fmt.Sprintf("…and %d more", 500-shown)) || shown < 70 {
		t.Errorf("a long ranking shows %d players and ends with %q", shown, ranking[len(ranking)-30:])
	}
}

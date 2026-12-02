package web

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/NiltonDuarte/milky-xmas/src/internal/adapter/giftfixture"
	"github.com/NiltonDuarte/milky-xmas/src/internal/app"
	"github.com/NiltonDuarte/milky-xmas/src/internal/core"
)

func TestLocalGrinch(t *testing.T) {
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	store := &giftfixture.Store{}
	service := app.NewService(store, func() time.Time { return now }, func(int) int { return 0 })
	handler := newHandler(service, newGrinchFixture(func() time.Time { return now }, store, stepGrinchRules()))
	var shown string
	send := func(command, want string) {
		t.Helper()
		request := httptest.NewRequest(http.MethodPost, "/chat", strings.NewReader(url.Values{"command": {command}}.Encode()))
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		shown = response.Body.String()
		if response.Code != http.StatusOK || !strings.Contains(shown, want) {
			t.Fatalf("%s: %d %q, want %q", command, response.Code, response.Body, want)
		}
	}
	// pick clicks the final row's first button with the emoji, wherever the row has it now.
	pick := func(emoji, want string) {
		t.Helper()
		send("/grinch view", "final")
		for slot := range core.GrinchSnowballSlot + 1 {
			if number := strconv.Itoa(slot + 1); strings.Contains(shown, number+" "+emoji) {
				send("/grinch hit "+number, want)
				return
			}
		}
		t.Fatalf("no %s button in %q", emoji, shown)
	}
	send("/grinch summon", "🎅 0 ready")
	send("/grinch join", "🎅 1 ready")
	send("/grinch join", "🎅 1 ready")
	now = now.Add(time.Minute)
	send("/grinch view", "100.00/100% HP\nsnowballs")
	for range 24 {
		send("/grinch hit 1", "HP\nsnowballs")
	}
	send("/grinch hit 1", "75.00/100% HP\ndefense")
	send("/grinch view", "👽 The Grinch\n👽 “")
	// The deterministic board is 0b01010101. Slot 2 is an unsafe defense.
	send("/grinch hit 2", "was hit by a snowball: -20% HP")
	send("/grinch hit 2", "45.00/100% HP\nattack")
	for range 7 {
		send("/grinch hit 1", "HP\nattack")
	}
	send("/grinch hit 1", "5.00/100% HP\nfinal")
	pick("🎁", "5.00/100% HP\nfinal")
	send("/look in-your-stocking", "### 🎁 Gifts\n```\nNormal   1\n") // The 🎁 pick put a Normal gift in the stocking.
	pick("❄️", "5.00/100% HP\nfinal")
	pick("❄️", "5.00/100% HP\nfinal")
	send("/look in-your-stocking", "❄️ Normal   2\n")
	send("/look in-your-stocking", "Coal\n```\n0\n")
	send("/look in-your-stocking", "🟡 Yellow   0\n")
	for range 4 {
		pick("⚔️", "HP\nfinal")
	}
	pick("⚔️", "Damage leaderboard\n1. fixture — 100.00 dmg\n\nGift leaderboard\n1. fixture — 2\n\nSnowball leaderboard\n1. fixture — 2")
	send("/grinch view", "👽 Grinch · 0.00/100% HP")
	send("/look in-your-stocking", "❄️ Normal   2\n")
	send("/look in-your-stocking", "Coal\n```\n0\n")
	send("/look in-your-stocking", "🟡 Yellow   0\n")
	now = now.Add(time.Second)
	send("/grinch summon", "🎅 0 ready")
	send("/grinch join", "🎅 1 ready")
	send("/grinch join", "🎅 1 ready")
	now = now.Add(time.Minute)
	send("/grinch view", "100.00/100% HP\nsnowballs")
	now = now.Add(100 * time.Second)
	send("/grinch hit 1", "99.00/100% HP\nsnowballs")
	for range 23 {
		send("/grinch hit 1", "HP\nsnowballs")
	}
	send("/grinch hit 1", "75.00/100% HP\ndefense")
	now = now.Add(time.Minute)
	send("/grinch view", "75.00/100% HP\nescaped")
	send("/look in-your-stocking", "❄️ Normal   2\n")
	send("/look in-your-stocking", "Coal\n```\n1\n")
	send("/look in-your-stocking", "🟡 Yellow   1\n")

	// A group that does not bring the Grinch down to 75% in two minutes loses.
	now = now.Add(time.Second)
	send("/grinch summon", "🎅 0 ready")
	send("/grinch join", "🎅 1 ready")
	now = now.Add(time.Minute)
	send("/grinch hit 1", "99.00/100% HP\nsnowballs")
	now = now.Add(2 * time.Minute)
	send("/grinch view", "99.00/100% HP\nescaped")
}

// stepGrinchRules keeps small hits, so the walkthrough passes through each phase step by step.
func stepGrinchRules() core.GrinchRules {
	rules := classicFight(core.DefaultTuning().Grinch)
	rules.SnowballDamage, rules.AttackDamage, rules.AttackHeavyDamage, rules.FinalHitDamage = 100, 500, 525, 100
	return rules
}

// classicFight keeps the numbers these tests were written for: fixed damage, no wait between
// clicks, no counterattack, no last chance, and a one-minute fight clock.
func classicFight(rules core.GrinchRules) core.GrinchRules {
	rules.HitsPerPlayer, rules.MinHits, rules.ClickCooldown, rules.CounterattackPercent = 0, 0, 0, 0
	rules.LastChance = 0
	rules.FightDuration = time.Minute
	rules.DefensePerPlayer, rules.DefenseMinimum, rules.DefenseMaxDefenses = 0, 0, 6
	return rules
}

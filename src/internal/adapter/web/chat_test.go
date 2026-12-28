package web_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/NiltonDuarte/milky-xmas/src/internal/adapter/giftfixture"
	"github.com/NiltonDuarte/milky-xmas/src/internal/adapter/web"
	"github.com/NiltonDuarte/milky-xmas/src/internal/app"
	"github.com/NiltonDuarte/milky-xmas/src/internal/core"
)

func TestChatPage(t *testing.T) {
	response := httptest.NewRecorder()
	web.NewHandler(app.Service{}, nil).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/", nil))

	if response.Code != http.StatusOK {
		t.Fatalf("GET / returned %d", response.Code)
	}
	for _, fragment := range []string{`role="log"`, `action="/chat"`, `name="command"`} {
		if !strings.Contains(response.Body.String(), fragment) {
			t.Errorf("chat page is missing %q", fragment)
		}
	}
}

func TestChatCommands(t *testing.T) {
	handler := web.NewHandler(app.NewService(&giftfixture.Store{}, time.Now, func(int) int { return 0 }), nil)
	for _, tt := range []struct {
		name, input, origin, reply string
		status                     int
	}{
		{name: "guide", input: "/guide", status: http.StatusOK},
		{name: "unknown", input: "/unknown", status: http.StatusBadRequest, reply: "Unknown command. Try /daily claim, /advent calendar, /grinch view, /send gift, /open gift, /snowman build, /naughty or-nice-list, /look in-your-stocking, /water, /fire festival, /spirit, /stats, /guide, /mod-guide, or /help me-milky."},
		{name: "missing slash", input: "guide", status: http.StatusBadRequest, reply: "Unknown command. Try /daily claim, /advent calendar, /grinch view, /send gift, /open gift, /snowman build, /naughty or-nice-list, /look in-your-stocking, /water, /fire festival, /spirit, /stats, /guide, /mod-guide, or /help me-milky."},
		{name: "help after error", input: "/help me-milky", status: http.StatusOK},
		{name: "foreign origin", input: "/guide", origin: "https://example.org", status: http.StatusForbidden},
	} {
		t.Run(tt.name, func(t *testing.T) {
			form := url.Values{"command": {tt.input}}
			request := httptest.NewRequest(http.MethodPost, "/chat", strings.NewReader(form.Encode()))
			request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			if tt.origin != "" {
				request.Header.Set("Origin", tt.origin)
			}
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)

			if response.Code != tt.status {
				t.Fatalf("POST /chat returned %d, want %d", response.Code, tt.status)
			}
			if tt.reply != "" {
				if got := strings.TrimSpace(response.Body.String()); got != tt.reply {
					t.Errorf("reply = %q, want %q", got, tt.reply)
				}
			}
		})
	}
}

func TestDailyClaimInChat(t *testing.T) {
	first := time.Date(2026, 12, 1, 18, 0, 0, 0, time.UTC)
	now := first
	roll := 0
	handler := web.NewHandler(app.NewService(&giftfixture.Store{}, func() time.Time { return now }, func(n int) int {
		if n == core.NeutralRolls && roll == 9 {
			return core.NeutralRolls - 1 // The second neutral claim draws Coal.
		}
		return roll
	}), nil)
	for _, step := range []struct {
		elapsed time.Duration
		roll    int
		reply   string
	}{
		{0, 0, "## 🎅🏻 Christmas won’t be Christmas without any presents.\n```\nYou collected 1 gift 🎁.\nGift rarity · normal ·\n```\n⚖️ Neutral: one gift today (a 50% chance; otherwise Coal)."},
		{30 * time.Minute, 3, "🎅 You already got the gift for today, the next gift 🎁 is in 23 hours 30 minutes."},
		{24*time.Hour - time.Second, 6, "🎅 You already got the gift for today, the next gift 🎁 is in 1 minute."},
		{24 * time.Hour, 9, "## 🌑 Coal in your stocking\n```\nYou got 1 Coal today.\n```\n⚖️ Neutral: a gift had a 50% chance. It grows toward the Nice list and shrinks toward the Naughty list."},
	} {
		now = first.Add(step.elapsed)
		roll = step.roll
		form := url.Values{"command": {"/daily claim"}}
		request := httptest.NewRequest(http.MethodPost, "/chat", strings.NewReader(form.Encode()))
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != http.StatusOK || response.Body.String() != step.reply {
			t.Errorf("claim at %v got %d %q, want %q", now, response.Code, response.Body, step.reply)
		}
	}
}

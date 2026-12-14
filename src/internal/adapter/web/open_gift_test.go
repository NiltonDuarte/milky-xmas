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

func TestOpenSeveralGiftsInChat(t *testing.T) {
	store := &giftfixture.Store{}
	member := app.Member{ServerID: "local", UserID: "fixture"}
	if saved, err := store.Save(t.Context(), app.GiftUpdate{Member: member, Next: core.GiftRecord{Inventory: core.Inventory{Rare: 4}}}); err != nil || !saved {
		t.Fatalf("seed = %v, %v", saved, err)
	}
	// Every roll is the first surprise of the rarity: three Snowballs for a rare gift.
	// No snowman items here, so the replies hold only the surprises: another test covers the items.
	noItems := core.DefaultTuning()
	noItems.SnowmanDrops = core.SnowmanDropChances{}
	handler := web.NewHandler(app.NewService(store, time.Now, func(int) int { return 0 }).WithTuning(noItems), nil)
	for _, step := range []struct {
		command string
		code    int
		reply   string
	}{
		{"/open gift rare 5", http.StatusBadRequest, "You don't have that many gifts of that rarity."},
		{"/open gift rare 0", http.StatusBadRequest, "Open from 1 to 50 gifts at a time."},
		{"/open gift rare 1.5", http.StatusBadRequest, "Open from 1 to 50 gifts at a time."},
		{"/open gift rare 3", http.StatusOK, "🎁 You opened 3 rare gifts! You found:\n❄️ 9 Snowballs"},
		{"/open gift rare", http.StatusOK, "🎁 You opened a rare gift!\n❄️ You found 3 Snowballs."},
		{"/open gift rare", http.StatusBadRequest, "You don't have a gift of that rarity."},
	} {
		request := httptest.NewRequest(http.MethodPost, "/chat", strings.NewReader("command="+url.QueryEscape(step.command)))
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		if got := strings.TrimSpace(recorder.Body.String()); recorder.Code != step.code || got != step.reply {
			t.Errorf("%s = %d %q", step.command, recorder.Code, got)
		}
	}
}

func TestOpenGiftInChatReportsSnowmanItems(t *testing.T) {
	store := &giftfixture.Store{}
	member := app.Member{ServerID: "local", UserID: "fixture"}
	if saved, err := store.Save(t.Context(), app.GiftUpdate{Member: member, Next: core.GiftRecord{Inventory: core.Inventory{Epic: 2}}}); err != nil || !saved {
		t.Fatalf("seed = %v, %v", saved, err)
	}
	// An epic gift always holds an item.
	handler := web.NewHandler(app.NewService(store, time.Now, func(int) int { return 0 }), nil)
	request := httptest.NewRequest(http.MethodPost, "/chat", strings.NewReader("command="+url.QueryEscape("/open gift epic")))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if got := recorder.Body.String(); recorder.Code != http.StatusOK || !strings.Contains(got, "⛄ You also found a snowman item: **Santa hat (hat)**!") {
		t.Fatalf("reply = %d %q", recorder.Code, got)
	}
}

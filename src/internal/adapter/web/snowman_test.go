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

func TestSnowmanInChat(t *testing.T) {
	store := &giftfixture.Store{}
	member := app.Member{ServerID: "local", UserID: "fixture"}
	if saved, err := store.Save(t.Context(), app.GiftUpdate{Member: member, Next: core.GiftRecord{Inventory: core.Inventory{Snowballs: 6, YellowSnowballs: 20}}}); err != nil || !saved {
		t.Fatal(saved, err)
	}
	store.GrantSnowmanItems(member,
		core.SnowmanItem{Part: core.SnowmanHat, Option: "santa"}, core.SnowmanItem{Part: core.SnowmanHat, Option: "antlers"},
		core.SnowmanItem{Part: core.SnowmanEyes, Option: "lashes"})
	handler := web.NewHandler(app.NewService(store, time.Now, func(int) int { return 0 }).WithTuning(priceFive()), nil)
	for _, step := range []struct {
		command string
		status  int
		contain string
	}{
		{"/snowman", http.StatusBadRequest, "Use /snowman build"},
		{"/snowman options", http.StatusOK, "hat: none, santa, antlers, devil (not found yet), scout (not found yet), fairy (not found yet), bunny (not found yet), hijab (not found yet), cow (not found yet), goat (not found yet), hen (not found yet), angel (Nice list), horns (Naughty list)"},
		{"/snowman view", http.StatusOK, "You have no snowman yet."},
		{"/snowman view friend", http.StatusOK, "friend has no snowman yet."},
		{"/snowman build hat=angel", http.StatusBadRequest, "Only the Nice list can wear the angel horns."},
		{"/snowman build hat=devil", http.StatusBadRequest, "You have not found the devil horns yet."},
		{"/snowman build hat=top-hat", http.StatusBadRequest, "Unknown choice hat=top-hat"},
		{"/snowman build hat=santa eyes=lashes", http.StatusOK, "**Your snowman is built!** It cost 5 Snowballs, and you have 1 left."},
		{"/snowman view", http.StatusOK, "**Hat:** Santa hat"},
		{"/snowman build hat=antlers", http.StatusOK, "**Your snowman was changed.** That was free."},
		{"/snowman view", http.StatusOK, "**Eyes:** Lashes"},
	} {
		request := httptest.NewRequest(http.MethodPost, "/chat", strings.NewReader(url.Values{"command": {step.command}}.Encode()))
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != step.status || !strings.Contains(response.Body.String(), step.contain) {
			t.Errorf("%s returned %d %q, want %d containing %q", step.command, response.Code, response.Body.String(), step.status, step.contain)
		}
	}
}

func TestSnowmanNeedsTheSnowballsInChat(t *testing.T) {
	handler := web.NewHandler(app.NewService(&giftfixture.Store{}, time.Now, func(int) int { return 0 }).WithTuning(priceFive()), nil)
	request := httptest.NewRequest(http.MethodPost, "/chat", strings.NewReader(url.Values{"command": {"/snowman build"}}.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest || !strings.Contains(response.Body.String(), "A snowman costs 5 Snowballs and you have 0.") {
		t.Fatalf("got %d %q", response.Code, response.Body.String())
	}
}

// priceFive is the default tuning with the build price these tests were written for.
func priceFive() core.Tuning {
	tuning := core.DefaultTuning()
	tuning.SnowmanPrice = 5
	return tuning
}

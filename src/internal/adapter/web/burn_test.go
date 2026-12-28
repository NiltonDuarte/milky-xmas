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

func chat(t *testing.T, handler http.Handler, command string) (int, string) {
	t.Helper()
	request := httptest.NewRequest(http.MethodPost, "/chat", strings.NewReader(url.Values{"command": {command}}.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response.Code, response.Body.String()
}

func TestFireFestivalInChat(t *testing.T) {
	store := &giftfixture.Store{}
	player := app.Member{ServerID: "local", UserID: "fixture"}
	if saved, err := store.Save(t.Context(), app.GiftUpdate{Member: player, Next: core.GiftRecord{Aura: 7, Inventory: core.Inventory{Coal: 4}}}); err != nil || !saved {
		t.Fatalf("seed Coal = %v, %v", saved, err)
	}
	tuning := core.DefaultTuning()
	tuning.Flame.StartLevel = 50
	service := app.NewService(store, time.Now, func(int) int { return 0 }).WithTuning(tuning)
	handler := web.NewHandler(service, nil)

	for _, step := range []struct {
		command string
		code    int
		want    []string
	}{
		{"/fire festival", http.StatusOK, []string{"The Demon's Flame", "50%", "Nobody has burned Coal", "Use /fire festival feed"}},
		{"/fire festival feed", http.StatusOK, []string{"You threw 1 Coal into the flame! +5%", "You have **3 Coal** left", "55%", "fixture · 1 Coal"}},
		{"/fire festival dedicate friend", http.StatusOK, []string{"You threw 1 Coal into the flame! +5%", "1 Coal dedicated to friend", "60%", "fixture · 2 Coal"}},
		{"/guide demon", http.StatusOK, []string{"🥇 fixture · 2 Coal"}},
		{"/fire festival dedicate fixture", http.StatusOK, []string{"Choose another player"}},
		{"/fire festival dedicate", http.StatusBadRequest, []string{"Use /fire festival"}},
		{"/fire festival feed", http.StatusOK, []string{"65%", "You have **1 Coal** left"}},
		{"/fire festival feed", http.StatusOK, []string{"70%", "You have **0 Coal** left"}},
		{"/fire festival feed", http.StatusOK, []string{"You have no Coal to burn."}},
		{"/fire", http.StatusBadRequest, []string{"Use /fire festival, /fire festival feed or /fire festival dedicate <player>."}},
		{"/burn coal", http.StatusBadRequest, []string{"Unknown command"}},
	} {
		code, body := chat(t, handler, step.command)
		if code != step.code {
			t.Errorf("%s = %d %q, want %d", step.command, code, body, step.code)
		}
		for _, want := range step.want {
			if !strings.Contains(body, want) {
				t.Errorf("%s = %q, want it to contain %q", step.command, body, want)
			}
		}
	}
	if record, err := store.Load(t.Context(), player); err != nil || record.Inventory.Coal != 0 || record.Aura != 7 {
		t.Fatalf("player after burning = %+v, %v; want no Coal and the aura still 7", record, err)
	}
}

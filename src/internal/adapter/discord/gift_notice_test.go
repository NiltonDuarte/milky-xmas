package discord

import (
	"encoding/json"
	"net/http"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/NiltonDuarte/milky-xmas/src/internal/adapter/giftstore"
	"github.com/NiltonDuarte/milky-xmas/src/internal/app"
	"github.com/NiltonDuarte/milky-xmas/src/internal/core"
	"github.com/bwmarrin/discordgo"
)

func TestSendGiftAnnouncesTheRecipientWithoutTheSender(t *testing.T) {
	store, err := giftstore.OpenSQLite(t.Context(), filepath.Join(t.TempDir(), "notice.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	setup := app.NewGuildSetup(store)
	b := bot{guildID: "200", setup: setup, service: app.NewService(store, time.Now, func(int) int { return 0 })}
	sender := app.Member{ServerID: "200", UserID: "400"}
	if saved, err := store.Save(t.Context(), app.GiftUpdate{Member: sender, Next: core.GiftRecord{Inventory: core.Inventory{Rare: 3, Coal: 1}}}); err != nil || !saved {
		t.Fatalf("seed = %v, %v", saved, err)
	}
	choose := func(channel string, choice app.ChannelChoice) {
		t.Helper()
		if _, err := setup.Configure(t.Context(), "200", channel, true, choice, nil); err != nil {
			t.Fatal(err)
		}
	}
	choose("700", app.ChannelChoice{Commands: true})

	// send runs /send gift and returns the requests in order, with the notice posted, if any.
	send := func(item string, quantity float64, postStatus int) ([]string, *discordgo.MessageSend) {
		t.Helper()
		session, err := discordgo.New("Bot fixture")
		if err != nil {
			t.Fatal(err)
		}
		session.MaxRestRetries = 0
		var requests []string
		var notice *discordgo.MessageSend
		session.Client.Transport = transportFunc(func(r *http.Request) (*http.Response, error) {
			switch {
			case r.Method == http.MethodPatch:
				requests = append(requests, "reply")
				return fakeResponse(http.StatusOK, `{"id":"1"}`), nil
			case r.URL.Path == "/api/v"+discordgo.APIVersion+"/channels/800/messages":
				requests = append(requests, "notice")
				if err := json.NewDecoder(r.Body).Decode(&notice); err != nil {
					t.Fatal(err)
				}
				return fakeResponse(postStatus, `{"id":"2"}`), nil
			default:
				requests = append(requests, "acknowledge")
				return fakeResponse(http.StatusNoContent, ""), nil
			}
		})
		b.handleInteraction(session, &discordgo.InteractionCreate{Interaction: &discordgo.Interaction{
			ID: "300", AppID: "100", Token: "fixture-token", GuildID: "200", ChannelID: "700", Type: discordgo.InteractionApplicationCommand,
			Member: &discordgo.Member{User: &discordgo.User{ID: sender.UserID}},
			Data: discordgo.ApplicationCommandInteractionData{
				CommandType: discordgo.ChatApplicationCommand, Name: "send",
				Options: []*discordgo.ApplicationCommandInteractionDataOption{{Type: discordgo.ApplicationCommandOptionSubCommand, Name: "gift", Options: []*discordgo.ApplicationCommandInteractionDataOption{
					{Type: discordgo.ApplicationCommandOptionUser, Name: "recipient", Value: "500"},
					{Type: discordgo.ApplicationCommandOptionString, Name: "item", Value: item},
					{Type: discordgo.ApplicationCommandOptionInteger, Name: "quantity", Value: quantity},
				}}},
				Resolved: &discordgo.ApplicationCommandInteractionDataResolved{
					Users:   map[string]*discordgo.User{"500": {ID: "500"}},
					Members: map[string]*discordgo.Member{"500": {Nick: "Bob"}},
				},
			},
		}})
		return requests, notice
	}

	if requests, _ := send("rare", 1, http.StatusOK); !slices.Equal(requests, []string{"acknowledge", "reply"}) {
		t.Fatalf("without a notice channel = %q", requests)
	}
	choose("800", app.ChannelChoice{GiftNotices: new(true)})
	for _, step := range []struct {
		item     string
		quantity float64
		status   int
		content  string
	}{
		{"rare", 2, http.StatusOK, "<@500>❕  A secret someone sent you 2 🎁 rare gifts."},
		{"coal", 1, http.StatusForbidden, "<@500>❕  A secret someone sent you 1 🌑 Coal."},
	} {
		requests, notice := send(step.item, step.quantity, step.status)
		if !slices.Equal(requests, []string{"acknowledge", "reply", "notice"}) {
			t.Fatalf("requests = %q", requests)
		}
		if notice.Content != step.content || notice.AllowedMentions == nil || len(notice.AllowedMentions.Parse) != 0 ||
			!slices.Equal(notice.AllowedMentions.Users, []string{"500"}) {
			t.Fatalf("notice = %q %+v", notice.Content, notice.AllowedMentions)
		}
	}
	if requests, _ := send("epic", 1, http.StatusOK); !slices.Equal(requests, []string{"acknowledge", "reply"}) {
		t.Fatalf("a refused send = %q", requests)
	}
}

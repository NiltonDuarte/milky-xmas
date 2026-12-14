package discord

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/NiltonDuarte/milky-xmas/src/internal/adapter/giftfixture"
	"github.com/NiltonDuarte/milky-xmas/src/internal/app"
	"github.com/NiltonDuarte/milky-xmas/src/internal/core"
	"github.com/bwmarrin/discordgo"
)

func TestOpenSeveralGiftsAcknowledgesFirst(t *testing.T) {
	quantityOption := openCommand().Options[0].Options[1]
	if quantityOption.Name != "quantity" || quantityOption.Required || *quantityOption.MinValue != 1 || quantityOption.MaxValue != core.MaxOpenedGifts {
		t.Fatalf("quantity option = %+v", quantityOption)
	}
	store := &giftfixture.Store{}
	member := app.Member{ServerID: "200", UserID: "400"}
	if saved, err := store.Save(t.Context(), app.GiftUpdate{Member: member, Next: core.GiftRecord{Inventory: core.Inventory{Rare: 4}}}); err != nil || !saved {
		t.Fatalf("seed = %v, %v", saved, err)
	}
	// No snowman items here, so the replies hold only the surprises.
	noItems := core.DefaultTuning()
	noItems.SnowmanDrops = core.SnowmanDropChances{}
	b := bot{guildID: member.ServerID, service: app.NewService(store, time.Now, func(int) int { return 0 }).WithTuning(noItems)}
	for _, step := range []struct {
		quantity float64
		reply    string
		left     int64
	}{
		{5, "You don't have that many gifts of that rarity.", 4},
		{1.5, "Open from 1 to 50 gifts at a time.", 4},
		{3, "🎁 You opened 3 rare gifts! You found:\n❄️ 9 Snowballs", 1},
	} {
		session, err := discordgo.New("Bot fixture")
		if err != nil {
			t.Fatal(err)
		}
		calls := 0
		session.Client.Transport = transportFunc(func(r *http.Request) (*http.Response, error) {
			calls++
			if calls == 1 {
				// Nothing is opened before Discord is answered.
				if record, err := store.Load(r.Context(), member); err != nil || record.Inventory.Rare != 4 {
					t.Errorf("before the acknowledgement = %+v, %v", record, err)
				}
				return fakeResponse(http.StatusNoContent, ""), nil
			}
			var edit discordgo.WebhookEdit
			if err := json.NewDecoder(r.Body).Decode(&edit); err != nil {
				t.Fatal(err)
			}
			if edit.Content == nil || *edit.Content != step.reply {
				t.Errorf("open %v = %+v", step.quantity, edit.Content)
			}
			return fakeResponse(http.StatusOK, `{"id":"1"}`), nil
		})
		b.handleInteraction(session, &discordgo.InteractionCreate{Interaction: &discordgo.Interaction{
			ID: "300", AppID: "100", Token: "fixture-token", GuildID: member.ServerID, Type: discordgo.InteractionApplicationCommand,
			Member: &discordgo.Member{User: &discordgo.User{ID: member.UserID}},
			Data: discordgo.ApplicationCommandInteractionData{
				CommandType: discordgo.ChatApplicationCommand, Name: "open",
				Options: []*discordgo.ApplicationCommandInteractionDataOption{{Type: discordgo.ApplicationCommandOptionSubCommand, Name: "gift", Options: []*discordgo.ApplicationCommandInteractionDataOption{
					{Type: discordgo.ApplicationCommandOptionString, Name: "rarity", Value: "rare"},
					{Type: discordgo.ApplicationCommandOptionInteger, Name: "quantity", Value: step.quantity},
				}}},
			},
		}})
		record, err := store.Load(t.Context(), member)
		if calls != 2 || err != nil || record.Inventory.Rare != step.left {
			t.Errorf("open %v: %d requests, %+v, %v", step.quantity, calls, record.Inventory, err)
		}
	}
}

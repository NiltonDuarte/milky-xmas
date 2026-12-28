package discord

import (
	"context"
	"errors"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"github.com/NiltonDuarte/milky-xmas/src/internal/adapter/giftstore"
	"github.com/NiltonDuarte/milky-xmas/src/internal/app"
	"github.com/bwmarrin/discordgo"
)

// Another bot with the same token serves the other server, so this one must not react there even if
// its own database knows that server's channels.
func TestEventsOfAnotherServerAreIgnored(t *testing.T) {
	ctx := t.Context()
	store, err := giftstore.OpenSQLite(ctx, filepath.Join(t.TempDir(), "gifts.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	setup := app.NewGuildSetup(store)
	quotes := true
	if saved, err := setup.Configure(ctx, "201", "700", true, app.ChannelChoice{Commands: true, Boss: true, Quotes: &quotes}, nil); err != nil || !saved {
		t.Fatalf("configure channel = %v, %v", saved, err)
	}
	session, err := discordgo.New("Bot fixture")
	if err != nil {
		t.Fatal(err)
	}
	session.Client.Transport = transportFunc(func(r *http.Request) (*http.Response, error) {
		t.Errorf("reacted to another server: %s %s", r.Method, r.URL.Path)
		return fakeResponse(http.StatusOK, `{"id":"1"}`), nil
	})
	service := app.NewService(store, time.Now, func(int) int { return 0 })
	channels := &grinchChannels{ctx: ctx, setup: setup, workers: make(map[grinchChannel]grinchWorker)}
	b := bot{
		guildID: "200", service: service, setup: setup, grinches: channels,
		drops: newDropBot(app.NewActivityDrops(service)), quotes: app.NewQuoteFeed(service), avatars: newAvatarEmojis(session, "200"),
	}
	user := &discordgo.User{ID: "300", Avatar: "abc"}

	b.guildAvailable(ctx, session, &discordgo.Guild{ID: "201"})
	if len(channels.workers) != 0 {
		t.Error("started a Grinch in another server")
	}
	for range 50 {
		event := &discordgo.MessageCreate{Message: &discordgo.Message{GuildID: "201", ChannelID: "700", Author: user}}
		b.seeAuthor(event)
		b.observeDrop(session, event)
		b.observeQuote(session, event)
	}
	member := &discordgo.Member{User: user, Permissions: discordgo.PermissionAdministrator}
	for _, name := range []string{"daily", "setup", "water", "stats", "guide", "throw"} {
		b.handleInteraction(session, &discordgo.InteractionCreate{Interaction: &discordgo.Interaction{
			ID: "1", AppID: "100", Token: "token", GuildID: "201", ChannelID: "700", Member: member,
			Type: discordgo.InteractionApplicationCommand,
			Data: discordgo.ApplicationCommandInteractionData{Name: name, CommandType: discordgo.ChatApplicationCommand},
		}})
	}
	for _, id := range []string{"drop:1:0", "advent:1", "stats:x", "guide:x", "modguide:x", elfButtonID, "grinch:join"} {
		b.handleInteraction(session, &discordgo.InteractionCreate{Interaction: &discordgo.Interaction{
			ID: "1", AppID: "100", Token: "token", GuildID: "201", ChannelID: "700", Member: member,
			Type: discordgo.InteractionMessageComponent,
			Data: discordgo.MessageComponentInteractionData{CustomID: id},
		}})
	}
	if len(b.avatars.queue) != 0 {
		t.Error("asked for the avatar of a player in another server")
	}
}

func TestRunRequiresAServer(t *testing.T) {
	if err := Run(t.Context(), "token", "", app.Service{}, nil, nil, nil, nil); err == nil {
		t.Error("started without a server")
	}
}

func TestAwaitInviteRegistersOnceInvited(t *testing.T) {
	checks, attempts := 0, 0
	joined := func() bool {
		checks++
		return checks > 2
	}
	awaitInvite(t.Context(), time.Millisecond, joined, func() error {
		if checks <= 2 {
			t.Error("registered commands before the invite")
		}
		attempts++
		if attempts == 1 {
			return errors.New("missing access")
		}
		return nil
	})
	if attempts != 2 {
		t.Errorf("registration attempts = %d, want a failure and one success", attempts)
	}
}

func TestAwaitInviteStopsWithTheBot(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	awaitInvite(ctx, time.Millisecond, func() bool { cancel(); return false }, func() error {
		t.Error("registered commands without an invite")
		return nil
	})
}

func TestInServerUsesOnlyTheConfiguredServer(t *testing.T) {
	session, err := discordgo.New("Bot fixture")
	if err != nil {
		t.Fatal(err)
	}
	b := bot{guildID: "200"}
	if err := session.State.GuildAdd(&discordgo.Guild{ID: "201"}); err != nil {
		t.Fatal(err)
	}
	if b.inServer(session) {
		t.Error("another server counted as the configured one")
	}
	// Discord lists a joined server as unavailable until it sends the details.
	if err := session.State.GuildAdd(&discordgo.Guild{ID: "200", Unavailable: true}); err != nil {
		t.Fatal(err)
	}
	if !b.inServer(session) {
		t.Error("the configured server was not recognized")
	}
}

func TestDiscordConnectionsCloseBeforeDiscordResetsThem(t *testing.T) {
	transport := discordTransport()
	if transport.IdleConnTimeout <= 0 || transport.IdleConnTimeout >= 45*time.Second {
		t.Errorf("idle timeout = %v, want under the 45 seconds a connection was seen to survive", transport.IdleConnTimeout)
	}
	if transport.Proxy == nil || transport.TLSHandshakeTimeout == 0 {
		t.Error("lost the default transport settings")
	}
}

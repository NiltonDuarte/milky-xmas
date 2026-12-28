package discord

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/NiltonDuarte/milky-xmas/src/internal/adapter/flameart"
	"github.com/NiltonDuarte/milky-xmas/src/internal/adapter/gifttext"
	"github.com/NiltonDuarte/milky-xmas/src/internal/adapter/snowmanart"
	"github.com/NiltonDuarte/milky-xmas/src/internal/app"
	"github.com/NiltonDuarte/milky-xmas/src/internal/core"
	"github.com/bwmarrin/discordgo"
)

type bot struct {
	guildID  string
	service  app.Service
	setup    *app.GuildSetup
	grinches *grinchChannels
	drops    *dropBot
	tree     *app.Tree
	flame    *app.Flame
	quotes   *app.QuoteFeed
	avatars  *avatarEmojis // Nil shows mentions without avatars.
	// flameArt draws the festival picture of a stage. Nil leaves the picture out.
	flameArt func(core.FlameStage) ([]byte, error)
}

func Run(ctx context.Context, token, guildID string, service app.Service, setup *app.GuildSetup, encounter func(string, string) *app.GrinchEncounter, tree *app.Tree, flame *app.Flame) error {
	if guildID == "" {
		return errors.New("a Discord server is required")
	}
	runCtx, stop := context.WithCancel(ctx)
	channels := &grinchChannels{ctx: runCtx, setup: setup, build: encounter, workers: make(map[grinchChannel]grinchWorker)}
	defer func() {
		stop()
		channels.wait()
	}()
	b := bot{guildID: guildID, service: service, setup: setup, grinches: channels, drops: newDropBot(app.NewActivityDrops(service)), tree: tree, flame: flame, quotes: app.NewQuoteFeed(service), flameArt: flameart.Render}
	session, err := discordgo.New("Bot " + token)
	if err != nil {
		return fmt.Errorf("create Discord session: %w", err)
	}
	session.Client.Transport = discordTransport()
	session.Identify.Intents = discordgo.IntentGuilds | discordgo.IntentGuildMessages
	b.avatars = newAvatarEmojis(session, guildID)
	channels.avatars, b.drops.avatars = b.avatars, b.avatars
	session.AddHandler(func(s *discordgo.Session, event *discordgo.GuildCreate) {
		b.guildAvailable(runCtx, s, event.Guild)
	})
	session.AddHandler(func(_ *discordgo.Session, event *discordgo.GuildDelete) {
		if event.Guild != nil && b.permitsGuild(event.ID) {
			channels.remove(event.ID)
		}
	})
	session.AddHandler(func(s *discordgo.Session, event *discordgo.MessageCreate) {
		b.seeAuthor(event)
		b.observeDrop(s, event)
		b.observeQuote(s, event)
		if worker := channels.get(event.GuildID, event.ChannelID); worker != nil {
			worker.observe(s, event)
		}
	})
	go func() {
		if err := snowmanart.Preload(); err != nil {
			log.Printf("Could not read the snowman pictures: %v", err)
		}
	}()
	session.AddHandler(b.handleInteraction)
	if err := session.Open(); err != nil {
		return fmt.Errorf("open Discord gateway: %w", err)
	}
	defer session.Close()
	invited := b.inServer(session)
	if invited {
		if err := b.registerCommands(ctx, session); err != nil {
			return err
		}
	}
	self, err := session.User("@me", discordgo.WithContext(ctx))
	if err != nil {
		return fmt.Errorf("look up Discord bot user: %w", err)
	}
	go b.avatars.run(runCtx, self.ID) // A bot's user ID is its application ID.
	if invited {
		log.Printf("Discord bot ready with /setup and gameplay commands (serving Discord server %s)", guildID)
	} else {
		log.Printf("Discord bot ready, waiting to be invited to Discord server %s", guildID)
		go awaitInvite(runCtx, inviteCheckInterval,
			func() bool { return b.inServer(session) },
			func() error { return b.registerCommands(runCtx, session) })
	}
	<-ctx.Done()
	return nil
}

// discordIdleTimeout is shorter than the time after which Discord's servers reset an idle
// connection, measured from the production VM at between 45 and 70 seconds. Go keeps idle
// connections for 90 seconds by default and retries only lookups on a reset connection, so an
// acknowledgement sent over a stale connection fails and the player sees no response.
const discordIdleTimeout = 30 * time.Second

func discordTransport() *http.Transport {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.IdleConnTimeout = discordIdleTimeout
	return transport
}

const inviteCheckInterval = 30 * time.Second

// inServer reports whether the connected bot is a member of its server.
func (b bot) inServer(session *discordgo.Session) bool {
	_, err := session.State.Guild(b.guildID)
	return err == nil
}

// awaitInvite registers the commands once the bot joins its server. It keeps trying after a failure,
// for example an invite without permission to add commands that is corrected later.
func awaitInvite(ctx context.Context, interval time.Duration, joined func() bool, register func() error) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		if !joined() {
			continue
		}
		if err := register(); err != nil {
			log.Printf("Joined the Discord server, but could not add the commands yet: %v", err)
			continue
		}
		log.Print("Joined the Discord server and added the commands")
		return
	}
}

func (b bot) registerCommands(ctx context.Context, session *discordgo.Session) error {
	user, err := session.User("@me", discordgo.WithContext(ctx))
	if err != nil {
		return fmt.Errorf("look up Discord bot user: %w", err)
	}
	commands := []*discordgo.ApplicationCommand{
		dailyCommand(),
		sendCommand(),
		openCommand(),
		auraCommand(),
		{
			Type:        discordgo.ChatApplicationCommand,
			Name:        app.LookCommand,
			Description: "Look at your items",
			Options: []*discordgo.ApplicationCommandOption{
				{Type: discordgo.ApplicationCommandOptionSubCommand, Name: app.StockingSubcommand, Description: "View your gift and item inventory"},
			},
		},
		adventCommand(),
		grinchCommand(),
		throwCommand(),
		snowmanCommand(),
		waterCommand(),
		fireCommand(),
		spiritCommand(),
		statsCommand(),
		guideCommand(),
		modGuideCommand(),
		elfArmyCommand(),
		helpCommand(),
		setupCommand(),
	}
	// One request replaces the whole list and removes commands this bot no longer offers, such as
	// the old /socks. Creating them one by one hit Discord's rate limit and took a minute.
	if _, err := session.ApplicationCommandBulkOverwrite(user.ID, b.guildID, commands, discordgo.WithContext(ctx)); err != nil {
		return fmt.Errorf("register the commands in Discord server %s: %w", b.guildID, err)
	}
	return nil
}

func (b bot) handleInteraction(session *discordgo.Session, event *discordgo.InteractionCreate) {
	if !b.permitsGuild(event.GuildID) {
		return
	}
	if event.Member != nil {
		member := *event.Member
		member.GuildID = event.GuildID
		b.avatars.see(&member)
	}
	if event.Type == discordgo.InteractionMessageComponent {
		data, ok := event.Data.(discordgo.MessageComponentInteractionData)
		if ok && strings.HasPrefix(data.CustomID, "drop:") && b.drops != nil {
			b.drops.button(session, event.Interaction)
		} else if ok && strings.HasPrefix(data.CustomID, adventButtonPrefix) {
			b.adventButton(session, event.Interaction)
		} else if ok && strings.HasPrefix(data.CustomID, "fire:") {
			b.fireComponent(session, event.Interaction, data)
		} else if ok && strings.HasPrefix(data.CustomID, snowmanPrefix) {
			b.snowmanComponent(session, event.Interaction, data)
		} else if ok && strings.HasPrefix(data.CustomID, "stats:") {
			b.statsSelect(session, event.Interaction, data)
		} else if ok && strings.HasPrefix(data.CustomID, "guide:") {
			b.guideSelect(session, event.Interaction, data)
		} else if ok && strings.HasPrefix(data.CustomID, "modguide:") {
			b.modGuideSelect(session, event.Interaction, data)
		} else if ok && data.CustomID == elfButtonID {
			b.elfButton(session, event.Interaction)
		} else if ok && strings.HasPrefix(data.CustomID, "grinch:") {
			if worker := b.grinches.get(event.GuildID, event.ChannelID); worker != nil {
				worker.button(session, event.Interaction)
			} else {
				replyChannelDenied(session, event.Interaction, "The Grinch is disabled in this channel.")
			}
		}
		return
	}

	if event.Type != discordgo.InteractionApplicationCommand && event.Type != discordgo.InteractionApplicationCommandAutocomplete {
		return
	}
	data, ok := event.Data.(discordgo.ApplicationCommandInteractionData)
	if !ok || data.CommandType != discordgo.ChatApplicationCommand {
		return
	}

	if event.Type == discordgo.InteractionApplicationCommandAutocomplete {
		if data.Name == throwCommandName && b.setup != nil {
			b.autocompleteSnowball(session, event.Interaction, data)
		}
		return
	}

	if b.setup != nil {
		if data.Name == setupCommandName {
			b.handleSetup(session, event.Interaction, data.Options)
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		settings, err := b.setup.Settings(ctx, event.GuildID)
		cancel()
		if err != nil {
			logInteractionError(event.ID, "load channel permissions", err)
			replyChannelDenied(session, event.Interaction, "Could not check which channels are enabled.")
			return
		}
		if !settings.Channels[event.ChannelID].Commands {
			replyChannelDenied(session, event.Interaction, "Commands are disabled in this channel. Ask a moderator to use /setup channel.")
			return
		}
	}

	switch data.Name {
	case waterCommandName:
		if len(data.Options) == 0 {
			b.handleWater(session, event.Interaction)
		}
		return
	case gifttext.FireCommand:
		b.handleFire(session, event.Interaction, data)
		return
	case gifttext.SpiritCommand:
		if len(data.Options) == 0 {
			b.handleSpirit(session, event.Interaction)
		}
		return
	case gifttext.StatsCommand:
		if len(data.Options) == 0 {
			b.handleStats(session, event.Interaction)
		}
		return
	case gifttext.GuideCommand:
		if len(data.Options) == 0 {
			b.handleGuide(session, event.Interaction)
		}
		return
	case gifttext.ModGuideCommand:
		if len(data.Options) == 0 {
			b.handleModGuide(session, event.Interaction)
		}
		return
	case elfArmyCommandName:
		b.handleElfArmy(session, event.Interaction, data.Options)
		return
	case gifttext.HelpCommand:
		if sub := commandSubcommand(data.Options, gifttext.HelpSubcommand); sub != nil && len(sub.Options) == 0 {
			b.handleHelp(session, event.Interaction)
		}
		return
	case throwCommandName:
		b.handleThrowSnowball(session, event.Interaction, data)
		return
	case snowmanCommandName:
		b.handleSnowman(session, event.Interaction, data)
		return
	case app.LookCommand:
		if commandSubcommand(data.Options, app.StockingSubcommand) != nil {
			b.handleStocking(session, event.Interaction)
		}
		return
	case gifttext.OpenCommand:
		b.handleOpenGift(session, event.Interaction, data)
		return
	case sendCommandName:
		b.handleSendGift(session, event.Interaction, data)
		return
	case auraCommandName:
		b.handleAura(session, event.Interaction, data.Options)
		return
	case "grinch":
		b.summonGrinch(session, event.Interaction, data.Options)
		return
	case adventCommandName:
		b.handleAdvent(session, event.Interaction, data.Options)
		return
	case dailyCommandName:
		b.handleDailyClaim(session, event.Interaction, data.Options)
		return
	}
}

func logInteractionError(id, action string, err error) {
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		// The callback and webhook URLs contain the interaction token.
		err = urlErr.Err
	}
	log.Printf("Discord interaction %s could not %s after %s: %v", id, action, interactionAge(id), err)
}

func replyChannelDenied(session *discordgo.Session, interaction *discordgo.Interaction, text string) {
	ctx, cancel := context.WithTimeout(context.Background(), 1750*time.Millisecond)
	defer cancel()
	if err := session.InteractionRespond(interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{Content: text, Flags: discordgo.MessageFlagsEphemeral},
	}, discordgo.WithContext(ctx)); err != nil {
		logInteractionError(interaction.ID, "show channel restriction", err)
	}
}

// interactionAge is how long ago Discord created the interaction. Discord wants the first response
// within three seconds of that moment, so the age of a failed response shows whether the time went
// into delivery, our own work, or the response itself.
func interactionAge(id string) time.Duration {
	created, err := discordgo.SnowflakeTimestamp(id)
	if err != nil {
		return 0
	}
	return time.Since(created).Round(time.Millisecond)
}

// seeAuthor notes the avatar of someone who spoke.
func (b bot) seeAuthor(event *discordgo.MessageCreate) {
	if !b.permitsGuild(event.GuildID) || event.Author == nil || event.WebhookID != "" {
		return
	}
	member := discordgo.Member{}
	if event.Member != nil {
		member = *event.Member
	}
	member.User, member.GuildID = event.Author, event.GuildID
	b.avatars.see(&member)
}

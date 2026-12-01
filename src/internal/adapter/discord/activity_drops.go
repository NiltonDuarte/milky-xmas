package discord

import (
	"bytes"
	"context"
	_ "embed"
	"fmt"
	"log"
	"math/rand/v2"
	"strconv"
	"strings"
	"time"

	"github.com/NiltonDuarte/milky-xmas/src/internal/adapter/gifttext"
	"github.com/NiltonDuarte/milky-xmas/src/internal/app"
	"github.com/NiltonDuarte/milky-xmas/src/internal/core"
	"github.com/bwmarrin/discordgo"
)

const (
	randomActiveDropMessage = "The Grinch's heart grew three sizes and he brought you a present! Collect it quick before he changes his mind!"
	giftRainMessage         = "Oh look! Presents are falling from the sky! Collect one while you can."
)

//go:embed grinchgifts.jpg
var activeDropImage []byte

//go:embed giftrain.png
var giftRainImage []byte

//go:embed giftrain2.jpg
var giftRainSleighImage []byte

//go:embed giftrain3.jpg
var giftRainSkyImage []byte

type dropPicture struct {
	name, contentType string
	data              []byte
}

// giftRainPictures are the pictures a Gift Rain chooses from at random.
var giftRainPictures = []dropPicture{
	{"giftrain.png", "image/png", giftRainImage},
	{"giftrain2.jpg", "image/jpeg", giftRainSleighImage},
	{"giftrain3.jpg", "image/jpeg", giftRainSkyImage},
}

// dropEndImage replaces the picture of a Random Active Drop whose time ran out.
//
//go:embed dropend.gif
var dropEndImage []byte

const dropEndImageName = "dropend.gif"

type dropBot struct {
	avatars *avatarEmojis
	drops   *app.ActivityDrops
	// lifetime is how long a drop stays open. Tests shorten it.
	lifetime time.Duration
	// pick chooses a number from 0 to n-1 for a drop's picture. Tests fix it.
	pick func(n int) int
}

func newDropBot(drops *app.ActivityDrops) *dropBot {
	return &dropBot{drops: drops, lifetime: drops.Lifetime(), pick: rand.IntN}
}

func (b bot) observeDrop(session *discordgo.Session, event *discordgo.MessageCreate) {
	if b.drops == nil || b.drops.drops == nil || !b.playerMessage(event) {
		return
	}
	if b.setup != nil {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		settings, err := b.setup.Settings(ctx, event.GuildID)
		cancel()
		if err != nil {
			log.Printf("Load activity-drop channel settings: %v", err)
			return
		}
		if !settings.Channels[event.ChannelID].Commands {
			return
		}
	}
	drop := b.drops.drops.Observe(event.GuildID, event.ChannelID)
	if drop == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	message := dropMessage(*drop, b.drops.pick)
	if role := elfRoleOf(session, event.ChannelID); role != "" {
		message.Content, message.AllowedMentions = "<@&"+role+">\n"+message.Content, elfPing(role)
	}
	sent, err := session.ChannelMessageSendComplex(event.ChannelID, message, discordgo.WithContext(ctx))
	if err != nil {
		log.Printf("Announce activity gift drop: %v", err)
		return
	}
	dropID, channelID, messageID := drop.ID, event.ChannelID, sent.ID
	time.AfterFunc(b.drops.lifetime, func() { b.drops.expire(session, channelID, messageID, dropID) })
}

// expire ends a drop whose time ran out and lists who collected from it.
func (b *dropBot) expire(session *discordgo.Session, channelID, messageID, dropID string) {
	summary, ok := b.drops.Close(dropID)
	if !ok {
		return // Already finished, for example when the tenth Gift Rain gift was collected.
	}
	var picture []byte
	if summary.Kind == core.RandomActiveDrop {
		picture = dropEndImage
	}
	showDropEnd(session, channelID, messageID, b.avatars.message(gifttext.DropExpired(summary.Claims, userMention)), picture)
}

func userMention(userID string) string { return "<@" + userID + ">" }

// showDropEnd replaces a drop's message and buttons with its final text and, when given, its
// picture with a new GIF.
func showDropEnd(session *discordgo.Session, channelID, messageID, content string, picture []byte) {
	components := []discordgo.MessageComponent{}
	edit := &discordgo.MessageEdit{
		ID: messageID, Channel: channelID, Content: &content, Components: &components,
		AllowedMentions: &discordgo.MessageAllowedMentions{},
	}
	timeout := 5 * time.Second
	if picture != nil {
		edit.Files = []*discordgo.File{{Name: dropEndImageName, ContentType: "image/gif", Reader: bytes.NewReader(picture)}}
		edit.Attachments = attachmentsFor(edit.Files) // Drops the picture it replaces.
		edit.Embeds = &[]*discordgo.MessageEmbed{{Image: &discordgo.MessageEmbedImage{URL: "attachment://" + dropEndImageName}}}
		timeout = pictureUploadTimeout
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	if _, err := session.ChannelMessageEditComplex(edit, discordgo.WithContext(ctx)); err != nil {
		log.Printf("Show expired gift drop: %v", err)
	}
}

func dropMessage(drop app.GiftDrop, pick func(n int) int) *discordgo.MessageSend {
	content, picture := randomActiveDropMessage, dropPicture{"grinchgifts.jpg", "image/jpeg", activeDropImage}
	if drop.Kind == core.GiftRainDrop {
		content, picture = giftRainMessage, giftRainPictures[pick(len(giftRainPictures))]
	}
	return &discordgo.MessageSend{
		Content:         content,
		Components:      dropComponents(drop.ID, 0),
		Embeds:          []*discordgo.MessageEmbed{{Image: &discordgo.MessageEmbedImage{URL: "attachment://" + picture.name}}},
		Files:           []*discordgo.File{{Name: picture.name, ContentType: picture.contentType, Reader: bytes.NewReader(picture.data)}},
		AllowedMentions: &discordgo.MessageAllowedMentions{},
	}
}

// dropComponents renders two rows of four gift buttons. Slots set in taken are disabled.
func dropComponents(dropID string, taken uint8) []discordgo.MessageComponent {
	rows := make([]discordgo.MessageComponent, 0, 2)
	for row := range 2 {
		buttons := make([]discordgo.MessageComponent, 0, 4)
		for column := range 4 {
			slot := row*4 + column
			buttons = append(buttons, discordgo.Button{
				Label: "🎁", Style: discordgo.SecondaryButton, Disabled: taken&(1<<slot) != 0,
				CustomID: fmt.Sprintf("drop:%s:%d", dropID, slot),
			})
		}
		rows = append(rows, discordgo.ActionsRow{Components: buttons})
	}
	return rows
}

func (b *dropBot) button(session *discordgo.Session, interaction *discordgo.Interaction) {
	if b == nil || b.drops == nil || interaction == nil || interaction.Member == nil || interaction.Member.User == nil {
		return
	}
	data, ok := interaction.Data.(discordgo.MessageComponentInteractionData)
	if !ok {
		return
	}
	parts := strings.Split(data.CustomID, ":")
	if len(parts) != 3 || parts[0] != "drop" || parts[1] == "" {
		return
	}
	slot, err := strconv.Atoi(parts[2])
	if err != nil || slot < 0 || slot >= core.GiftDropSlots {
		return
	}
	respondPrivately(session, interaction, func(ctx context.Context, member app.Member) string {
		award, err := b.drops.Claim(ctx, app.GiftDropClaim{Member: member, DropID: parts[1], Slot: slot + 1})
		if err != nil {
			if reply := gifttext.DropRejection(err); reply != "" {
				return reply
			}
			logInteractionError(interaction.ID, "collect activity gift", err)
			return "Could not collect this gift. Try again."
		}
		if message := interaction.Message; message != nil {
			switch {
			case award.Finished != nil:
				showDropEnd(session, interaction.ChannelID, message.ID, b.avatars.message(gifttext.DropFinished(award.Finished.Claims, userMention)), nil)
			case award.Kind == core.RandomActiveDrop:
				components := dropComponents(parts[1], award.Taken)
				if _, err := session.ChannelMessageEditComplex(&discordgo.MessageEdit{
					ID: message.ID, Channel: interaction.ChannelID, Components: &components,
				}, discordgo.WithContext(ctx)); err != nil {
					logInteractionError(interaction.ID, "disable the opened gift", err)
				}
			}
		}
		return gifttext.DropCollected(award)
	})
}

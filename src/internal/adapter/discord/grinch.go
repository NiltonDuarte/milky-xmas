package discord

import (
	"bytes"
	"context"
	_ "embed"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/NiltonDuarte/milky-xmas/src/internal/adapter/grinchtext"
	"github.com/NiltonDuarte/milky-xmas/src/internal/app"
	"github.com/NiltonDuarte/milky-xmas/src/internal/core"
	"github.com/bwmarrin/discordgo"
)

type grinchBot struct {
	guild        string
	channel      string
	encounter    *app.GrinchEncounter
	lastActivity atomic.Int64
	shown        shownPicture
	avatars      *avatarEmojis
}

func grinchCommand() *discordgo.ApplicationCommand {
	permission := int64(discordgo.PermissionManageMessages)
	return &discordgo.ApplicationCommand{
		Type: discordgo.ChatApplicationCommand, Name: "grinch", Description: "Manage the Grinch fight",
		DefaultMemberPermissions: &permission,
		Options: []*discordgo.ApplicationCommandOption{
			{Type: discordgo.ApplicationCommandOptionSubCommand, Name: "summon", Description: "Summon the Grinch in the encounter channel"},
		},
	}
}

func (b bot) summonGrinch(s *discordgo.Session, i *discordgo.Interaction, options []*discordgo.ApplicationCommandInteractionDataOption) {
	if len(options) != 1 || options[0] == nil || options[0].Name != "summon" ||
		options[0].Type != discordgo.ApplicationCommandOptionSubCommand {
		return
	}
	respondPrivately(s, i, func(ctx context.Context, _ app.Member) string {
		if i.Member.Permissions&(discordgo.PermissionManageMessages|discordgo.PermissionAdministrator) == 0 {
			return "You need Manage Messages permission to summon the Grinch."
		}
		grinch := b.grinches.get(i.GuildID, i.ChannelID)
		if grinch == nil {
			return "Use this command in a configured Grinch channel."
		}
		display := grinchDisplay{s, grinch.channel, grinch.encounter.Rules(), &grinch.shown, grinch.avatars}
		if _, err := grinch.encounter.Sync(ctx, display); err != nil {
			logInteractionError(i.ID, "reconcile Grinch encounter", err)
		}
		spawned, err := grinch.encounter.Spawn(ctx, time.Time{}, true, display)
		if err != nil {
			logInteractionError(i.ID, "summon the Grinch", err)
			return "Could not confirm the Grinch announcement."
		}
		if !spawned {
			return "A Grinch encounter is already in progress."
		}
		return "The Grinch is coming! Players can register with 🎅."
	})
}

func (b *grinchBot) observe(_ *discordgo.Session, event *discordgo.MessageCreate) {
	if event.GuildID != b.guild || event.ChannelID != b.channel || event.Author == nil ||
		event.Author.Bot || event.WebhookID != "" {
		return
	}
	when := event.Timestamp
	if when.IsZero() {
		when = time.Now()
	}
	next := when.UnixNano()
	for previous := b.lastActivity.Load(); next > previous; previous = b.lastActivity.Load() {
		if b.lastActivity.CompareAndSwap(previous, next) {
			return
		}
	}
}

func (b *grinchBot) run(ctx context.Context, s *discordgo.Session) {
	refresh := time.NewTicker(time.Second)
	defer refresh.Stop()
	roll := time.NewTicker(b.encounter.Rules().SpawnCheckInterval)
	defer roll.Stop()
	display := grinchDisplay{s, b.channel, b.encounter.Rules(), &b.shown, b.avatars}
	initial, cancel := context.WithTimeout(ctx, 3*time.Second)
	_, err := b.encounter.RefreshBoard(initial, display)
	cancel()
	if err != nil && ctx.Err() == nil {
		log.Printf("Restore Grinch board: %v", err)
	}
	for {
		select {
		case <-ctx.Done():
			return
		case <-refresh.C:
			attempt, cancel := context.WithTimeout(ctx, 3*time.Second)
			_, err := b.encounter.Sync(attempt, display)
			cancel()
			if err != nil && ctx.Err() == nil {
				log.Printf("Update Grinch fight: %v", err)
			}
		case <-roll.C:
			attempt, cancel := context.WithTimeout(ctx, 4*time.Second)
			_, err := b.encounter.Spawn(attempt, time.Unix(0, b.lastActivity.Load()), false, display)
			cancel()
			if err != nil && ctx.Err() == nil {
				log.Printf("Announce Grinch fight: %v", err)
			}
		}
	}
}

func (b *grinchBot) button(s *discordgo.Session, i *discordgo.Interaction) {
	data, ok := i.Data.(discordgo.MessageComponentInteractionData)
	if !ok || i.ChannelID != b.channel || i.Message == nil {
		return
	}
	parts := strings.Split(data.CustomID, ":")
	if (len(parts) != 4 && len(parts) != 5) || parts[0] != "grinch" {
		return
	}
	if i.Member == nil || i.Member.User == nil || i.Member.User.ID == "" {
		return
	}
	at, err := discordgo.SnowflakeTimestamp(i.ID)
	if err != nil {
		at = time.Now()
	}
	switch parts[2] {
	case "start":
		if len(parts) == 4 && parts[3] == "0" {
			b.startButton(s, i, parts[1], i.Message.ID, at)
		}
		return
	case string(core.GrinchSnowballs), string(core.GrinchDefense), string(core.GrinchAttack), string(core.GrinchFinalAttack), grinchReviveID:
	default:
		return // Not a button of the current fight message.
	}
	var slot int
	if parts[2] != grinchReviveID { // A revival button carries a gift rarity instead of a slot.
		var err error
		if slot, err = strconv.Atoi(parts[3]); err != nil {
			return
		}
	}
	var round int
	if len(parts) == 5 {
		round, err = strconv.Atoi(parts[4])
		if err != nil {
			return
		}
	}
	// Acknowledge before any work: Discord wants the first response within three seconds of the
	// click, and the store can be busy. The result shows in the fight message, and a failure is a
	// private follow-up.
	if !acknowledgeGrinchButton(s, i, &discordgo.InteractionResponse{Type: discordgo.InteractionResponseDeferredMessageUpdate}) {
		return
	}
	playContext, stopPlay := context.WithTimeout(context.Background(), 2*time.Second)
	move := core.GrinchMove{
		Phase: core.GrinchPhase(parts[2]), Slot: slot, DefenseRound: round, FinalRound: round, Member: i.Member.User.ID, RequestID: i.ID, At: at,
	}
	if parts[2] == grinchReviveID {
		move.Phase, move.Revive = "", core.GiftRarity(parts[3])
	}
	state, reply, err := b.encounter.Play(playContext, parts[1], i.Message.ID, move)
	stopPlay()
	switch {
	case err != nil:
		logInteractionError(i.ID, "play Grinch action", err)
		privateFollowup(s, i, "Could not record your action. Try again.")
	case move.Revive != "":
		// A revival costs a gift, so the player hears how it went.
		privateFollowup(s, i, reply)
		b.refresh(s, i.ID)
	default:
		// Show the new buttons now, without waiting for the next tick of the panel.
		b.refresh(s, i.ID)
		// Everyone shares the fight message, so a player who is down hears it privately.
		if rules := b.encounter.Rules(); rules.CanRevive() && state.ID == parts[1] && state.EndedAt.IsZero() &&
			state.PlayerDamage[move.Member] >= 100 {
			privateFollowup(s, i, grinchDiedMessage)
		}
	}
}

// refresh edits the fight message right after an action, so its buttons keep up with the players.
func (b *grinchBot) refresh(s *discordgo.Session, interactionID string) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if _, err := b.encounter.Sync(ctx, grinchDisplay{s, b.channel, b.encounter.Rules(), &b.shown, b.avatars}); err != nil {
		logInteractionError(interactionID, "update the fight after an action", err)
	}
}

// acknowledgeGrinchButton sends the first response of an interaction.
func acknowledgeGrinchButton(s *discordgo.Session, i *discordgo.Interaction, response *discordgo.InteractionResponse) bool {
	ackContext, stopAck := context.WithTimeout(context.Background(), 2500*time.Millisecond)
	defer stopAck()
	if err := s.InteractionRespond(i, response, discordgo.WithContext(ackContext)); err != nil {
		logInteractionError(i.ID, "acknowledge Grinch action", err)
		return false
	}
	return true
}

// privateFollowup tells the player something after the interaction was acknowledged.
func privateFollowup(s *discordgo.Session, i *discordgo.Interaction, text string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := s.FollowupMessageCreate(i, true, &discordgo.WebhookParams{Content: text, Flags: discordgo.MessageFlagsEphemeral},
		discordgo.WithContext(ctx)); err != nil {
		logInteractionError(i.ID, "send Grinch follow-up", err)
	}
}

const grinchImageName = "grinch.jpg"

// grinchReviveID is the part of a button ID that asks to get back up with a gift.
const grinchReviveID = "revive"

// grinchDiedMessage is told privately to a player who is out of HP after pressing a fight button.
const grinchDiedMessage = "💀 **You died!** Use your gift to revive."
const maxImageName = "maxpee.jpg"
const grinchDeadImageName = "grinchdead.jpg"

//go:embed grinch.jpg
var grinchImage []byte

//go:embed grinchfight.webp
var grinchFightImage []byte

// maxImage is shown when the Grinch survives the fight.
//
//go:embed maxpee.jpg
var maxImage []byte

// grinchDeadImage is shown when the group defeats the Grinch.
//
//go:embed grinchdead.jpg
var grinchDeadImage []byte

//go:embed grinchdefense.gif
var grinchDefenseImage []byte

//go:embed grinchfinal.jpg
var grinchFinalImage []byte

const (
	grinchFightImageName   = "grinchfight.webp"
	grinchDefenseImageName = "grinchdefense.gif"
	grinchFinalImageName   = "grinchfinal.jpg"
)

type grinchPicture struct {
	name string
	data []byte
}

func (picture grinchPicture) file() *discordgo.File {
	return &discordgo.File{Name: picture.name, ContentType: http.DetectContentType(picture.data), Reader: bytes.NewReader(picture.data)}
}

// phasePicture is the picture before and during a fight: the call while players are still to
// start it, one while they defend, him escaping through the wall in the last 5%, and the fight
// picture otherwise.
func phasePicture(phase core.GrinchPhase) grinchPicture {
	switch phase {
	case core.GrinchPending, core.GrinchLobby:
		return grinchPicture{grinchImageName, grinchImage}
	case core.GrinchDefense:
		return grinchPicture{grinchDefenseImageName, grinchDefenseImage}
	case core.GrinchFinalAttack:
		return grinchPicture{grinchFinalImageName, grinchFinalImage}
	default:
		return grinchPicture{grinchFightImageName, grinchFightImage}
	}
}

// shownPicture remembers which picture each fight message carries, so a picture is uploaded only
// when it changes. After a restart nothing is remembered and the next edit uploads it again.
type shownPicture struct {
	mu            sync.Mutex
	message, name string
}

func (shown *shownPicture) is(message, name string) bool {
	if shown == nil {
		return false
	}
	shown.mu.Lock()
	defer shown.mu.Unlock()
	return shown.message == message && shown.name == name
}

func (shown *shownPicture) set(message, name string) {
	if shown == nil {
		return
	}
	shown.mu.Lock()
	defer shown.mu.Unlock()
	shown.message, shown.name = message, name
}

// pictureUploadTimeout is longer than a text edit needs, so a slow upload is not cut off and
// retried over and over.
const pictureUploadTimeout = 10 * time.Second

type grinchDisplay struct {
	session *discordgo.Session
	channel string
	rules   core.GrinchRules
	shown   *shownPicture
	avatars *avatarEmojis
}

// The fight is two messages: the Grinch's picture, and below it the text and buttons. The phone
// app reloads the pictures of a message each time it is edited, so the picture's message is edited
// only when the picture changes, not on every click.
func (display grinchDisplay) Announce(ctx context.Context, state core.Grinch) (app.GrinchAnnouncement, error) {
	state.Phase = core.GrinchLobby
	state.StartedAt = time.Now()
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), pictureUploadTimeout)
	defer cancel()
	send := func(message *discordgo.MessageSend) (*discordgo.Message, error) {
		message.Flags = discordgo.MessageFlagsIsComponentsV2
		if message.AllowedMentions == nil {
			message.AllowedMentions = &discordgo.MessageAllowedMentions{}
		}
		return display.session.ChannelMessageSendComplex(display.channel, message,
			discordgo.WithContext(ctx), discordgo.WithRetryOnRatelimit(false), discordgo.WithRestRetries(0))
	}
	elfs := elfRoleOf(display.session, display.channel)
	picture, err := send(&discordgo.MessageSend{
		Components:      grinchPictureView(state, grinchImageName, elfs),
		Files:           []*discordgo.File{grinchPicture{grinchImageName, grinchImage}.file()},
		AllowedMentions: elfPing(elfs), // The only message of a fight that notifies anyone.
	})
	if err != nil {
		return app.GrinchAnnouncement{}, err
	}
	panel, err := send(&discordgo.MessageSend{Components: display.avatars.components(grinchView(display.rules, state, false, false))})
	if err != nil {
		// A picture without its buttons is no announcement.
		cleanup, stop := context.WithTimeout(context.Background(), 3*time.Second)
		defer stop()
		if removal := display.session.ChannelMessageDelete(display.channel, picture.ID, discordgo.WithContext(cleanup)); removal != nil {
			log.Printf("Remove the picture of a failed Grinch announcement: %v", removal)
		}
		return app.GrinchAnnouncement{}, err
	}
	start := panel.Timestamp
	if start.IsZero() {
		start = state.StartedAt
	}
	display.shown.set(picture.ID, grinchImageName)
	return app.GrinchAnnouncement{MessageID: panel.ID, PictureID: picture.ID, At: start}, nil
}

func (display grinchDisplay) Update(ctx context.Context, state core.Grinch) error {
	if err := display.updatePanel(ctx, state); err != nil {
		return err
	}
	return display.updatePicture(ctx, state)
}

func grinchFinished(state core.Grinch) bool {
	return !state.EndedAt.IsZero() && state.Phase != core.GrinchCancelled
}

// updatePanel edits the message with the fight's text and buttons.
func (display grinchDisplay) updatePanel(ctx context.Context, state core.Grinch) error {
	_, overflow := grinchStandings(display.rules, state)
	overflow = grinchFinished(state) && overflow
	var files []*discordgo.File
	if overflow {
		files = []*discordgo.File{{Name: grinchStandingsFile, Reader: strings.NewReader(grinchStandingsText(display.rules, state))}}
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(context.WithoutCancel(ctx), pictureUploadTimeout)
		defer cancel()
	}
	edit := func(files []*discordgo.File, attach, denied bool) error {
		components := display.avatars.components(grinchView(display.rules, state, attach, denied))
		message := &discordgo.MessageEdit{
			ID: state.MessageID, Channel: display.channel, Components: &components, Flags: discordgo.MessageFlagsIsComponentsV2,
			AllowedMentions: &discordgo.MessageAllowedMentions{Parse: []discordgo.AllowedMentionType{}},
		}
		if len(files) > 0 {
			message.Files, message.Attachments = files, attachmentsFor(files)
		}
		_, err := display.session.ChannelMessageEditComplex(message, discordgo.WithContext(ctx))
		return err
	}
	err := edit(files, overflow, false)
	if overflow && discordCode(err, 50013) { // Without permission to attach files.
		err = edit(nil, false, true)
	}
	if discordCode(err, 10008) {
		return nil // The message was deleted.
	}
	return err
}

// updatePicture changes the picture's message when the fight needs another picture.
func (display grinchDisplay) updatePicture(ctx context.Context, state core.Grinch) error {
	if state.PictureID == "" {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), pictureUploadTimeout)
	defer cancel()
	remove := func() error {
		err := display.session.ChannelMessageDelete(display.channel, state.PictureID, discordgo.WithContext(ctx))
		if discordCode(err, 10008) {
			return nil
		}
		return err
	}
	if state.Phase == core.GrinchCancelled {
		return remove()
	}
	final := grinchFinished(state)
	picture := phasePicture(state.Phase)
	switch {
	case final && state.Phase == core.GrinchWon:
		picture = grinchPicture{grinchDeadImageName, grinchDeadImage}
	case final:
		// The Grinch survived: Max's picture replaces his.
		picture = grinchPicture{maxImageName, maxImage}
	}
	if !final && display.shown.is(state.PictureID, picture.name) {
		return nil
	}
	components := grinchPictureView(state, picture.name, elfRoleOf(display.session, display.channel))
	files := []*discordgo.File{picture.file()}
	_, err := display.session.ChannelMessageEditComplex(&discordgo.MessageEdit{
		ID: state.PictureID, Channel: display.channel, Components: &components, Flags: discordgo.MessageFlagsIsComponentsV2,
		Files: files, Attachments: attachmentsFor(files), AllowedMentions: elfPing(""),
	}, discordgo.WithContext(ctx))
	switch {
	case err == nil:
		display.shown.set(state.PictureID, picture.name)
	case discordCode(err, 10008):
		return nil
	case discordCode(err, 50013):
		// Nothing can be uploaded. The picture there shows the Grinch, so when he survived it is
		// removed rather than left looking like the end of the fight.
		if final && state.Phase != core.GrinchWon {
			return remove()
		}
		return nil
	}
	return err
}

// discordCode reports whether Discord refused a request with this error code.
func discordCode(err error, code int) bool {
	var rest *discordgo.RESTError
	return errors.As(err, &rest) && rest.Message != nil && rest.Message.Code == code
}

func grinchMessage(rules core.GrinchRules, state core.Grinch) (string, []discordgo.MessageComponent) {
	content := grinchtext.Health(state.Health(rules))
	if state.Phase == core.GrinchCancelled {
		return "The Grinch encounter was cancelled because no one pressed Start.", []discordgo.MessageComponent{}
	}
	// Players press Start to begin the fight. The combat screen has no Join button.
	join := discordgo.ActionsRow{Components: []discordgo.MessageComponent{
		discordgo.Button{Label: "Start", Emoji: &discordgo.ComponentEmoji{Name: "🎅"}, Style: discordgo.SuccessButton,
			CustomID: "grinch:" + state.ID + ":start:0"},
	}}
	if state.Phase == core.GrinchLobby {
		if state.CountdownAt.IsZero() {
			return fmt.Sprintf("%s\n🎄 **The Grinch is coming!**\nPress **Start** to begin the fight. It starts %s after the first press, or right away when %d players press it. **%d/%d to start early**.",
					content, spanText(rules.RegistrationDuration), rules.EarlyStartPlayers, len(state.Joined), rules.EarlyStartPlayers),
				[]discordgo.MessageComponent{join}
		}
		return fmt.Sprintf("%s\n🎄 **The Grinch is coming!**\nThe fight starts <t:%d:R>. Press **Start** to join it. **%d/%d to start early**.",
				content, state.LobbyDeadline(rules).Unix(), len(state.Joined), rules.EarlyStartPlayers),
			[]discordgo.MessageComponent{join}
	}
	if !state.EndedAt.IsZero() {
		if state.Phase == core.GrinchWon {
			return content + "\n🎉 The group defeated the Grinch!", []discordgo.MessageComponent{}
		}
		if state.Phase == core.GrinchDefeat {
			return content + "\n💥 The Grinch defeated all registered players!", []discordgo.MessageComponent{}
		}
		return content + "\n💨 The Grinch escaped!", []discordgo.MessageComponent{}
	}
	if deadline := state.Deadline(rules); !deadline.IsZero() {
		content += fmt.Sprintf("\nEscapes <t:%d:R>", deadline.Unix())
	}
	button := func(slot int, emoji, label string) discordgo.Button {
		return discordgo.Button{
			Label: label, Emoji: &discordgo.ComponentEmoji{Name: emoji}, Style: discordgo.PrimaryButton,
			CustomID: fmt.Sprintf("grinch:%s:%s:%d", state.ID, state.Phase, slot),
		}
	}
	var rows []discordgo.MessageComponent
	switch state.Phase {
	case core.GrinchSnowballs:
		milestone := core.FormatHundredths(rules.SnowballsBossHP)
		content += fmt.Sprintf("\nThrow snowballs to bring the Grinch down to **%s HP** before time runs out, or he wins. Then the %s timer starts.", milestone, timerName(rules.FightDuration))
		rows = []discordgo.MessageComponent{discordgo.ActionsRow{Components: []discordgo.MessageComponent{button(0, "☃️", "Attack")}}}
	case core.GrinchDefense, core.GrinchAttack:
		on, off := "🎄", "❄️"
		content += "\nThe Grinch attacks! Choose a tree to defend."
		if state.Phase == core.GrinchAttack {
			on, off = "🧊", "☃️"
			content = grinchtext.Health(state.Health(rules)) + fmt.Sprintf("\n“Something, something… ouch!”\nEscapes <t:%d:R>", state.Deadline(rules).Unix())
		}
		for row := range 2 {
			columns := make([]discordgo.MessageComponent, 4)
			for column := range columns {
				slot := row*4 + column
				emoji := off
				if state.Board&(1<<slot) != 0 {
					emoji = on
				}
				tile := button(slot, emoji, "")
				if state.Phase == core.GrinchDefense {
					tile.CustomID += ":" + strconv.Itoa(state.DefenseRound)
				}
				columns[column] = tile
			}
			rows = append(rows, discordgo.ActionsRow{Components: columns})
		}
	case core.GrinchFinalAttack:
		content += fmt.Sprintf("\n⚔️ Attack for %s damage, pick 🎁 for %s, or pick ❄️ for %s.",
			core.FormatHundredths(state.FinalDamage(rules)), giftPointRange(rules), snowballReward(rules))
		if state.FinalRound == 0 {
			rows = []discordgo.MessageComponent{discordgo.ActionsRow{Components: []discordgo.MessageComponent{button(0, "⚔️", "Attack"), button(core.GrinchSnowballSlot, "❄️", "Snowball")}}}
			break
		}
		tiles := make([]discordgo.MessageComponent, 0, core.GrinchSnowballSlot+1)
		for slot := range core.GrinchSnowballSlot + 1 {
			emoji := "⚔️"
			switch {
			case slot == state.SnowballSlot():
				emoji = "❄️"
			case state.FinalGift(slot):
				emoji = "🎁"
			}
			tile := button(slot, emoji, "")
			tile.CustomID += ":" + strconv.Itoa(state.FinalRound)
			tiles = append(tiles, tile)
		}
		rows = []discordgo.MessageComponent{discordgo.ActionsRow{Components: tiles}}
	default:
		content += "\nThe snowball phase ended."
		rows = []discordgo.MessageComponent{}
	}
	if state.Joined != nil {
		content += fmt.Sprintf("\n🎅 **%d players**", len(state.Joined)) // There is no Join button. Anyone can attack.
	}
	if rules.ClickCooldown > 0 {
		content += fmt.Sprintf("\n-# Wait %s between your moves.", spanText(rules.ClickCooldown))
	}
	if rules.CanRevive() && state.SomeoneDown() && len(rows) > 0 {
		// The hint sits right above the buttons it is about.
		rows = append(rows, discordgo.TextDisplay{Content: reviveHint(rules, state)})
		var gifts []discordgo.MessageComponent
		for _, gift := range []struct {
			rarity core.GiftRarity
			label  string
			style  discordgo.ButtonStyle // The color shows the rarity.
		}{
			{core.NormalGift, "Normal", discordgo.SecondaryButton},
			{core.RareGift, "Rare", discordgo.SuccessButton},
			{core.EpicGift, "Epic", discordgo.PrimaryButton}, // Discord has no purple; blurple is the closest.
		} {
			if hp := rules.ReviveHP(gift.rarity); hp > 0 {
				gifts = append(gifts, discordgo.Button{
					Label: fmt.Sprintf("%s · %d%% HP", gift.label, hp), Emoji: &discordgo.ComponentEmoji{Name: "🎁"},
					Style: gift.style, CustomID: fmt.Sprintf("grinch:%s:%s:%s", state.ID, grinchReviveID, gift.rarity),
				})
			}
		}
		rows = append(rows, discordgo.ActionsRow{Components: gifts})
	}
	return content, rows
}

// reviveHint tells standing players whom their gift brings back, and a group with nobody left
// standing how long it has to get back up.
func reviveHint(rules core.GrinchRules, state core.Grinch) string {
	ends := state.LastChanceEnds(rules)
	if ends.IsZero() {
		fallen := mentionUser(state.NextFallen())
		return fmt.Sprintf("💀 %s is out of HP! Use **your** gift to revive %s.", fallen, fallen)
	}
	// The fight clock may run out before the last chance does.
	if deadline := state.Deadline(rules); !deadline.IsZero() && deadline.Before(ends) {
		ends = deadline
	}
	who := "Everyone is down!"
	if len(state.Joined) == 1 {
		who = "You are down!"
	}
	// The length is written out too, as the phone app does not count the timestamp down.
	return fmt.Sprintf("⏳ **%s** You have **%s** to use a gift and keep fighting. Time runs out <t:%d:R>.",
		who, spanText(max(0, ends.Sub(state.DownAt)).Round(time.Second)), ends.Unix())
}

// spanText words a duration for a sentence: "1 minute", "90 seconds".
func spanText(d time.Duration) string {
	if d%time.Minute == 0 {
		if minutes := int(d / time.Minute); minutes == 1 {
			return "1 minute"
		} else {
			return fmt.Sprintf("%d minutes", minutes)
		}
	}
	return fmt.Sprintf("%d seconds", int(d.Round(time.Second)/time.Second))
}

// timerName words a duration for the countdown hint: "one-minute", "90-second".
func timerName(d time.Duration) string {
	if d%time.Minute == 0 {
		if minutes := int(d / time.Minute); minutes == 1 {
			return "one-minute"
		} else {
			return fmt.Sprintf("%d-minute", minutes)
		}
	}
	return fmt.Sprintf("%d-second", int(d.Round(time.Second)/time.Second))
}

func giftPointRange(rules core.GrinchRules) string {
	if rules.GiftPointsMin == rules.GiftPointsMax {
		return core.NormalGiftCount(rules.GiftPointsMin)
	}
	return fmt.Sprintf("%d–%d Normal gifts", rules.GiftPointsMin, rules.GiftPointsMax)
}

func snowballReward(rules core.GrinchRules) string {
	if rules.FinalSnowballReward == 1 {
		return "1 Snowball"
	}
	return fmt.Sprintf("%d Snowballs", rules.FinalSnowballReward)
}

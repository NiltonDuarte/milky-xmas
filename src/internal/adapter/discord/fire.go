package discord

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/NiltonDuarte/milky-xmas/src/internal/adapter/flameart"
	"github.com/NiltonDuarte/milky-xmas/src/internal/adapter/gifttext"
	"github.com/NiltonDuarte/milky-xmas/src/internal/app"
	"github.com/NiltonDuarte/milky-xmas/src/internal/core"
	"github.com/bwmarrin/discordgo"
)

// The festival panel's components carry its panelState in their IDs, so nothing is stored: a restart does
// not lose the choice or the Coal thrown, and the panel is edited in place.
const (
	fireFeedID      = "fire:feed:"
	firePickID      = "fire:pick"
	fireDedicateID  = "fire:dedicate:"
	fireNobody      = "0"
	fireAccentColor = 0xE8590C
)

// panelState is what one opened panel remembers: the chosen player, or fireNobody, and the Coal thrown
// from it with the percent that added.
type panelState struct {
	chosen      string
	coal, added int
}

// thrown is the end of every component ID, ":<coal>:<added>".
func (state panelState) thrown() string { return fmt.Sprintf(":%d:%d", state.coal, state.added) }

func fireCommand() *discordgo.ApplicationCommand {
	return &discordgo.ApplicationCommand{
		Type: discordgo.ChatApplicationCommand, Name: gifttext.FireCommand, Description: "The demon's festival",
		Options: []*discordgo.ApplicationCommandOption{
			{Type: discordgo.ApplicationCommandOptionSubCommand, Name: gifttext.FireFestival, Description: "See the demon's flame and feed it Coal"},
		},
	}
}

func mention(userID string) string { return "<@" + userID + ">" }

// handleFire opens the festival panel, only for the player. The command defers privately first.
func (b bot) handleFire(session *discordgo.Session, interaction *discordgo.Interaction, data discordgo.ApplicationCommandInteractionData) {
	if b.flame == nil || commandSubcommand(data.Options, gifttext.FireFestival) == nil {
		return
	}
	respondPrivatelyWith(session, interaction, func(ctx context.Context, member app.Member) privateReply {
		flame, err := b.flame.View(ctx, member.ServerID)
		if err != nil {
			logInteractionError(interaction.ID, "view the flame", err)
			return privateReply{Content: gifttext.BurnUnavailable}
		}
		return b.festivalPanel(flame, gifttext.FlameBlocks(flame, b.flame.Rules(), b.flame.Now(), mention), panelState{chosen: fireNobody})
	})
}

// festivalPicture is the picture of the flame's stage, or nil when there is no art or it cannot be drawn: the
// panel is still useful without it.
func (b bot) festivalPicture(flame core.Flame) *privateImage {
	if b.flameArt == nil {
		return nil
	}
	data, err := b.flameArt(core.FlameStageAt(flame.Level))
	if err != nil {
		logInteractionError("", "draw the festival picture", err)
		return nil
	}
	return &privateImage{Name: flameart.Name, Data: data}
}

// festivalPanel is the private box: the picture, the text, and below them Feed the flame, the menu of players and
// Dedicate to someone. A note about the last press is the last block, next to the buttons. After the event the flame can no longer be fed, so the box has no buttons.
func (b bot) festivalPanel(flame core.Flame, blocks []string, state panelState) privateReply {
	reply := privateReply{Blocks: b.avatars.blocks(blocks), Image: b.festivalPicture(flame), Accent: fireAccentColor, Components: []discordgo.MessageComponent{}}
	if !b.flame.Rules().EventOver(b.flame.Now()) {
		reply.Components = festivalComponents(state)
	}
	return reply
}

// festivalComponents are the three rows of the panel. The Dedicate button stays off until somebody is
// chosen.
func festivalComponents(state panelState) []discordgo.MessageComponent {
	menu := discordgo.SelectMenu{MenuType: discordgo.UserSelectMenu, CustomID: firePickID + state.thrown(), Placeholder: "💝 Choose a player", MaxValues: 1}
	if state.chosen != fireNobody {
		menu.DefaultValues = []discordgo.SelectMenuDefaultValue{{ID: state.chosen, Type: discordgo.SelectMenuDefaultValueUser}}
	}
	return []discordgo.MessageComponent{
		discordgo.ActionsRow{Components: []discordgo.MessageComponent{
			discordgo.Button{Label: "Feed the flame", Emoji: &discordgo.ComponentEmoji{Name: "🔥"}, Style: discordgo.DangerButton, CustomID: fireFeedID + state.chosen + state.thrown()},
		}},
		discordgo.ActionsRow{Components: []discordgo.MessageComponent{menu}},
		discordgo.ActionsRow{Components: []discordgo.MessageComponent{
			discordgo.Button{Label: "Dedicate to someone", Emoji: &discordgo.ComponentEmoji{Name: "💝"}, Style: discordgo.SecondaryButton,
				CustomID: fireDedicateID + state.chosen + state.thrown(), Disabled: state.chosen == fireNobody},
		}},
	}
}

// fireAction is what a press of the panel asks for.
type fireAction int

const (
	fireFeed fireAction = iota + 1
	firePick
	fireDedicate
)

// parseFireComponent reads which control was used and the state of its panel. It reports false for an ID
// it does not know, such as one from an older panel. An ID without the Coal thrown counts from zero.
func parseFireComponent(data discordgo.MessageComponentInteractionData) (action fireAction, state panelState, ok bool) {
	id := data.CustomID
	var rest string
	switch {
	case strings.HasPrefix(id, firePickID) && len(data.Values) == 1:
		action, rest = firePick, data.Values[0]+strings.TrimPrefix(id, firePickID)
	case strings.HasPrefix(id, fireFeedID):
		action, rest = fireFeed, strings.TrimPrefix(id, fireFeedID)
	case strings.HasPrefix(id, fireDedicateID):
		action, rest = fireDedicate, strings.TrimPrefix(id, fireDedicateID)
	default:
		return 0, panelState{}, false
	}
	parts := strings.Split(rest, ":")
	state.chosen = parts[0]
	if len(parts) == 3 {
		var coalErr, addedErr error
		state.coal, coalErr = strconv.Atoi(parts[1])
		state.added, addedErr = strconv.Atoi(parts[2])
		if coalErr != nil || addedErr != nil {
			return 0, panelState{}, false
		}
	} else if len(parts) != 1 {
		return 0, panelState{}, false
	}
	return action, state, state.chosen != "" && (action == fireFeed || state.chosen != fireNobody)
}

// fireComponent answers the panel's buttons and menu. It acknowledges first with a message update,
// then works, then edits the private panel. Every path ends in an edit.
func (b bot) fireComponent(session *discordgo.Session, interaction *discordgo.Interaction, data discordgo.MessageComponentInteractionData) {
	if b.flame == nil || interaction.Member == nil || interaction.Member.User == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2500*time.Millisecond)
	err := session.InteractionRespond(interaction, &discordgo.InteractionResponse{Type: discordgo.InteractionResponseDeferredMessageUpdate}, discordgo.WithContext(ctx))
	cancel()
	if err != nil {
		logInteractionError(interaction.ID, "answer the festival buttons", err)
		return
	}
	action, state, ok := parseFireComponent(data)
	if !ok {
		showResult(session, interaction, privateReply{Blocks: []string{gifttext.FestivalOutOfDate}, Components: []discordgo.MessageComponent{}, Accent: fireAccentColor})
		return
	}
	member := app.Member{ServerID: interaction.GuildID, UserID: interaction.Member.User.ID}
	work, cancelWork := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancelWork()

	switch action {
	case firePick:
		b.pickPlayer(session, interaction, work, data, member, state)
	case fireFeed:
		b.burn(session, interaction, work, member, state, "")
	case fireDedicate:
		b.burn(session, interaction, work, member, state, state.chosen)
	}
}

// pickPlayer keeps the chosen player in the panel. Choosing burns nothing. The burner, a bot and
// somebody who is not in the server are refused with a note, and the panel goes back to nobody chosen.
func (b bot) pickPlayer(session *discordgo.Session, interaction *discordgo.Interaction, ctx context.Context, data discordgo.MessageComponentInteractionData, member app.Member, state panelState) {
	chosen := state.chosen
	user, guildMember := data.Resolved.Users[chosen], data.Resolved.Members[chosen]
	valid := user != nil && guildMember != nil && !user.Bot && chosen != member.UserID
	flame, err := b.flame.View(ctx, member.ServerID)
	if err != nil {
		logInteractionError(interaction.ID, "view the flame", err)
		showResult(session, interaction, privateReply{Content: gifttext.BurnUnavailable, Components: []discordgo.MessageComponent{}})
		return
	}
	blocks := gifttext.FlameBlocks(flame, b.flame.Rules(), b.flame.Now(), mention)
	if !valid {
		state.chosen = fireNobody
		showResult(session, interaction, b.festivalPanel(flame, append(blocks, gifttext.ChooseAnotherPlayer), state))
		return
	}
	showResult(session, interaction, b.festivalPanel(flame, blocks, state))
}

// burn throws 1 Coal into the flame for the member. dedicatedTo is the player a dedication names, or
// empty for plain feeding. A dedication also posts in the channel, after the Coal is burned.
func (b bot) burn(session *discordgo.Session, interaction *discordgo.Interaction, ctx context.Context, member app.Member, state panelState, dedicatedTo string) {
	flame, burning, err := b.flame.Burn(ctx, member, 1)
	rules, now := b.flame.Rules(), b.flame.Now()
	dedication := ""
	if dedicatedTo != "" {
		dedication = mention(dedicatedTo)
	}
	switch reply := gifttext.BurnRejection(err, rules); {
	case err == nil:
		state.coal, state.added = state.coal+burning.Used, state.added+burning.Added
		total := app.Burning{Used: state.coal, Added: state.added, Left: burning.Left}
		blocks := gifttext.BurnedBlocks(total, dedication, flame, rules, now, mention)
		if dedicatedTo != "" && !b.postDedication(session, interaction, ctx, member.UserID, dedicatedTo, burning.Used, flame) {
			blocks = append(blocks, gifttext.BurnNotPosted)
		}
		showResult(session, interaction, b.festivalPanel(flame, blocks, state))
	case errors.Is(err, core.ErrFlameEventOver):
		showResult(session, interaction, b.festivalPanel(flame, gifttext.FlameEventOverBlocks(flame, rules, now, mention), state))
	case reply != "":
		showResult(session, interaction, b.festivalPanel(flame, append(gifttext.FlameBlocks(flame, rules, now, mention), reply), state))
	default:
		logInteractionError(interaction.ID, "burn the Coal", err)
		showResult(session, interaction, privateReply{Blocks: []string{gifttext.BurnUnavailable}, Components: festivalComponents(state), Accent: fireAccentColor})
	}
}

// postDedication tells the channel who dedicated a burning to whom, mentioning only those two. It
// reports whether the post was sent.
func (b bot) postDedication(session *discordgo.Session, interaction *discordgo.Interaction, ctx context.Context, burner, dedicatedTo string, pieces int, flame core.Flame) bool {
	blocks := b.avatars.blocks(gifttext.DedicatedPostBlocks(burner, mention(dedicatedTo), pieces, flame, b.flame.Rules(), b.flame.Now(), mention))
	post := &discordgo.MessageSend{
		Flags:           discordgo.MessageFlagsIsComponentsV2,
		AllowedMentions: &discordgo.MessageAllowedMentions{Users: []string{burner, dedicatedTo}},
	}
	reply := privateReply{Blocks: blocks, Image: b.festivalPicture(flame), Accent: fireAccentColor}
	if reply.Image != nil {
		post.Files = []*discordgo.File{reply.Image.file()}
	}
	post.Components = boxedComponents(reply)
	_, err := session.ChannelMessageSendComplex(interaction.ChannelID, post, discordgo.WithContext(ctx))
	if err != nil {
		logInteractionError(interaction.ID, "post the dedication to the channel", err)
		return false
	}
	return true
}

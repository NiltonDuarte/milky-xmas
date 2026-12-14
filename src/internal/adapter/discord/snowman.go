package discord

import (
	"context"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/NiltonDuarte/milky-xmas/src/internal/adapter/gifttext"
	"github.com/NiltonDuarte/milky-xmas/src/internal/adapter/snowmanart"
	"github.com/NiltonDuarte/milky-xmas/src/internal/app"
	"github.com/NiltonDuarte/milky-xmas/src/internal/core"
	"github.com/bwmarrin/discordgo"
)

const snowmanCommandName = gifttext.SnowmanCommand

// slowSnowmanChoice is how long a choice may take before its timing is logged.
const slowSnowmanChoice = 1500 * time.Millisecond

// The builder keeps its draft in the component IDs, so a restart of the bot does not lose it:
//
//	snowman:pick:<part>:<draft>   the menu of a part
//	snowman:page:<page>:<draft>   the button to the other page
//	snowman:build:<page>:<draft>  the Build or Save button
//	snowman:show                  the button that shows a saved snowman to the channel
//	snowman:intro:<step>          the buttons of the introduction: yes, away, kidding
//
// The draft is one character for each part, the position of the chosen option in its list: 0-9, then
// a-z for 10 and up, so a part may have up to 25 options (what a Discord menu holds). The builder
// has two pages: the head and face (hat, eyes, nose, mouth), then the body (arms, chest, feet).
const (
	snowmanPrefix         = "snowman:"
	snowmanPickID         = "snowman:pick:"
	snowmanPageID         = "snowman:page:"
	snowmanSaveID         = "snowman:build:"
	snowmanShowID         = "snowman:show"
	snowmanIntroYesID     = "snowman:intro:yes"
	snowmanIntroAwayID    = "snowman:intro:away"
	snowmanIntroKiddingID = "snowman:intro:kidding"
)

// snowmanPage is one of the builder's two screens.
type snowmanPage string

const (
	faceStep snowmanPage = "face"
	bodyStep snowmanPage = "body"
)

// pageParts are the parts chosen on a page, in the order of its menus.
var pageParts = map[snowmanPage][]core.SnowmanPart{
	faceStep: {core.SnowmanHat, core.SnowmanEyes, core.SnowmanNose, core.SnowmanMouth},
	bodyStep: {core.SnowmanArms, core.SnowmanButtons, core.SnowmanGround},
}

// pageOf is the page that holds the part's menu.
func pageOf(part core.SnowmanPart) snowmanPage {
	for _, candidate := range pageParts[faceStep] {
		if candidate == part {
			return faceStep
		}
	}
	return bodyStep
}

func snowmanCommand() *discordgo.ApplicationCommand {
	return &discordgo.ApplicationCommand{
		Type: discordgo.ChatApplicationCommand, Name: snowmanCommandName, Description: "Build a snowman with your Snowballs",
		Options: []*discordgo.ApplicationCommandOption{
			{Type: discordgo.ApplicationCommandOptionSubCommand, Name: gifttext.SnowmanBuild, Description: "Build your snowman, or change it"},
			{
				Type: discordgo.ApplicationCommandOptionSubCommand, Name: gifttext.SnowmanView, Description: "See your snowman, or another player's",
				Options: []*discordgo.ApplicationCommandOption{
					{Type: discordgo.ApplicationCommandOptionUser, Name: "player", Description: "Player whose snowman to see (yours if left out)"},
				},
			},
		},
	}
}

// draftDigits are the characters of a draft: the position of an option is the index of its character.
const draftDigits = "0123456789abcdefghijklmnopqrstuvwxyz"

// encodeDraft is the draft as it travels in a component ID.
func encodeDraft(snowman core.Snowman) string {
	code := make([]byte, len(core.SnowmanParts))
	for i, part := range core.SnowmanParts {
		for position, option := range core.SnowmanOptions(part) {
			if option.ID == snowman.Choice(part) {
				code[i] = draftDigits[position]
			}
		}
	}
	return string(code)
}

// decodeDraft reads a draft back. It reports false for anything this bot did not write.
func decodeDraft(code string) (core.Snowman, bool) {
	var snowman core.Snowman
	if len(code) != len(core.SnowmanParts) {
		return snowman, false
	}
	for i, part := range core.SnowmanParts {
		options := core.SnowmanOptions(part)
		position := strings.IndexByte(draftDigits, code[i])
		if position < 0 || position >= len(options) {
			return snowman, false
		}
		snowman = snowman.With(part, options[position].ID)
	}
	return snowman, true
}

// snowmanImage is the picture of a snowman, or nil when it cannot be drawn.
func snowmanImage(interaction *discordgo.Interaction, snowman core.Snowman) *privateImage {
	data, err := snowmanart.Render(snowman)
	if err != nil {
		logInteractionError(interaction.ID, "draw the snowman", err)
		return nil
	}
	return &privateImage{Name: snowmanart.Name, Data: data}
}

// builderImage is the picture the builder shows. It is drawn small so it arrives quickly after each
// choice. When keep is set, the message already shows this draft, so the picture is not sent again.
func builderImage(interaction *discordgo.Interaction, draft core.Snowman, keep bool) *privateImage {
	if keep {
		return &privateImage{Name: snowmanart.Name}
	}
	data, err := snowmanart.RenderPreview(draft)
	if err != nil {
		logInteractionError(interaction.ID, "draw the snowman", err)
		return nil
	}
	return &privateImage{Name: snowmanart.Name, Data: data}
}

// builderReply is the private builder: the picture of the draft and the page's menus, one for each
// part, each showing its current item, then the button to the other page, the button that saves, and
// the text about the price. An item the player has not found yet, or that is kept for the other list,
// has a lock. The picture is not sent again when keep is set.
func builderReply(interaction *discordgo.Interaction, sheet app.SnowmanSheet, draft core.Snowman, page snowmanPage, note string, keep bool) privateReply {
	code := encodeDraft(draft)
	var components []discordgo.MessageComponent
	for _, part := range pageParts[page] {
		var options []discordgo.SelectMenuOption
		for _, option := range core.SnowmanOptions(part) {
			item := discordgo.SelectMenuOption{
				Label:   option.Name,
				Value:   option.ID,
				Emoji:   &discordgo.ComponentEmoji{Name: gifttext.SnowmanItemEmoji(part, option.ID)},
				Default: draft.Choice(part) == option.ID,
			}
			switch {
			case option.Exclusive():
				item.Description = gifttext.SnowmanListName(option.Only) + " list only"
				if option.Only != sheet.List {
					item.Label = "🔒 " + item.Label
				}
			case !sheet.Found.Owns(part, option.ID):
				item.Description = "Not found yet: it drops from opened gifts"
				item.Label = "🔒 " + item.Label
			}
			options = append(options, item)
		}
		components = append(components, discordgo.ActionsRow{Components: []discordgo.MessageComponent{
			discordgo.SelectMenu{
				CustomID:    snowmanPickID + string(part) + ":" + code,
				Placeholder: gifttext.SnowmanPartEmoji(part) + " " + gifttext.SnowmanPartName(part),
				Options:     options,
			},
		}})
	}
	label := "Save changes"
	disabled := false
	if !sheet.Saved {
		label = "Build for " + strconv.FormatInt(sheet.Price, 10) + " Snowballs"
		disabled = sheet.Snowballs < sheet.Price
	}
	next := discordgo.Button{CustomID: snowmanPageID + string(bodyStep) + ":" + code, Label: "Body", Style: discordgo.PrimaryButton, Emoji: &discordgo.ComponentEmoji{Name: "⛄"}}
	if page == bodyStep {
		next = discordgo.Button{CustomID: snowmanPageID + string(faceStep) + ":" + code, Label: "Head", Style: discordgo.PrimaryButton, Emoji: &discordgo.ComponentEmoji{Name: "🎩"}}
	}
	components = append(components, discordgo.ActionsRow{Components: []discordgo.MessageComponent{
		next,
		discordgo.Button{CustomID: snowmanSaveID + string(page) + ":" + code, Label: label, Style: discordgo.SuccessButton, Disabled: disabled, Emoji: &discordgo.ComponentEmoji{Name: "✅"}},
	}})
	return privateReply{
		Content:    gifttext.SnowmanBuilder(sheet, note),
		Image:      builderImage(interaction, draft, keep),
		Components: components,
		// The menus and the buttons sit between the picture and the text, so they stay in view.
		ComponentsFirst: true,
		Accent:          0x7FB8E0,
	}
}

// introReply is what a player sees the first time they build: Anna asks if they want to build a
// snowman, and the player answers with a button. Sending Anna away changes the picture and the button.
// It is nil when the pictures cannot be read.
func introReply(interaction *discordgo.Interaction, away bool) *privateReply {
	name, read := snowmanart.IntroAskName, snowmanart.IntroAsk
	buttons := []discordgo.MessageComponent{
		discordgo.Button{CustomID: snowmanIntroYesID, Label: "YES!", Style: discordgo.SuccessButton},
		discordgo.Button{CustomID: snowmanIntroAwayID, Label: "Go away, Anna!", Style: discordgo.DangerButton},
	}
	if away {
		name, read = snowmanart.IntroAwayName, snowmanart.IntroAway
		buttons = []discordgo.MessageComponent{
			discordgo.Button{CustomID: snowmanIntroKiddingID, Label: "I was kidding!", Style: discordgo.PrimaryButton},
		}
	}
	data, err := read()
	if err != nil {
		logInteractionError(interaction.ID, "read the snowman introduction", err)
		return nil
	}
	return &privateReply{
		Image:      &privateImage{Name: name, Data: data},
		Components: []discordgo.MessageComponent{discordgo.ActionsRow{Components: buttons}},
		Accent:     0x7FB8E0,
	}
}

func (b bot) handleSnowman(session *discordgo.Session, interaction *discordgo.Interaction, data discordgo.ApplicationCommandInteractionData) {
	switch {
	case commandSubcommand(data.Options, gifttext.SnowmanBuild) != nil:
		b.handleSnowmanBuild(session, interaction)
	case commandSubcommand(data.Options, gifttext.SnowmanView) != nil:
		b.handleSnowmanView(session, interaction, data)
	}
}

// handleSnowmanBuild opens the builder on the player's snowman. A player without a snowman first
// meets Anna, who asks whether they want to build one.
func (b bot) handleSnowmanBuild(session *discordgo.Session, interaction *discordgo.Interaction) {
	respondPrivatelyWith(session, interaction, func(ctx context.Context, member app.Member) privateReply {
		sheet, err := b.service.ViewSnowman(ctx, member)
		if err != nil {
			logInteractionError(interaction.ID, "open the snowman builder", err)
			return privateReply{Content: gifttext.SnowmanUnavailable}
		}
		if !sheet.Saved {
			if intro := introReply(interaction, false); intro != nil {
				return *intro
			}
		}
		return builderReply(interaction, sheet, sheet.Snowman, faceStep, "", false)
	})
}

// handleSnowmanView shows a snowman to its viewer only.
func (b bot) handleSnowmanView(session *discordgo.Session, interaction *discordgo.Interaction, data discordgo.ApplicationCommandInteractionData) {
	sub := commandSubcommand(data.Options, gifttext.SnowmanView)
	respondPrivatelyWith(session, interaction, func(ctx context.Context, viewer app.Member) privateReply {
		target, name, self := viewer, memberDisplayName(interaction.Member, interaction.Member.User), true
		for _, option := range sub.Options {
			if option == nil || option.Name != "player" || option.Type != discordgo.ApplicationCommandOptionUser {
				continue
			}
			id, _ := option.Value.(string)
			user := (*discordgo.User)(nil)
			member := (*discordgo.Member)(nil)
			if data.Resolved != nil {
				user, member = data.Resolved.Users[id], data.Resolved.Members[id]
			}
			if id == "" || user == nil || member == nil {
				return privateReply{Content: "Choose another player in this server."}
			}
			target, name, self = app.Member{ServerID: viewer.ServerID, UserID: id}, memberDisplayName(member, user), id == viewer.UserID
		}
		sheet, err := b.service.ViewSnowman(ctx, target)
		if err != nil {
			logInteractionError(interaction.ID, "view a snowman", err)
			return privateReply{Content: gifttext.SnowmanUnavailable}
		}
		if !sheet.Saved {
			return privateReply{Content: gifttext.SnowmanNone(name, self)}
		}
		return privateReply{Content: gifttext.SnowmanOf(name, sheet.Snowman), Image: snowmanImage(interaction, sheet.Snowman), Accent: 0x7FB8E0}
	})
}

// snowmanComponent answers a menu or button of the builder. Pressing one acknowledges first, then
// the same message shows the new draft.
func (b bot) snowmanComponent(session *discordgo.Session, interaction *discordgo.Interaction, data discordgo.MessageComponentInteractionData) {
	if interaction.Member == nil || interaction.Member.User == nil {
		return
	}
	started := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), 2500*time.Millisecond)
	err := session.InteractionRespond(interaction, &discordgo.InteractionResponse{Type: discordgo.InteractionResponseDeferredMessageUpdate}, discordgo.WithContext(ctx))
	cancel()
	if err != nil {
		logInteractionError(interaction.ID, "answer the snowman builder", err)
		return
	}
	answered := time.Since(started)
	defer func() {
		if total := time.Since(started); total > slowSnowmanChoice {
			log.Printf("Slow snowman choice %s: answered in %s, shown in %s", strings.SplitN(data.CustomID, ":", 3)[1], answered, total)
		}
	}()
	member := app.Member{ServerID: interaction.GuildID, UserID: interaction.Member.User.ID}
	work, cancelWork := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelWork()

	id := data.CustomID
	switch {
	case id == snowmanShowID:
		b.showSnowman(work, session, interaction, member)
		return
	case id == snowmanIntroAwayID:
		if intro := introReply(interaction, true); intro != nil {
			showResult(session, interaction, *intro)
			return
		}
		b.startBuilder(work, session, interaction, member)
		return
	case id == snowmanIntroYesID || id == snowmanIntroKiddingID:
		b.startBuilder(work, session, interaction, member)
		return
	case strings.HasPrefix(id, snowmanPickID) && len(data.Values) == 1:
		part, code, found := strings.Cut(strings.TrimPrefix(id, snowmanPickID), ":")
		draft, ok := decodeDraft(code)
		if _, known := core.FindSnowmanOption(core.SnowmanPart(part), data.Values[0]); found && ok && known {
			b.chooseSnowmanOption(work, session, interaction, member, draft, core.SnowmanPart(part), data.Values[0])
			return
		}
	case strings.HasPrefix(id, snowmanPageID):
		page, code, found := strings.Cut(strings.TrimPrefix(id, snowmanPageID), ":")
		if draft, ok := decodeDraft(code); found && ok && validPage(snowmanPage(page)) {
			b.showBuilder(work, session, interaction, member, draft, snowmanPage(page), "", true)
			return
		}
	case strings.HasPrefix(id, snowmanSaveID):
		page, code, found := strings.Cut(strings.TrimPrefix(id, snowmanSaveID), ":")
		if draft, ok := decodeDraft(code); found && ok && validPage(snowmanPage(page)) {
			b.saveSnowman(work, session, interaction, member, draft, snowmanPage(page))
			return
		}
	}
	showResult(session, interaction, privateReply{Content: "This snowman builder is out of date. Open it again with `/snowman build`.", Components: []discordgo.MessageComponent{}})
}

func validPage(page snowmanPage) bool { return page == faceStep || page == bodyStep }

// startBuilder opens the builder on the player's snowman after the introduction.
func (b bot) startBuilder(ctx context.Context, session *discordgo.Session, interaction *discordgo.Interaction, member app.Member) {
	sheet, err := b.service.ViewSnowman(ctx, member)
	if err != nil {
		logInteractionError(interaction.ID, "open the snowman builder", err)
		showResult(session, interaction, privateReply{Content: gifttext.SnowmanUnavailable, Components: []discordgo.MessageComponent{}})
		return
	}
	showResult(session, interaction, builderReply(interaction, sheet, sheet.Snowman, faceStep, "", false))
}

// showBuilder redraws the builder with the draft. The message already shows the draft's picture when
// keep is set, so only the buttons and menus change.
func (b bot) showBuilder(ctx context.Context, session *discordgo.Session, interaction *discordgo.Interaction, member app.Member, draft core.Snowman, page snowmanPage, note string, keep bool) {
	sheet, err := b.service.ViewSnowman(ctx, member)
	if err != nil {
		logInteractionError(interaction.ID, "redraw the snowman builder", err)
		showResult(session, interaction, privateReply{Content: gifttext.SnowmanUnavailable, Components: []discordgo.MessageComponent{}})
		return
	}
	showResult(session, interaction, builderReply(interaction, sheet, draft, page, note, keep))
}

// chooseSnowmanOption puts the chosen option in the draft. An option the player may not use, because
// they have not found it or it is kept for the other list, leaves the draft as it was and says why.
func (b bot) chooseSnowmanOption(ctx context.Context, session *discordgo.Session, interaction *discordgo.Interaction, member app.Member, draft core.Snowman, part core.SnowmanPart, id string) {
	sheet, err := b.service.ViewSnowman(ctx, member)
	if err != nil {
		logInteractionError(interaction.ID, "choose a snowman option", err)
		showResult(session, interaction, privateReply{Content: gifttext.SnowmanUnavailable, Components: []discordgo.MessageComponent{}})
		return
	}
	note, keep := "", false
	if choice := draft.With(part, id); choice.Check(sheet.List, sheet.Found) != nil {
		note, keep = "🔒 "+gifttext.SnowmanRejection(choice.Check(sheet.List, sheet.Found)), true
	} else {
		keep = choice == draft
		draft = choice
	}
	showResult(session, interaction, builderReply(interaction, sheet, draft, pageOf(part), note, keep))
}

// saveSnowman builds or changes the snowman. A first build is announced in the channel; a change
// stays private, with a button to show the snowman again.
func (b bot) saveSnowman(ctx context.Context, session *discordgo.Session, interaction *discordgo.Interaction, member app.Member, draft core.Snowman, page snowmanPage) {
	built, err := b.service.BuildSnowman(ctx, member, draft)
	if err != nil {
		reply := gifttext.SnowmanRejection(err)
		if reply == "" {
			logInteractionError(interaction.ID, "save the snowman", err)
			reply = gifttext.SnowmanUnavailable
		}
		b.showBuilder(ctx, session, interaction, member, draft, page, "⚠️ "+reply, true)
		return
	}
	result := privateReply{
		Content: gifttext.SnowmanSaved(built) + "\n" + gifttext.SnowmanParts(built.Snowman),
		Image:   snowmanImage(interaction, built.Snowman),
		// An empty list takes the builder's menus off the message.
		Components: []discordgo.MessageComponent{},
		Accent:     0x7FB8E0,
	}
	if built.First {
		if err := b.postSnowman(ctx, session, interaction.ChannelID, member.UserID, built.Snowman, gifttext.SnowmanAnnouncement); err != nil {
			logInteractionError(interaction.ID, "announce the snowman", err)
		}
	} else {
		result.Components = []discordgo.MessageComponent{discordgo.ActionsRow{Components: []discordgo.MessageComponent{
			discordgo.Button{CustomID: snowmanShowID, Label: "Show it to the channel", Style: discordgo.SecondaryButton, Emoji: &discordgo.ComponentEmoji{Name: "📣"}},
		}}}
	}
	showResult(session, interaction, result)
}

// showSnowman posts the player's own snowman to the channel.
func (b bot) showSnowman(ctx context.Context, session *discordgo.Session, interaction *discordgo.Interaction, member app.Member) {
	sheet, err := b.service.ViewSnowman(ctx, member)
	if err != nil || !sheet.Saved {
		if err != nil {
			logInteractionError(interaction.ID, "show the snowman", err)
		}
		showResult(session, interaction, privateReply{Content: gifttext.SnowmanNone("", true), Components: []discordgo.MessageComponent{}})
		return
	}
	text := "⛄ Your snowman is now shown in the channel."
	if err := b.postSnowman(ctx, session, interaction.ChannelID, member.UserID, sheet.Snowman, gifttext.SnowmanShown); err != nil {
		logInteractionError(interaction.ID, "post the snowman", err)
		text = "⛄ I couldn't post your snowman in this channel."
	}
	showResult(session, interaction, privateReply{
		Content: text + "\n" + gifttext.SnowmanParts(sheet.Snowman), Image: snowmanImage(interaction, sheet.Snowman),
		Components: []discordgo.MessageComponent{}, Accent: 0x7FB8E0,
	})
}

// postSnowman puts a snowman's picture in the channel, tagging its owner.
func (b bot) postSnowman(ctx context.Context, session *discordgo.Session, channelID, userID string, snowman core.Snowman, text func(string) string) error {
	data, err := snowmanart.Render(snowman)
	if err != nil {
		return err
	}
	picture := (&privateImage{Name: snowmanart.Name, Data: data}).file()
	_, err = session.ChannelMessageSendComplex(channelID, &discordgo.MessageSend{
		Content: b.avatars.message(text("<@" + userID + ">")),
		Embeds:  []*discordgo.MessageEmbed{{Image: &discordgo.MessageEmbedImage{URL: "attachment://" + picture.Name}}},
		Files:   []*discordgo.File{picture},
		AllowedMentions: &discordgo.MessageAllowedMentions{
			Parse: []discordgo.AllowedMentionType{},
			Users: []string{userID},
		},
	}, discordgo.WithContext(ctx))
	return err
}

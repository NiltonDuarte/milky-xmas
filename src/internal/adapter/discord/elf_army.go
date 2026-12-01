package discord

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/NiltonDuarte/milky-xmas/src/internal/app"
	"github.com/bwmarrin/discordgo"
)

const (
	elfRoleName   = "elfs"
	elfButtonID   = "elfs:join"
	elfButtonText = "Join the elf army 🛷"
	// elfArmyCommandName posts the button, for moderators.
	elfArmyCommandName = "elf-army"
	elfArmyInvitation  = "🎄 Want to join the elves?"
	// elfRoleColor is Christmas green.
	elfRoleColor = 0x165B33
)

// elfArmyComponents is the button row that gives the elfs role.
func elfArmyComponents() []discordgo.MessageComponent {
	return []discordgo.MessageComponent{discordgo.ActionsRow{Components: []discordgo.MessageComponent{
		discordgo.Button{Label: elfButtonText, Style: discordgo.SuccessButton, CustomID: elfButtonID},
	}}}
}

// ensureElfRole returns the ID of the server's "elfs" role, creating it when it is missing.
func ensureElfRole(ctx context.Context, session *discordgo.Session, guild string) (string, error) {
	roles, err := session.GuildRoles(guild, discordgo.WithContext(ctx))
	if err != nil {
		return "", fmt.Errorf("list server roles: %w", err)
	}
	for _, role := range roles {
		if role != nil && strings.EqualFold(role.Name, elfRoleName) {
			return role.ID, nil
		}
	}
	mentionable, color := true, elfRoleColor
	role, err := session.GuildRoleCreate(guild, &discordgo.RoleParams{Name: elfRoleName, Mentionable: &mentionable, Color: &color},
		discordgo.WithContext(ctx))
	if err != nil {
		return "", fmt.Errorf("create the %s role: %w", elfRoleName, err)
	}
	return role.ID, nil
}

// prepareElfRole creates the role as soon as a server finishes setup, so the button works at once.
func prepareElfRole(ctx context.Context, session *discordgo.Session, guild string) {
	if _, err := ensureElfRole(ctx, session, guild); err != nil {
		log.Printf("Prepare the %s role in guild %s: %v", elfRoleName, guild, err)
	}
}

// elfButton gives the clicker the "elfs" role. The deferred private reply comes first, because
// the role calls go to Discord and can take longer than the three seconds Discord allows.
func (b bot) elfButton(session *discordgo.Session, interaction *discordgo.Interaction) {
	respondPrivately(session, interaction, func(ctx context.Context, member app.Member) string {
		role, err := ensureElfRole(ctx, session, member.ServerID)
		if err != nil {
			logInteractionError(interaction.ID, "find the elfs role", err)
			return "Could not find the elfs role. Ask a moderator to check my Manage Roles permission."
		}
		for _, owned := range interaction.Member.Roles {
			if owned == role {
				return "You are already in the elf army. 🛷"
			}
		}
		if err := session.GuildMemberRoleAdd(member.ServerID, member.UserID, role, discordgo.WithContext(ctx)); err != nil {
			logInteractionError(interaction.ID, "give the elfs role", err)
			return "Could not add you to the elf army. Ask a moderator to move my role above elfs."
		}
		return fmt.Sprintf("You joined the elf army! You now carry the <@&%s> tag. 🛷", role)
	})
}

func elfArmyCommand() *discordgo.ApplicationCommand {
	permission := int64(discordgo.PermissionManageMessages)
	return &discordgo.ApplicationCommand{
		Type: discordgo.ChatApplicationCommand, Name: elfArmyCommandName, Description: "Post the button to join the elf army",
		DefaultMemberPermissions: &permission,
		Options: []*discordgo.ApplicationCommandOption{{
			Type: discordgo.ApplicationCommandOptionChannel, Name: "channel", Description: "Where to post it (this channel by default)",
			ChannelTypes: []discordgo.ChannelType{discordgo.ChannelTypeGuildText},
		}},
	}
}

// handleElfArmy posts the elf army button where a moderator asks for it.
func (b bot) handleElfArmy(session *discordgo.Session, interaction *discordgo.Interaction, options []*discordgo.ApplicationCommandInteractionDataOption) {
	respondPrivately(session, interaction, func(ctx context.Context, member app.Member) string {
		if !moderates(interaction.Member) {
			return "You need Manage Messages or Manage Server permission to post the elf army button."
		}
		channelID := interaction.ChannelID
		for _, option := range options {
			if value, ok := option.Value.(string); ok && option.Name == "channel" {
				channelID = value
			}
		}
		channel, err := session.State.Channel(channelID)
		if err != nil {
			channel, err = session.Channel(channelID, discordgo.WithContext(ctx))
		}
		if err != nil || channel == nil || channel.GuildID != member.ServerID || channel.Type != discordgo.ChannelTypeGuildText {
			return "Choose a text channel in this server."
		}
		if _, err := ensureElfRole(ctx, session, member.ServerID); err != nil {
			logInteractionError(interaction.ID, "prepare the elfs role", err)
			return "Could not find or create the elfs role. Check my Manage Roles permission."
		}
		if _, err := session.ChannelMessageSendComplex(channelID, &discordgo.MessageSend{
			Content: elfArmyInvitation, Components: elfArmyComponents(),
			AllowedMentions: &discordgo.MessageAllowedMentions{Parse: []discordgo.AllowedMentionType{}},
		}, discordgo.WithContext(ctx)); err != nil {
			logInteractionError(interaction.ID, "post the elf army button", err)
			return fmt.Sprintf("Could not post the button. Check that I can write in <#%s>.", channelID)
		}
		return fmt.Sprintf("Posted the elf army button in <#%s>.", channelID)
	})
}

// elfRoleOf is the elfs role of the server a channel belongs to, from what the session already
// knows, so announcing something costs no extra request. It is empty when there is none.
func elfRoleOf(session *discordgo.Session, channelID string) string {
	if session.State == nil {
		return ""
	}
	channel, err := session.State.Channel(channelID)
	if err != nil {
		return ""
	}
	guild, err := session.State.Guild(channel.GuildID)
	if err != nil {
		return ""
	}
	session.State.RLock()
	defer session.State.RUnlock()
	for _, role := range guild.Roles {
		if role != nil && strings.EqualFold(role.Name, elfRoleName) {
			return role.ID
		}
	}
	return ""
}

// elfPing lets a message notify the elfs role and nobody else.
func elfPing(role string) *discordgo.MessageAllowedMentions {
	allowed := &discordgo.MessageAllowedMentions{Parse: []discordgo.AllowedMentionType{}}
	if role != "" {
		allowed.Roles = []string{role}
	}
	return allowed
}

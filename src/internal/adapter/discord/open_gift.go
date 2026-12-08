package discord

import (
	"context"

	"github.com/NiltonDuarte/milky-xmas/src/internal/adapter/gifttext"
	"github.com/NiltonDuarte/milky-xmas/src/internal/app"
	"github.com/NiltonDuarte/milky-xmas/src/internal/core"
	"github.com/bwmarrin/discordgo"
)

func openCommand() *discordgo.ApplicationCommand {
	minQuantity := float64(1)
	return &discordgo.ApplicationCommand{
		Type: discordgo.ChatApplicationCommand, Name: gifttext.OpenCommand, Description: "Open a gift",
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type: discordgo.ApplicationCommandOptionSubCommand, Name: "gift", Description: "Open your gifts for surprises",
				Options: []*discordgo.ApplicationCommandOption{
					{
						Type: discordgo.ApplicationCommandOptionString, Name: "rarity", Description: "Gift rarity", Required: true,
						Choices: []*discordgo.ApplicationCommandOptionChoice{
							{Name: "Normal", Value: string(core.NormalGift)},
							{Name: "Rare", Value: string(core.RareGift)},
							{Name: "Epic", Value: string(core.EpicGift)},
						},
					},
					{Type: discordgo.ApplicationCommandOptionInteger, Name: "quantity", Description: "How many to open (1 if left out)",
						MinValue: &minQuantity, MaxValue: core.MaxOpenedGifts},
				},
			},
		},
	}
}

// handleOpenGift acknowledges privately first, so only the player sees the surprise.
func (b bot) handleOpenGift(session *discordgo.Session, interaction *discordgo.Interaction, data discordgo.ApplicationCommandInteractionData) {
	sub := commandSubcommand(data.Options, "gift")
	if sub == nil {
		return
	}
	var rarity core.GiftRarity
	quantity := int64(1)
	for _, option := range sub.Options {
		switch {
		case option == nil:
		case option.Name == "rarity" && option.Type == discordgo.ApplicationCommandOptionString:
			value, _ := option.Value.(string)
			rarity = core.GiftRarity(value)
		case option.Name == "quantity" && option.Type == discordgo.ApplicationCommandOptionInteger:
			// DiscordGo decodes numeric options as float64. Anything else is refused as 0.
			value, ok := option.Value.(float64)
			quantity = 0
			if ok && value >= 1 && value <= core.MaxOpenedGifts && value == float64(int64(value)) {
				quantity = int64(value)
			}
		}
	}
	respondPrivately(session, interaction, func(ctx context.Context, member app.Member) string {
		opened, err := b.service.OpenGift(ctx, member, rarity, quantity)
		if err != nil {
			if reply := gifttext.OpenRejection(err, quantity); reply != "" {
				return reply
			}
			logInteractionError(interaction.ID, "open a gift", err)
			return gifttext.OpenUnavailable
		}
		return gifttext.OpenedGift(rarity, opened)
	})
}

package gifttext

import "strings"

// The list of commands is "/help me-milky".
const (
	HelpCommand    = "help"
	HelpSubcommand = "me-milky"
)

// HelpAccess says which restricted command groups the player may use.
type HelpAccess struct {
	Moderator bool // Manage Messages
	Manager   bool // Manage Server
}

// Help lists the commands available to the player.
func Help(access HelpAccess) string {
	var text strings.Builder
	text.WriteString("## 🎅 Milky Xmas commands\n```\n")
	for _, line := range []string{
		"/daily claim                    Claim your daily gifts",
		"/look in-your-stocking          See your gifts and items",
		"/send gift <player> <item> <n>  Send gifts or Coal",
		"/open gift <rarity> <n>         Open gifts for surprises",
		"/naughty or-nice-list           See your Bad and Good deeds",
		"/throw snowball <player> <type> Throw a snowball",
		"/snowman build                  Build your snowman, or change it",
		"/snowman view [player]          See a snowman",
		"/advent calendar                See your Advent doors",
		"/water                          Water the Christmas tree",
		"/fire festival                  See the demon's flame and feed it Coal",
		"/stats                          Server stats and leaderboards",
		"/guide                          Learn how to play the event",
		"/help me-milky                  Show this list",
	} {
		text.WriteString(line + "\n")
	}
	text.WriteString("```")
	if access.Moderator || access.Manager {
		text.WriteString("\n**Moderator commands**\n```\n")
		if access.Moderator {
			text.WriteString("/mod-guide                Everything about the bot\n")
			text.WriteString("/grinch summon            Summon the Grinch\n")
			text.WriteString("/spirit                   Reveal the Christmas spirit\n")
			text.WriteString("/elf-army [channel]       Post the button to join the elfs\n")
		}
		if access.Manager {
			text.WriteString("/setup view               See the configured channels\n")
			text.WriteString("/setup channel            Set a channel's permissions\n")
		}
		text.WriteString("```")
	}
	return text.String()
}

package gifttext

// UpdatesTopic is the guide topic with the latest changes and the known issues. Both guides show it.
const UpdatesTopic = "updates"

// updatesAndIssues sums up the newest CHANGELOG.md entries for players, then the known issues. Update
// it with the changelog, and keep only the two most recent dates: drop the oldest when a new one is added.
func updatesAndIssues() []string {
	return []string{
		"## 📰 Updates & Known issues",
		"### 🆕 December 22\n" +
			"⛄ **New snowman pieces!** Some new pieces for your snowman can now drop from the gifts you open with `/open gift`. Keep opening gifts to find them! 🎁",
		"### 🆕 December 21\n" +
			"🌲 **The Big Freeze deepens:** the tree now loses 10% of its water every hour. It takes many hands to keep it full, so water it together!",
		"### 🐞 Known issues\n" +
			"⏳ In the Discord phone app, the Grinch fight's countdowns do not tick. This is a Discord limitation; the time is still right.",
	}
}

package gifttext

// UpdatesTopic is the guide topic with the latest changes and the known issues. Both guides show it.
const UpdatesTopic = "updates"

// updatesAndIssues sums up the newest CHANGELOG.md entry for players, then the known issues. Update
// it with the changelog.
func updatesAndIssues() []string {
	return []string{
		"## 📰 Updates & Known issues",
		"### 🆕 December 8\n" +
			"🌟 **The spirit grows stronger:** the tree now feels the heart of whoever waters it. Kindness blooms, mischief sharpens, and the undecided just get wet hands.\n" +
			"❄️ **The Big Freeze:** frost, heavy snow and a sneaky Grinch with a bucket. The fuller the tree, the faster it dries. Water it together!\n" +
			"📬 `/send gift` now tags the player who receives it, without saying who sent it.\n" +
			"😈 Coal is more likely on `/daily claim` as you near the Naughty list.\n" +
			"🟡 Normal gifts can now hold a Yellow Snowball, and throwing one warns you about your bad deeds.\n" +
			"🎀 `/open gift` can open up to 50 gifts at once: set `quantity`.",
		"### 🐞 Known issues\n" +
			"⏳ In the Discord phone app, the Grinch fight's countdowns do not tick. This is a Discord limitation; the time is still right.",
	}
}

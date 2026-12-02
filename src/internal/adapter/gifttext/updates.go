package gifttext

// UpdatesTopic is the guide topic with the latest changes and the known issues. Both guides show it.
const UpdatesTopic = "updates"

// updatesAndIssues sums up the newest CHANGELOG.md entry for players, then the known issues. Update
// it with the changelog.
func updatesAndIssues() []string {
	return []string{
		"## 📰 Updates & Known issues",
		"### 🆕 December 2\n" +
			"🎁 In the Grinch fight, 🎁 now gives a real gift: Normal, Rare or Epic, by your points. Gifts from earlier fights were paid.\n" +
			"🕛 Days change at midnight EST: Advent doors, daily limits.\n" +
			"⚖️ Neutral players (−24 to +24) get 1 gift or 1 Coal on `/daily claim`. The farther from 0, the better the gift chance.\n" +
			"💧 Watering gives +1 aura unless you are on the Naughty list.\n" +
			"📅 Missed Advent doors stay open until the event ends.",
		"### 🐞 Known issues\n" +
			"⏳ In the Discord phone app, the Grinch fight's countdowns do not tick. This is a Discord limitation; the time is still right.",
	}
}

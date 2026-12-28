package gifttext

// UpdatesTopic is the guide topic with the latest changes and the known issues. Both guides show it.
const UpdatesTopic = "updates"

// updatesAndIssues sums up the newest CHANGELOG.md entries for players, then the known issues. Update
// it with the changelog, and keep only the two most recent dates: drop the oldest when a new one is added.
func updatesAndIssues() []string {
	return []string{
		"## 📰 Updates & Known issues",
		"### 🆕 December 28\n" +
			"😈 **The demon's flame is burning!** Use `/fire festival` to feed it your Coal, together with the whole server, or dedicate a piece to someone. The flame falls every hour, so keep it alive and see what happens when it grows! 🔥",
		"### 🆕 December 26\n" +
			"🎅 **The Grinch has gone home.** The random events are over for this year: no more Grinch fights, no more gift drops and no more Christmas quotes. You can still throw snowballs, send gifts and Coal, and open gifts!",
		"### 🐞 Known issues\n" +
			"⏳ In the Discord phone app, the Grinch fight's countdowns do not tick. This is a Discord limitation; the time is still right.",
	}
}

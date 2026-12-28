# milky-xmas

Go Discord bot for the Milky community Christmas event.

## Develop

Use Go 1.26 or newer and OpenSpec. For a new feature, start with `$openspec-propose "your idea"` in Codex. Review the behavior scenarios and design, then implement the selected change with `$openspec-apply-change <change-id>`. See [AGENTS.md](AGENTS.md) for the complete development and review process.

Run the checks from the repo root.

```sh
go fmt ./...
go vet ./...
go test -race -count=1 ./...
openspec validate --all --strict --no-interactive
openspec validate --archived --no-interactive
```

The test suite checks FCIS dependency direction, the core rules, and command handling through both adapters.

## Local acceptance testing

Start the local chat from the repository root.

```sh
go run ./src/cmd/web
```

Open [http://127.0.0.1:8080](http://127.0.0.1:8080) and send `/help me-milky`. The transcript should show your command and the list of commands. Send `/unknown` to see an error that lists the supported commands, then send `/help me-milky` again to verify recovery.

Send `/daily claim` to collect a random 1–10 gifts. The transcript shows “🎅🏻 Christmas won’t be Christmas without any presents. You collected X gifts 🎁.” with the amount awarded in place of X, followed by the rarity. Send it again immediately to see how long remains until the next claim. The local fixture shares one test identity across tabs and resets when the web process restarts.

The chat binds to loopback and works with fixture behavior. It requires no Discord credentials. The transcript lives in the current page.

The planned opt-in Discord mode for the local chat can read or post bot messages in a configured test channel. That mode keeps the token server-side and uses Discord channel permissions to scope access. [Discord message endpoints](https://docs.discord.com/developers/resources/message#get-channel-messages)

## Discord test server

Create a bot in the [Discord Developer Portal](https://discord.com/developers/applications) and install it in a test server with the bot and application commands scopes. Use a channel where your account can send messages and use application commands. Leave the application's Interactions Endpoint URL blank so it receives interactions through the Gateway. [Discord interaction delivery](https://docs.discord.com/developers/interactions/receiving-and-responding)

Set `DISCORD_BOT_TOKEN` to the bot token in your local environment and set `DISCORD_GUILD_ID` to the test server ID. The bot serves only that server, so a test bot and the production bot can share a token as long as each has its own server. Set `MILKY_GIFT_DB` to a SQLite file on a persistent writable volume. The bot creates the file and schema on startup. Keep that file across restarts to retain gift inventories, aura, and cooldowns.

Start the bot:

```sh
go run ./src/cmd/discord
```

Wait for the startup log to report that the bot is ready. In Discord, enable commands in a text channel with `/setup channel`, then send the Milky Xmas `/help me-milky` command there. The expected result is a private list of commands. Check that the command is available in the configured server and can be used by a member with application command permissions.

In the test server, invoke `/daily claim`. Check that you see the same success message as in the local chat with an amount from 1 to 10 in a private reply. Invoke it again immediately and check that it shows the remaining cooldown. Restart the bot with the same database and try again to check that the original cooldown persists.

## Production

The production bot runs on a Google Cloud VM and is built, deployed, and backed up by GitHub. See the [deployment guide](docs/deployment.md).

## Gift transfers and aura

Daily claims award one rarity per claim with a 70% chance of normal, 25% rare, and 5% epic. Daily gifts saved before this update become normal gifts. Aura is a single scale from -50 (bad deeds) to +50 (good deeds), and everyone starts neutral at 0. Each gift sent moves the sender 5, 10, or 30 points toward good, respectively. In `/send gift`, choose Coal to transfer Coal, which moves the sender 5 points per item toward bad. The aura never leaves the scale. `/naughty or-nice-list` draws the scale with a marker on its middle, a finger under your place, and your value beside your side. Upgrading from the earlier separate Bad and Good percentages resets everyone to 0.

A gift, Coal, or Yellow Snowball moves the sender's aura only once a day per recipient in each direction, and the aura rises and falls at most 15 points per EST day; the items always move. The daily claim also gives the Naughty list 1 Coal. A neutral player (−24 to +24) gets only one gift, of the drawn rarity, or 1 Coal instead: the gift chance is 50% at 0, grows by 2 points for each point of good aura (98% at +24), and falls toward the Naughty list (10% at −24). Watering pushes the aura further toward the player's side: at +4 or more it is a good deed (+1), at −4 or less a bad deed (−1), and from −3 to +3 it moves nothing (`aura.water_neutral`). The water it adds still depends only on the lists.

### Nice list and Naughty list

At +25 or more a player is on the Nice list, and at -25 or less on the Naughty list. A claim, watering, or drop uses the aura the player has at that moment; a Grinch fight uses the aura they had on entering it. The numbers are the `aura` section of `tuning.yaml`.

| Where | Nice list | Naughty list |
| --- | --- | --- |
| `/daily claim` | 1 more gift | 1 Yellow Snowball |
| `/water` | 3% instead of 2% | 1% instead of 2% |
| Random Active Drop | better odds of rare and epic | |
| Gift Rain | | 25% chance of getting the gift twice; 30s between collections instead of 1 minute |
| Grinch fight | 20% more attack damage; a wrong defense or a counterattack costs 34% HP instead of 20% | a wrong defense or a counterattack costs 10% HP; no Coal if the Grinch wins |

In the local chat, run `/naughty or-nice-list`, then `/daily claim`. Use the rarity shown in the reply to send one gift, for example `/send gift friend normal 1`. Check that the confirmation and a new `/naughty or-nice-list` show the expected aura. Try sending more than you claimed and check that the aura stays the same. The browser plays as `fixture`, and `friend` is a simulated recipient. A claim after giving away your last gift still shows the original cooldown.

In the Discord test server, use two human accounts with application command permissions. With the first account, run `/naughty or-nice-list`, claim gifts, then select the second account, the awarded rarity, and quantity 1 under `/send gift`. Check that both command results are private. The first account's aura moves toward good and the second account's aura stays neutral. With the second account, send the same gift back to verify it was credited. Try selecting yourself or a bot to check that the transfer is rejected. Restart the bot with the same SQLite database and confirm that both accounts keep their aura and current balances.

## Socks inventory

Run `/look in-your-stocking` (Discord: `/look`, subcommand `in-your-stocking`) to see your normal, rare, and epic gifts, Snowballs, Yellow Snowballs, and Coal, including items with zero balance. Snowballs, Yellow Snowballs, and Coal start at zero.

In a fresh local chat, run `/look in-your-stocking` to check all six balances are zero. Run `/daily claim`, then `/look in-your-stocking` and check the quantity for the awarded rarity. Send one gift to `friend` and use `/look in-your-stocking` to check that balance decreased by one.

In the Discord test server, invoke `/look in-your-stocking` and check that only your account can see the reply, with the stocking image above the inventory. Send a gift to a second account and confirm each account sees its updated balance when it runs `/look in-your-stocking`.

## Throw a snowball

In the Discord test server, use `/throw snowball` and select another player. Then choose the type, Normal or Yellow Snowball; the type is required, like the player. Each type appears only when you own one. A throw moves one snowball of that type from your inventory to the recipient's, and a Yellow Snowball also moves your aura 5 points toward bad. The sender sees a private confirmation and the bot mentions the recipient in the same channel with their new Snowball total. The recipient can run `/look in-your-stocking` to check the balance. If you have none to throw, or the recipient's inventory is full, the throw is refused and nothing moves. If the bot cannot post in that channel, the inventory still changes and the sender sees a delivery warning.

In the local chat, give yourself Snowballs first (they come from the Grinch fight rewards), then run `/throw snowball friend`. The transcript shows the confirmation and simulated notification, and a throw without a Snowball is refused. Use `/throw snowball friend yellow` to throw a Yellow Snowball from your inventory. Use `/send gift friend coal 1` to transfer Coal.


## Build a snowman

`/snowman build` opens a private builder. Before you have built a snowman, Anna asks "Do you wanna build a snowman?" in a box with an animated picture and two buttons, **YES!** and **Go away, Anna!**; the second changes the picture to "Okay, bye..." and leaves **I was kidding!**, and both lead to the builder. The builder shows the sky and a bare body in two pages. The first is the head and face: a menu each for the hat, eyes, nose and mouth, and a **Body** button below them. The second is the body: a menu each for the arms, chest and feet, and a **Head** button to go back. Every menu has a "none" choice, so a new snowman starts bare, and shows its current item with its emoji; an item you have not found has a 🔒. Both pages have the Build or Save button. The picture is drawn small (600×600) while you choose, so it arrives quickly, and is not sent again when only the page changes. Pressing **Build** saves it; the first snowman costs `snowman.price` normal Snowballs (15 by default; Yellow Snowballs do not count) and every change after that is free. Each player has one snowman. A few plain pieces (coal eyes, carrot, stones, branches, coal buttons, snow) are free; the other pieces drop from gifts opened with `/open gift` (`snowman.drops` in `tuning.yaml`: 10% of normal gifts, 30% of rare ones, every epic one), never the same piece twice, and the reply says what was found. Pieces not found yet show a 🔒 and are refused. For testing, `snowman.unlock_all: true` lets everyone use every piece (opening gifts still finds them); keep it off in production. The first one is announced in the channel where it was built, tagging its owner; after a change the reply offers a button that shows it again. `/snowman view` shows yours, and `/snowman view player:<name>` shows another player's, always only to the one who asked. The Angel horns are only for the Nice list and the Little horns only for the Naughty list: choosing one without the list is refused with the reason, and a snowman whose owner left the list is shown without it (it stays saved and comes back with the list). The builder keeps its draft in the buttons' IDs, so a restart does not lose it.

The pictures are transparent 800×1000 PNGs, already in place over one template, in `src/internal/adapter/snowmanart/art/`. A file named `<part>-<option>.png` is one layer of that option, and `<part>-<option>-<anything>.png` adds more layers to it (a left and a right arm); a file with `front` in the rest of its name, such as `arms-hands-front.png`, is drawn in front of the body instead of behind it (all the arms are). They are stacked from the back: `body.png`, arms, ground (in front of its base), buttons, mouth, eyes, nose, hat. The sky behind them, `background.jpg`, is 1000×1000, so the finished picture is square with the snowman in the middle. To add an option, draw the files, then add the option in `core/snowman.go`.

In the local chat there is no picture: `/snowman options` lists the choices, `/snowman build hat=santa eyes=lashes` builds or changes the snowman, and `/snowman view [player]` describes one.
## Advent calendar

Use `/advent calendar` to see your calendar: the calendar picture and 24 numbered buttons. Each player sees the buttons in their own order, and behind each door each player finds a different toy. Click a number to get its surprise, with a picture, in a private message. A door can be opened from midnight EST (UTC-5) on its December date until the event ends (January 4, 2027 at 20:00 EST, the tree's `event_end`); a missed door can be opened later in that time, and an opened door can be read again any time. An opened door turns green and can be clicked again to read its surprise. Doors that are not available are disabled.

The pictures are `src/internal/adapter/discord/advent/day_01.jpg` to `day_25.jpg`. `day_01.jpg` has no ticks and `day_N+1.jpg` has days 1 to N ticked. The picture follows the highest door the player opened, so it changes when they click a new door. Replace the files and rebuild the bot.

The surprises are 24 toys: their names are in `src/internal/adapter/adventtext/gifts.go` and their pictures in `src/internal/adapter/discord/gifts/`. Edit them and rebuild the bot. The order in the list is not the door number, because each player's order differs. The chicken salpicão recipe, an earlier surprise, is kept in [docs](docs/advent-recipe-chicken-salpicao.md).

The local chat has no buttons: `/advent calendar` lists the doors in your order, and `/advent open <day>` stands in for a click.

## Discord channel setup

When the bot joins a server, it asks moderators to configure it in the system channel or another text channel where it can post. Use `/setup channel` with a text channel and set `commands` and `boss` independently. Repeat for each channel. Both can be turned off to remove access. `/setup view` shows the configured channels. Setup requires **Manage Server** or **Administrator** permission.

Select a general channel with commands on and boss off. Select an event channel with boss on. The Christmas introduction, with its elf army button, is turned off for now (`introductionEnabled` in `app/guild_setup.go`); when on, the bot posts it the first time a channel is enabled for the boss. Check that `/help me-milky` works in the general channel and is refused in an unselected channel. Restart the bot and check that `/setup view` still shows the same choices.

## Gift notices

Choose one channel with `/setup channel` and `gifts: True`. After each `/send gift`, the bot tags the recipient there and says what arrived, without naming the sender. Turning it on in another channel moves it. The local chat shows the notice below the confirmation.

## Christmas quotes

Turn them on with `/setup channel` and `quotes: True` (the other two choices are set as usual; leaving `quotes` out keeps the current one). In those channels the bot posts a Christmas quote or poem after 3 player messages, at most one every 3 hours (the time of the last quote is saved, so a restart keeps the interval); both numbers are in the `quotes` section of `tuning.yaml`. A quiet channel gets nothing, and no quote repeats until all were shown. The texts are in `core/quotes.go` and must stay in the public domain. In the local chat, send `/message hi` until a quote appears.

## Grinch encounter

Use `/setup channel` to enable the boss in each Discord text channel where it may appear. Enable commands there too if moderators should be able to invoke `/grinch summon`. That command requires **Manage Messages**. Test it twice during an active fight and confirm that only one encounter starts. Use `/setup channel` for installations that previously selected a channel through `MILKY_GRINCH_CHANNEL_ID`.

The Grinch can also appear automatically. Each minute, the bot checks the designated channel for human activity within the last ten minutes and rolls a 10% spawn chance if there is no fight or automatic spawn cooldown. Automatic spawning cools down for 30 minutes after a fight. Manual summons skip that cooldown.

Click 🎅 **Start** in the announcement. The first click begins a one-minute countdown, and the fight starts at once when three players have pressed Start. There is no joining: everyone can take part, even after the fight has started, and a player is in the fight from their first accepted click on an attack button. If nobody presses it within one minute of the announcement, the encounter is cancelled. Only you see a confirmation of your Start, once. Clicking Start again does nothing. The fight is one panel (a Discord Components V2 message) with the Grinch image. A small text area of fixed height, in a box of their own, shows the Grinch's lines (a random line from a pool, with the damage his snowballs did to players, revivals, and the gifts and Snowballs players took back from him). The attack buttons of each phase sit in that box, below the text area, with the players' cards below the buttons in the same box. While players register it lists who joined. During the fight it shows the boss HP and a card for each of the eight players who dealt the most damage, with their HP, and one line for the others. The damage each player dealt appears only in the final standings. At the end it lists the damage, gift, and Snowball leaderboards, ten players each, and attaches the full standings when more players scored. Players with zero points are not listed, and a leaderboard nobody scored on is left out. Throw snowballs until the Grinch reaches 75% HP. The group has two minutes to do it. If time runs out, the Grinch wins. The shared three-minute countdown starts at 75% HP. The group needs four safe defenses per player, at least eight and at most thirty, and together they take him down to 45%. Choose 🎄 to defend. The defense emojis reshuffle after each accepted click. At 45%, the 🧊 and ☃️ attack grid appears, and a 🧊 hits 20% harder than a ☃️. The snowball, attack, and final phases each take eight hits per player, and at least fifteen. Clicks count as fast as players press (`grinch.click_cooldown` can add a wait), and the panel is refreshed right after each one. Every attack has a 10% chance of the Grinch hitting back, which costs as much HP as a missed defense (20%, 34% for the Nice list, 10% for the Naughty list). While somebody is out of HP, the panel names them and shows gift buttons. A player who is down gets back up by spending one of their gifts; a player standing spends theirs to bring back the one who fell first: normal 25% HP, rare 50%, epic 100% (`/grinch revive rare` in the local chat). When everybody is down, the Grinch waits 20 seconds before winning. These numbers are `grinch.hits`, `grinch.click_cooldown`, `grinch.counterattack_percent`, and `grinch.revive` in `tuning.yaml`. At 5%, each accepted ⚔️ deals its share of the last 5% and awards 2 points, and 🎁 draws 1–5 points and puts a gift in the player's stocking: a Normal gift for 1–2 points, a Rare for 3–4, and an Epic for 5. Fights from before this rule were paid once, when the bot started: every 3 points of a fight became a Rare gift and the rest Normal gifts. Only the final attack awards points. The points are kept for each player for later use, and the damage leaderboard shows only the damage dealt. Pick ❄️ for one Snowball in `/look in-your-stocking`. The attack and gift buttons are rerolled after each accepted choice, and the ❄️ button moves to another place in the row. The countdown continues through defense, the attack grid, and the final attack. The final message shows separate damage and gift rankings for everyone who joined. Give the bot **Attach Files** permission to include full standings when they exceed Discord's message limit. One player can fight and win alone. If all registered players reach zero HP and nobody gets back up, the Grinch wins. If the Grinch wins or escapes, every registered player receives one Coal and a number of Yellow Snowballs equal to the group size. A group of four receives four Yellow Snowballs per player.

In the local chat, use `/grinch summon`, then `/grinch join` to press Start. Any player can also just `/grinch hit` once the fight is running. Use `/grinch view` to see when combat has started. Use `/grinch hit 1` for snowballs, or `/grinch hit <tile>` for the numbered boards. The local fixture needs no Discord credentials.

## Reply formats

Moderators cannot hand out gifts: the `/give gift` command was removed on December 14, 2026, after a mistaken mass grant. Gifts come only from the daily claim, drops, the Grinch fight and other players. The `mod_gift` rows already in `player_history` stay as a record.

`/daily claim` uses a heading and code block, `/look in-your-stocking` shows the contents in three sections divided by lines, and `/naughty or-nice-list` uses a code block. In Discord, `/naughty or-nice-list` shows the bad good image above the aura scale, both in one box. The local chat shows the text only.

In the Discord test server, check that the aura image appears above the aura line.

The snowball notification reads `<recipient>❕  <sender> has thrown a <type> at you. 🥶`. In Discord it mentions the recipient and shows the snowball image below the text. Check that after `/throw snowball`.

The Grinch announcement shows the Grinch image below the registration text. In the Discord test server, summon the Grinch with `/grinch summon` and check the image, then press Start and confirm the image stays while the fight updates.

If the Grinch escapes or defeats all players, the final battle message shows only Max's image, with no Grinch image. A victory shows only the picture of the defeated Grinch. Check both endings in the Discord test server.

Run `/help me-milky` to list the commands you can use. In Discord, moderator commands appear only for members with the permission: Manage Messages for `/grinch summon`, Manage Server for `/setup`. The reply is private. The list is written by hand in `gifttext/help.go`, so update it when a command is added or renamed. In the Discord test server, run it with a regular account and with a moderator account and compare the lists.

## Activity drop updates

The Random Active Drop shows the Grinch and Max image and the Gift Rain shows the gift rain image. A player on the Nice list (+25 or more) has better odds of rare and epic gifts from the Random Active Drop. The button a player opens is disabled. When a drop's ten minutes run out, its message says that the Grinch stole all the presents. A Random Active Drop also loses its buttons and shows a Grinch GIF in place of its picture. A Gift Rain ends after ten collections and each has a 25% chance of Coal. When a drop ends or expires after ten minutes, its message is edited to say so and to list who collected what. Drops are kept in memory, so a restart leaves an open drop's message as it was.

In the Discord test server, enable a channel and chat until a drop appears. Check the image, that your clicked button is disabled, that a second account cannot open the same button, and that the final list appears after ten minutes. For a Gift Rain, collect ten times across accounts (one collection per minute each) and check the end and the Coal prizes. In the local chat, use `/message <text>` to trigger drops, `/drop collect <id>`, and `/drop expire <id>`.

## Advent calendar acceptance

In the Discord test server, run `/advent calendar`, click today's number, and check that the surprise arrives in a private message, the button turns green, and clicking it again shows the same surprise. Check that a later day's button is disabled, and that a second account sees a different button order.

**Temporary test window:** until November 29, 2026 (UTC), every Advent door is available, so the calendar can be tested before December. Doors opened in the window are stored separately and do not count in December. Remove the window from `core/advent.go` afterwards.

## Christmas tree

Run `/water` to water the server's Christmas tree. It starts withered at 10% water, loses 10% of its water every hour, rounded down and at least 1% (10% at 100%, 11% at 110%, 5% at 50%, 1% below 20%), no matter how often it is watered, and gains 2% per watering, so it takes about five players watering every hour to keep it full. It is full and alive from 100% and holds up to 110%, a reserve that keeps it alive for one hour without water. Each player can water once every hour. The event ends on January 4, 2027 at 20:00 EST (01:00 UTC on January 5). These numbers are the defaults of the `tree` section in `tuning.yaml` (`start_level`, `water_points`, `water_aura`, `decay_interval`, `decay_percent`, `water_cooldown`, `event_end`; `decay_percent: 0` is a fixed loss of 1% per interval); the 100% and 110% levels are fixed. After that the tree keeps its final level and `/water` only shows it privately. Each watering that counts also moves the player's aura 1 point further toward their side (`water_aura`; 0 turns this off): up at +4 or more, down at −4 or less, and not at all from −3 to +3 (`aura.water_neutral`). The reply shows `😇 Good deeds +1` or `😈 Bad deeds +1` when the aura moved. In Discord a watering is posted to the channel as one box with the tree picture, and a ten-square water bar. There are four pictures: up to 25%, 26% to 50%, 51% to 75%, and from 76%. From 100% up all ten squares are blue and the percentage shows the reserve. A refusal, such as watering too soon or watering a tree at 110%, is private; at 110% the player also sees the decorated tree. The local chat shows the same text without the image.

In the Discord test server, run `/water` from two accounts and check the public box, the picture, and `/naughty or-nice-list`, then run it again right away to see the private refusal. Restart the bot with the same database to check the level continues.

## The demon's flame

Inspired by the Badalona demon (burned every May) and the Gävle Yule goat (the straw goat of Sweden), the server has one flame for the whole event. Run `/fire festival` to open the festival: a private panel with the flame, the three players who threw the most Coal (`/guide` ranks everybody) and three controls. **Feed the flame** throws 1 Coal from your stocking into it, and each piece adds 5% (`demon.coal_points`); press it again for more. A menu of players sits above **Dedicate to someone**, which stays off until you choose a player: pressing it throws 1 Coal in too and posts in the channel that you dedicated it to that player (you cannot choose yourself or a bot). The panel shows a picture of a living room whose fireplace follows the flame (out, low, steady, roaring or full), stacked from the layers in `src/internal/adapter/flameart/art/` (the first ones were drawn by a program as placeholders: replace each file with your drawing, keeping its name); the local chat has no picture. The panel is edited in place and only you see it; only a dedication is posted, with the same picture. The flame goes from 0% to 100%, starts out, at 0% (`demon.start_level`), and loses 2% every hour (`demon.decay_points`, `demon.decay_interval`), so a full flame goes out after 50 hours without Coal. At 100% the flame cannot take more and you keep your Coal; at 0% it is out and Coal lights it again. The Coal is spent for good, and burning moves no aura and gives no bonus or penalty: it is a goal for the server and a ranking. The flame stops falling and cannot be fed when the event ends (`tree.event_end`). Each burning is kept in the player's history as `burn_coal`. The local chat has no buttons: `/fire festival` shows the flame, `/fire festival feed` burns 1 Coal and `/fire festival dedicate <player>` burns 1 Coal naming the player.

In the local chat, give yourself Coal first (`/open gift normal` can find some), then run `/fire festival feed`, `/fire festival dedicate friend` and `/fire festival`. In the Discord test server, open `/fire festival`, press **Feed the flame**, choose a player and press **Dedicate to someone**, and check that the private panel is edited in place, that only the dedication is posted in the channel (mentioning only the two players), that choosing yourself or a bot is refused, and that a refusal (no Coal, full flame) keeps the buttons. Restart the bot with the same database to check the level continues.

## Christmas spirit

When the event ends, a moderator (Manage Messages) runs `/spirit` to post the Christmas spirit of the server: every player's good deeds and bad deeds added up from their current aura, with the winning side. The same picture is shown for either side until one exists for bad deeds; the current one is a watermarked preview to be replaced.

## Event guide

`/guide` opens a private guide with a menu of topics: daily gifts and stocking, sending and opening gifts, gift drops, aura, snowballs, the snowman builder, the Grinch fight, the tree, the Advent calendar, and statistics. Its numbers come from the tuning in use; the wording is in `src/internal/adapter/gifttext/guide.go`, so update it when a player action or rule changes. In the local chat use `/guide` or `/guide <topic>`.

## Moderator guide

`/mod-guide` is the same kind of private guide for moderators. Discord shows it to members with Manage Messages or Administrator. It covers setup, moderator commands, every number the bot is using, what is saved, and what a restart loses. Its wording is in `src/internal/adapter/gifttext/mod_guide.go`. In the local chat use `/mod-guide <topic>`.

## Stats and leaderboards

Anyone can run `/stats` to open a private panel. It shows two drop-downs and, below them, the server stats, named **Milky Way Galaxy** (tree level, waterings, gifts and Coal sent, snowballs thrown, drops collected, and Grinch fights). In the second drop-down pick a leaderboard (Bad eggs, Good eggs, Throwers, Gifters, or Plant moms and dads) or **Milky Way Galaxy**, the last choice; the side of the panel changes colour with it. Each lists the top ten, with medals for the first three and a bar comparing each player with the first place. Bad and Good eggs add up deed points without one side lowering the other and without the aura's limit. A watering counts on the side the player was on when watering, and not at all from −3 to +3; waterings from before this version count as good deeds. In the local chat use `/stats server`, `/stats bad`, `good`, `throwers`, `gifters`, or `plants`.

## Open a gift

`/open gift <rarity>` spends one of your gifts for a surprise only you see; the optional `quantity` opens up to 50 at once and adds up what was found. A normal gift holds a Snowball, a Coal, a Yellow Snowball, or a Christmas quote; a rare one three Snowballs or an extra watering; an epic one a shield or two normal gifts. The shield blocks the Grinch's next hit by itself, and the extra watering lets one `/water` skip the wait. You keep at most one of each, shown in `/look in-your-stocking`. Opening does not change the aura.

## Player avatars

In Discord, a player's round avatar appears before their mention in the leaderboards, the Grinch fight, drop summaries, waterings, and snowball notices. Discord has no pictures inside text, so the bot makes one application emoji per player, in the background, and replaces it when their avatar changes. A player's first appearance can still be without it.

## Event history

For the scoreboards at the end of the event, the bot's database keeps every finished Grinch fight (`grinch_history`) and every inventory or aura change with its reason (`player_history`). Waterings stay counted in the tree and opened Advent doors in `advent_openings`. `/stats` is built from these records.

## Tuning the numbers

The balance numbers in [docs/activity-drops-numbers.md](docs/activity-drops-numbers.md) and [docs/grinch-fight-numbers.md](docs/grinch-fight-numbers.md) live in [tuning.yaml](tuning.yaml): drop odds and lifetimes, Gift Rain size and Coal chance, gift rarity odds, and every Grinch timer, HP milestone, damage value, and reward. The file holds the defaults with a comment per value. Without it the bot uses the same built-in numbers.

The random events end at `random_events.end` (the shipped file sets December 26, 2026 at 00:00 EST). From then on the Grinch does not appear by itself, no Random Active Drop or Gift Rain is created and no Christmas quote is posted. A fight already running finishes, a drop already open can still be collected, and a moderator can still call the Grinch by hand. Everything else keeps working. Without the key they never end, which is what the local test bot's own tuning file should do.

Point the bot at the file before starting it. Both the local chat and the Discord bot read it once at startup, so restart to apply a change.

```sh
MILKY_TUNING_CONFIG=tuning.yaml go run ./src/cmd/web
MILKY_TUNING_CONFIG=tuning.yaml go run ./src/cmd/discord
```

Keys you leave out keep their default. An unknown key, a bad unit, or a value outside its range stops the bot at startup and the message lists every problem with its key path. Durations are strings such as `90s` or `10m`, and boss HP and damage are percentages with up to two decimals.

In the local chat, copy `tuning.yaml`, set `drops.gift_rain.min_messages` and `max_messages` to `2`, `claims_to_end` to `2`, and `claim_cooldown` to `0s`, then start the chat with the copy. Send `/message hi` twice to start a Gift Rain and `/drop collect 1` twice. The second collection ends the drop. For the Grinch, set `grinch.registration.early_start_players` to `1` and `grinch.snowballs.boss_hp_after` to `90`. Run `/grinch summon` and `/grinch join`, then ten `/grinch hit 1`. The fight reaches the defense phase at 90 HP. In the Discord test server, start the bot with the same file and check that the announcement shows `0/1 to start early` and `reaches **90 HP**`.

Make an invalid change, such as `gifts.daily_rarity.epic: 10`, to check the startup error that names `gifts.daily_rarity`.

## Log file

The Discord bot writes its log to standard error and, when `MILKY_LOG_FILE` is set, also appends it to that file (owner-only permissions; a file above 10 MB is moved to `<file>.1` at startup). A failed response to Discord logs how old the interaction was, since Discord wants the first response within three seconds of its creation.

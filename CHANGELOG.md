# Changelog

What changed in the Milky Xmas bot, newest first. Times are EST unless noted.

## December 28, 2026

### Added

- **😈 The demon's flame.** One flame for the whole server, inspired by the Badalona demon (burned every May) and the Gävle Yule goat (the straw goat of Sweden). `/fire festival` opens a private panel with the flame and the top three burners (`/guide` ranks everybody). **Feed the flame** throws 1 Coal into it (5%), and a menu of players above **Dedicate to someone** throws 1 Coal and posts in the channel that you dedicated it to that player. The flame loses 2% every hour and goes out at 0%; it gives no bonus or penalty. The numbers are the `demon` section of `tuning.yaml`.

### Changed

- **The festival restarts with the flame out.** The flame goes to 0% once, when the bot starts with this version, and a flame nobody has fed starts at 0% instead of 50%. The ranking and the Coal already burned are kept.

### Fixed

- **The bot no longer runs out of memory when it starts.** The festival's pictures on top of the snowman's passed the 256 MB production allows, so the first release of the flame kept restarting. The snowman's pictures now take about a tenth of the memory, and the drawings are the same.

## December 26, 2026

### Removed

- **The random events are over.** From December 26 at 00:00 EST the Grinch no longer appears by itself, no new gift drops (Random Active Drop and Gift Rain) are created and no Christmas quotes are posted. A fight already running finishes, a drop already open can still be collected, and a moderator can still call the Grinch by hand. Everything else keeps working: Snowballs, sending gifts and Coal, opening gifts, the daily claim, the tree, the Advent calendar and the snowman. The time is `random_events.end` in `tuning.yaml`; without it the random events never end.

## December 22, 2026

### Added

- **🐄🐐🕊️🐔 Farm snowman pieces.** Fourteen new pieces drop from opened gifts, like the others. 🐄 Cow: Cow ears (hat), Cow nose, Cow mouth (chewing grass) and Cow udder (chest). 🐐 Goat: Goat horns (hat), Goat eyes and Goat beard (chest). 🕊️ Pigeon: Pigeon eyes, Pigeon beak and Pigeon branch (feet). 🐔 Furry hen: Furry hen crest (hat), Hen eyes, Hen beak and Hen wattles (mouth). The Reindeer legs already work as cow and goat legs, and the Bat wings as pigeon or hen wings. With them there are 48 pieces to find (was 34).

## December 21, 2026

### Changed

- **The tree dries faster.** It now loses 10% of its water every hour (was 3%), so it takes about five players watering every hour to keep it full. A full tree at 110% falls below 100% after one hour without water. The number is `tree.decay_percent` in `tuning.yaml`.

## December 14, 2026

### Added

- **Bunny and Hijab.** Six new snowman pieces drop from opened gifts: Bunny ears and the Hijab (hats), Bunny eyes, Bunny nose, Bunny mouth, and the Hijab scarf (chest, to go with the Hijab).

### Changed

- **Snowman price.** A snowman now costs 15 normal Snowballs, up from 5, to reward the players who stay active.

### Removed

- **`/give gift` is gone.** Moderators can no longer give gifts to a player. Gifts come only from the daily claim, drops, the Grinch fight and other players.

## December 9, 2026

### Added

- **⛄ Snowman builder.** `/snowman build` opens a private builder where you pick the eyes, nose, mouth, arms, buttons, ground and hat of your own snowman and see the picture change. The first snowman costs 15 normal Snowballs (Yellow ones do not count); changing it later is free. Your first snowman is announced in the channel; after a change you can show it again with a button.
- **Snowman builder, new layout.** The first time someone uses `/snowman build` (before they have built a snowman), Anna asks "Do you wanna build a snowman?" with **YES!** and **Go away, Anna!**. Sending her away shows "Okay, bye..." with an **I was kidding!** button; either way the builder opens. The builder shows the sky and a bare body in two pages: the head and face (hat, eyes, nose, mouth) with a **Body** button, then the body (arms, chest, feet) with a **Head** button. Each menu shows its current item with an emoji, and a 🔒 marks the items not found yet. It says "Open gifts for a chance to find a new item."
- **Faster picture.** The builder's picture is smaller (600×600) and is not sent again when only the page changes.
- **`/snowman view`** shows your snowman, or another player's, only to you.
- **Snowman pieces come from gifts.** A few plain pieces (coal eyes, carrot, stones, branches, coal buttons, snow) are free. The other pieces drop from gifts opened with `/open gift`, never the same piece twice: 10% of normal gifts, 30% of rare gifts and every epic gift. Pieces you have not found show a 🔒 in the builder. The chances are `snowman.drops` in `tuning.yaml`.
- **Exclusive hats.** The Angel horns are only for the Nice list and the Little horns only for the Naughty list. If the owner leaves the list the snowman is shown without it, and it comes back with the list.
- **Snowman price.** `snowman.price` in `tuning.yaml`.

## December 8, 2026

### Changed

- **🌟 The spirit grows stronger.** The Christmas spirit has gathered around the tree, and it now feels the heart of whoever waters it. Kind souls feel their kindness bloom with every drop, mischievous ones feel their mischief grow sharper, and those still finding their way just get cold, wet hands.
- **❄️ The Big Freeze.** A cold front has settled over the Milky Way Galaxy. Frost bites the needles, heavy snow weighs on the branches, and the Grinch has been seen sneaking out at night with a bucket. The fuller the tree, the faster it dries. Keep watering together!
- **Neutral daily claim, bad side.** The Coal chance now rises toward the Naughty list, from 50% at 0 to 90% at −24. The good side is unchanged.
- **Yellow Snowballs in Normal gifts.** `/open gift` of a Normal gift now holds a Snowball, a Coal, a Yellow Snowball, or a Christmas quote, 25% each.
- **Yellow Snowball warning.** Throwing one now tells the thrower that their bad deeds are increasing, or why the aura did not change.

### Added

- **Open several gifts at once.** `/open gift` takes an optional `quantity` from 1 to 50 and adds up what was found. Asking for more gifts than you have opens none.
- **Gift notices.** `/send gift` posts a public message that tags the recipient and says how many gifts or Coal arrived, never who sent them. Moderators choose the channel with `/setup channel` and `gifts: True`; until then nothing is posted.

## December 2, 2026, second update (live)

### Changed

- **Neutral daily claim.** From −24 to +24 aura, `/daily claim` gives one gift of the drawn rarity, or 1 Coal instead. The gift chance is 50% at aura 0 and grows by 2 points for each point away from 0, toward either list (98% at ±24). The Nice list keeps its 1 to 10 gifts plus its extra gift; the Naughty list keeps its gifts, its 🟡 and 1 Coal.
- **Watering and the aura.** Watering the tree gives +1 aura to everyone except the Naughty list. It used to count only from aura 0 up.
- **Advent calendar.** Missed doors can be opened until the event ends (January 4, 2027 at 20:00 EST), not only until December 24. In January the calendar is still the December one. Opened doors can be read again any time.
- **`/daily claim` reply** says "1 gift" instead of "1 gifts".

### Guide

- "Snowball war" is now **Snowball Fight** (also in `/stats`).
- The yellow snowball line says it comes from losing to the Grinch.
- Grinch rewards: "🎁 Gifts based on your final points".
- A **⚖️ Neutral** section explains the neutral daily claim; the Naughty list shows its daily Coal.

## December 2, 2026 (live)

### Added

- **🎁 in the Grinch fight gives real gifts.** Each 🎁 pick in the final attack draws 1 to 5 points and puts a gift in the stocking: 1–2 points a Normal gift, 3–4 a Rare gift, 5 an Epic gift. The points still count on the gift leaderboard.
- **Earlier fights paid out.** Once, on the first start of this version, every 3 points a player made in an earlier fight became a Rare gift and the rest Normal gifts. It does not repeat.

### Changed

- **The event runs on EST** (UTC−5). A new Advent door opens at midnight EST, the aura's daily limit starts over at midnight EST, and the tree's end is shown as January 4, 2027 at 20:00 EST (the same moment as before).
- The `/guide` topic about the aura is now called **Naughty and Nice List**.
- Discord commands are registered in one request, and idle connections are closed before Discord resets them.

## December 1, 2026 (event start)

### Added

- **`/elf-army`** (moderators): posts the "Join the elf army 🛷" button in a channel. Clicking it gives the `elfs` role.
- **Elf tags.** Gift drops and Grinch fights tag `@elfs` when they appear. Edits of the same message do not ping again.
- **Known issues** topic in `/mod-guide`: fight countdowns do not tick in the Discord phone app (a Discord limitation).
- **First production deploy** to The Milkyway, with daily database backups.

### Changed

- **Grinch fight on phones.** The picture and the buttons are two messages, so the GIF no longer reloads on every click.
- The fight's text area shows who died and who revived whom. A player fighting alone sees how long they have to revive.
- Revive gift buttons are colored by rarity: Normal grey, Rare green, Epic blurple.
- The 🧊 and ☃️ attack tiles shuffle after every hit.
- The long Christmas introduction is no longer posted on setup.
- Advent calendar, drops, quotes, and Grinch fight texts updated.

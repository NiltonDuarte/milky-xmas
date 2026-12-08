# Changelog

What changed in the Milky Xmas bot, newest first. Times are EST unless noted.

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

# The Grinch fight: full guide

For organizers and moderators. It describes the shipped numbers, which can be changed in `tuning.yaml`.

## How the Grinch shows up

- Every minute the bot may summon him on its own: 10% chance, only if someone chatted in the boss channel in the last 10 minutes, and at least 30 minutes after the previous fight.
- A moderator with **Manage Messages** can use `/grinch summon` at any time.
- Only one fight runs at a time.

## Getting started

- The announcement has a **🎅 Start** button. If nobody presses it within 1 minute, the fight is cancelled.
- The first press starts a 1-minute countdown. If 3 players press Start, the fight begins at once.
- There is no sign-up: anyone can click an attack button during the fight and is in from their first accepted click.

## The four phases

Phases 1, 3, and 4 take 8 hits per player, and at least 15. A hit takes the phase's HP divided by that number, so the damage depends on how many players are in the fight. A lone player needs 15 hits per phase instead of 8: it is a group activity. The last hit of a phase only counts what is left.

| Phase | Boss HP | What players do | Per click, 1 player / 3 players |
| --- | --- | --- | --- |
| 1. Snowballs | 100% → 75% | **☃️ Attack** | 1.67 / 1.05 HP |
| 2. Defense | 75% → 45% | Hide behind a **🎄** | 30 HP shared by the defenses needed |
| 3. Attack | 45% → 5% | **🧊** or **☃️** tiles | 🧊 3.2 / 2 HP, ☃️ 2.67 / 1.67 HP |
| 4. Final attack | 5% → 0% | **⚔️**, **🎁** or **❄️** | 0.34 / 0.21 HP (⚔️ only) |

**1. Snowballs.** Throw snowballs until the Grinch reaches 75% HP. There is a time limit: if it runs out, the Grinch wins.

**2. Defense.** The Grinch throws snowballs back. Eight tiles show 🎄 or ❄️ and reshuffle after every click.
- 🎄 is a safe defense. The group needs four per player who was in the fight when the phase began, at least 8 and at most 30.
- ❄️ means you were hit and lose 20% of your own HP (34% on the Nice list, the price of its extra damage, and 10% on the Naughty list).

**3. Attack.** Eight tiles, 🧊 hits 20% harder than ☃️. The board stays the same for the whole phase.

**4. Final attack.** A row of five buttons that changes after every click. The ❄️ also moves.
- ⚔️ damages the Grinch and earns 2 points (kept for later use).
- 🎁 puts a gift in your stocking, with no damage: Normal, Rare or Epic.
- ❄️ gives you 1 Snowball in your inventory, with no damage.

## Losing HP and coming back

- Every attack on the Grinch has a 10% chance of a counterattack, which costs the same HP as a ❄️ in the defense.
- A shield from an Epic gift blocks the next hit.
- At 0 HP you are down. Spend one of your own gifts to get back up: Normal 25% HP, Rare 50%, Epic 100%. A standing player's gift raises whoever fell first.
- If everyone is down, the Grinch wins after 20 seconds.

## Timers

- Phase 1 has its own limit: 2 minutes.
- When the Grinch reaches 75% HP, a second clock starts for phases 2 to 4: 3 minutes.

## How it ends

| Result | When | Rewards |
| --- | --- | --- |
| Victory | The Grinch reaches 0% HP | Keep the Snowballs picked with ❄️ |
| Escape | A timer runs out | Each player gets 1 Coal (none on the Naughty list) and Yellow Snowballs equal to the group size |
| Defeat | Every player is at 0 HP and nobody gets back up in 20 seconds | Same as an escape |
| Cancelled | Nobody pressed Start | Nothing |

## The fight message

One message updates during the fight: the Grinch image, his HP, a box with what he says and what players did, the buttons, and a card with HP and damage for the 8 strongest players. At the end it shows the damage, gift, and Snowball leaderboards (top 10, only players who scored).

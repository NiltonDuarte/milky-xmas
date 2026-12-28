# Design

## The flame

`core.Flame` is like `core.Tree`: a level and a `Since` time, read through `At(rules, now)`, which applies whole hours since `Since`.

```
level after n intervals = max(0, level - n * decay_points)
```

The loss is fixed, not a share of the level, so the flame goes out in a predictable time. The default is 2 points per hour: a full flame lasts 50 hours and takes about 10 Coal a day to hold. `Since` advances by whole intervals. A flame at 0% restarts `Since` at `now`, as the tree does. A flame nobody has touched starts at `demon.start_level` (default 50), so the first players find it lit. The flame ends with the tree (`tree.event_end`).

`Burn(rules, now, member, quantity)` returns the next flame and how many pieces were used. A quantity below 1 is `ErrBurnQuantity`, and the event being over is `ErrFlameEventOver`. It uses at most the pieces that fit: `ceil((100 - level) / coal_points)`. At 100% it returns `ErrFlameFull` and uses none. The level never goes over 100%, so the last piece may be worth less than 5 points. The player keeps the Coal that did not fit. The Coal each player has burned is kept in the flame, for the ranking.

## The command

`/fire festival` is the only command. The first plan was `/burn coal [quantity]` and `/burn view`; the developer replaced them on 2026-12-26 with one command that gives access to the festival, and `demon.max_burn` went away with the quantity. The player burns 1 Coal at a time by pressing a button.

The use case in `app` is unchanged: it loads the flame, asks the core how many pieces fit, takes that many Coal from the player (a compare-and-save of their stocking, history reason `burn_coal`), and saves the flame with its revision. If the flame is not saved, the Coal is given back; if somebody else saved first, it tries again on the new flame. So Coal is never spent without the flame taking it. A player with no Coal is refused and nothing changes. No aura moves.

## The panel

`/fire festival` defers privately first, then shows one private box: the picture (see below), the flame text and three components, top to bottom:

1. **Feed the flame** (`fire:feed:<chosen>`), a button.
2. A menu of players (`fire:pick`), a user select with the chosen player as its default.
3. **Dedicate to someone** (`fire:dedicate:<chosen>`), a button that is off while nobody is chosen.

`<chosen>` is the chosen player's ID, or `0` for nobody. The choice travels in the button IDs, like the snowman builder's draft, so a restart does not lose it and nothing is stored. A Discord menu cannot be read when a button is pressed, which is why choosing a player edits the panel: it sets the menu's default and turns the Dedicate button on with the ID of that player.

Every component acknowledges with a message update first, then works, then edits the same private message (never a new one), including every failure: a refusal shows its reason at the top of the panel and keeps the buttons, except when the event is over, where the panel shows the final state without buttons. An ID the bot does not know, from before a restart, is answered with "out of date, run /fire festival again".

- **Feed the flame** burns 1 Coal and shows "You threw 1 Coal into the flame! +5%" over the new flame.
- **Choosing a player** burns nothing. The bot refuses the burner, a bot and anybody not in the server with a private note, and the choice is not kept.
- **Dedicate to someone** burns 1 Coal like Feed, then posts a new message in the channel: `<@burner> threw 1 Coal into the demon's flame and dedicated it to <@chosen>` with the flame (and the picture), mentioning only the two. The private panel says it was dedicated and keeps the buttons. If the post fails, the Coal is already burned, so the panel says so instead of hiding it.

Feeding is private and only a dedication is public, the same trade-off `/water` makes the other way round: the player decides when to show it. Pressing a button twice burns two pieces: each press is a real action.

The local chat has no buttons: `/fire festival` shows the text, `/fire festival feed` burns 1 Coal and `/fire festival dedicate <player>` burns 1 Coal naming the player, with the reply only for the player.

## The text

No picture yet. The reply is a flame bar of ten squares (🟧 for a started tenth, ⬜ for the rest), the percentage, a line that says the flame is out, low (under 25%), steady, roaring (from 75%) or at full strength, and the three players who burned the most Coal. The text names the numbers from the tuning. A picture can replace the bar later without changing the rules.

```
## 😈 The Demon's Flame
🟧🟧🟧🟧🟧⬜⬜⬜⬜⬜  **50%** 🔥
🔥 The flame is steady.
-# The flame loses 2% every hour, and each piece of Coal adds 5%. Use /fire festival feed to keep it burning.
**Top burners**
🥇 <@id> · 12 Coal
```

## The picture (placeholders drawn by a program; the developer replaces them)

The festival panel gets a picture in Discord, drawn like the snowman: transparent 1000×1000 PNG layers stacked in the `flameart` adapter (like `snowmanart`), embedded in the binary and drawn once per stage. The local chat keeps the text and the bar. The five stages are `core.FlameStageAt(level)`, shared with the text's mood line. The first layers were drawn by a program (thick black outlines, flat colours) so the picture can be tried in Discord; each file is replaced by the developer's drawing with the same name. The picture is a scene, not the monkey alone: a living room with a fireplace and a sofa. The state is the same as the text's `flameMood`: out (0%), low (under 25%), steady (25% to 74%), roaring (75% to 99%) and full (100%).

| State | What the picture shows |
| --- | --- |
| Out | The room, a cold fireplace (ashes, a thin wisp of smoke) and the empty sofa. The fireplace is inspired by the one in the Foodie Beauty video (see "The fireplace" below). |
| Low | The fireplace is lit with a small fire. The Yule goat appears as a decoration on the sofa. |
| Steady | A medium fire, Christmas decorations on the mantel, and tiny red devil horns on the Yule goat. |
| Roaring | A big fire. The demon monkey, a red monkey with devil horns inspired by a mural in Badalona, wears a Santa hat and carries a sack full of Coal, and sets the Yule goat on fire. |
| Full | Flames pour out of the fireplace, sparks everywhere, the Yule goat is all on fire and the monkey dances, super happy. |

The guide for the artist is in `art-guide/`: `flame-guide-layout.png` (the 1000×1000 canvas with the grid, the fireplace, the sofa, the two goat slots, the decoration and monkey areas) and `flame-guide-states.png` (the five states and a suggested list of layers). The layers, back to front: `room`, `decor`, `goat-sofa`, `goat-horns`, the fire in four sizes (`fire-low`, `fire-steady`, `fire-roaring`, `fire-full`), `screen` (the iron screen, drawn over the fire so the fire burns behind it), `goat-burn-1`, `goat-burn-2`, `monkey-light`, `monkey-dance` and `sparks`. Each stage uses some of them (the list is `stageLayers` in `flameart.go`). Layer files are in `src/internal/adapter/flameart/art/`. `screen` was added after the guide images were drawn.

### The fireplace

The developer sent three frames of the Foodie Beauty video (2026-12-22) as the reference for the room. The drawing is an illustration inspired by it, not a copy of the photos, and the photos are not kept in the repository. What to take from them:

- A stone fireplace (travertine, in warm beige bands) whose hood tapers up into the chimney, with a wide stone mantel.
- On the mantel: small carved stone ornaments (capitals, one with grapes), a few books and a lantern. In the Christmas states the decorations join them.
- A black wrought-iron scroll screen with rosettes across the opening. When the fire is out the opening is dark with soot above it, and the screen stands in front of the ashes.
- A wall of mosaic tile in beige and grey squares, with a pale painted wall and a tiled lower band to the right.
- A sofa in gold and brown brocade with large rolled cushions, and a low wooden cabinet next to the fireplace (optional).
- Lit: a warm golden light on the room, an orange fire on logs, and pink embers.

Choices made while planning. The developer confirmed on 2026-12-22 that the goat burns on the rug and that the monkey appears only in the roaring and full states; the other choices are defaults:

- The Yule goat moves to the rug (slot B) when the monkey sets it on fire, so the sofa does not burn. It could also burn on the sofa, which needs no second slot.
- The monkey is only in the roaring and full states. The mural is another artist's work, so the monkey is a new drawing inspired by it (red body, yellow face and chest, devil horns, a gold earring, heavy-lidded eyes and a wide grin), not a copy.
- The picture shows the flame level when the reply is built. A shared or dedicated post uses the same picture it was built with, so the post and the private result match.
- The picture is a PNG (no photographic sky; 55 to 155 KB per stage). It is sent again with each edit of the panel. If that is slow, the edit can point at the picture already in the message when the stage did not change, as the builder does.
- The picture is Discord only. The handler keeps the order of the Discord rules: acknowledge first, then load the flame, then draw it.

## Decisions the developer made

- The flame is its own object, not a part of the tree.
- It has no gameplay effect; it is a shared goal and a ranking.
- The command is `/fire festival` (it was `/burn coal` and `/burn view` until 2026-12-26).
- The panel is private, with **Feed the flame**, a menu of players and **Dedicate to someone**; only a dedication is posted in the channel.
- One Coal is 5%, a button burns 1 Coal, and there is no daily limit.
- The idea comes from the Badalona demon (burned every May) and the Gävle Yule goat (Sweden). Wording agreed on 2026-12-22: "inspired by the Badalona demon and the Gävle Yule goat". The demon is not a Christmas tradition and the goat is burned unofficially, so the texts do not say "burned at Christmas".

## Open choices (defaults chosen, tunable)

- A loss of 2 points an hour and a start of 0% (50% until 2026-12-28, when the developer restarted the festival with the flame out). Both are in `tuning.yaml`.
- Burning does not move the aura. Sending Coal to a player already does, so burning it for the demon is neutral on purpose: it is a use for Coal that does not make anyone naughtier.
- **Dedicate to someone** only names the player and pings them; it gives them nothing.
- No stats leaderboard for burners yet; only the top three in `/fire festival` and everybody in the demon topic of `/guide`.

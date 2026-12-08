# Design

## Which deed

`core.AuraRules` gains `WaterNeutral` (default 3) and a pure rule:

```
WaterDeed(aura) = Good  if aura >= +WaterNeutral+1
                = Bad   if aura <= -WaterNeutral-1
                = None  otherwise
```

The deed uses the aura loaded when the watering is made, the same aura that already sets the water power, so one watering cannot be judged by two different auras. `app.Tree` moves the aura by `+WaterAura` for Good and `−WaterAura` for Bad, through the existing `Aura.Move` and `LimitDaily`, and saves with `ReasonWater` as today. None saves nothing. `Watering.GoodDeeds` becomes a signed `Deeds`: positive for good, negative for bad, 0 when the aura did not move (middle zone, end of the scale, or daily limit).

The developer chose a middle zone from −3 to +3, both included: at −3 or +3 a watering gives no deed points.

## Counting for the leaderboards

`core.Tree` counts each player's waterings in `Waters`. It gains `BadWaters` and `NeutralWaters`, filled from this change on; `Tree.Water` takes the deed and adds to the matching map. Statistics then use:

- good watering deeds = `Waters − BadWaters − NeutralWaters`, times `WaterAura`
- bad watering deeds = `BadWaters`, times `WaterAura`

Old trees have neither map, so every earlier watering keeps counting as good, as the leaderboards show it today. Like the rest of Good and Bad eggs, these counts ignore the aura's limits: a watering at −50 still counts as a bad deed. Plant moms and dads keeps counting `Waters`.

The deed is known before the tree is saved, because the watering already loads the player for the water power, so the use case passes it to `Tree.Water` and keeps a single tree write.

## Tuning

`aura.water_neutral` is a whole number from 0 to 49. 49 would leave only ±50 with a deed; 50 or more would make every watering deed-less, which `water_aura: 0` already does. Anything else stops the bot with a message naming the setting and the range.

## Texts

- Reply: `😇 Good deeds +1` or `😈 Bad deeds +1`, only when the aura moved.
- `/guide` aura topic: "Up: sending gifts, watering the tree at +4 or more" and "Down: sending Coal, throwing a 🟡 yellow snowball, watering the tree at −4 or less", with the footnote "-# From −3 to +3, watering does not move your aura."
- `/guide` tree topic: "It also moves your aura 1 point further toward your side, from +4 or −4."
- `/mod-guide`, README, and `tuning.yaml` match, using the tuning values.
- `CHANGELOG.md` and the updates topic tell it in the story, without numbers; the guides have the numbers. Changelog: "🌟 **The spirit grows stronger.** The Christmas spirit has gathered around the tree, and it now feels the heart of whoever waters it. Kind souls feel their kindness bloom with every drop, mischievous ones feel their mischief grow sharper, and those still finding their way just get cold, wet hands." Updates topic: "🌟 **The spirit grows stronger:** the tree now feels the heart of whoever waters it. Kindness blooms, mischief sharpens, and the undecided just get wet hands."

## Alternatives

- **Sign of the aura** (−1 below 0, +1 from 0): a player at −1 would sink just by watering. The middle zone keeps watering from deciding a side.
- **Lists only:** a zone of ±24 would leave most players without deeds from watering.

# End the random events

## Why

On 2026-12-26 the developer decided that the random parts of the event are over: no more Grinch fights, no more gift drops and no more Christmas quotes. Players keep throwing Snowballs, sending gifts and Coal, and opening gifts. Nothing in the tuning can turn the drops off alone: they follow the channel's `Commands` flag, which also lets the slash commands work, and the quotes and the boss are per-channel toggles a moderator has to set by hand.

## What Changes

- A new `random_events.end` in `tuning.yaml`, a date and time. From then on the bot starts no Grinch fight by itself, creates no Random Active Drop or Gift Rain, and posts no Christmas quote. Without the key the random events never end.
- The shipped file sets it to 2026-12-26 at 00:00 EST (05:00 UTC).
- A fight already running finishes, and drops already open can still be collected until they expire.
- A moderator can still start a fight by hand.
- Everything else is unchanged: Snowballs, sending gifts and Coal, opening gifts, the daily claim, the tree, the Advent calendar and the snowman. Which of those should stop too is the developer's call and is not part of this change.
- The updates topic of the guide says the Grinch, the drops and the quotes are over.

## Capabilities

### New Capabilities

- `random-events-end`: the time after which the random events stop.

### Modified Capabilities

None.

## Impact

A field on the Grinch, drop and quote rules, set from the tuning file; the spawn rule, `ActivityDrops.Observe` and the quote rules check it. The default is zero, so tests and the test bot behave as before. Deploying restarts the bot, so open drops are lost: there should be none by then.

## Decision

One date for all three, `random_events.end` (an RFC 3339 time, like `tree.event_end`), copied by the tuning loader into `GrinchRules`, `DropTuning` and `QuoteRules`. The rules stay pure: each takes `now` and compares it with its own copy through `core.RandomEventsOpen(end, now)`, which is true for a zero `end`.

- **Grinch:** `CanSpawn` refuses an automatic spawn at or after the end. A manual spawn (the moderator's command) still works, so a moderator can run a fight for fun. A running fight is not touched.
- **Drops:** `ActivityDrops.Observe` returns nothing at or after the end and does not count the message. Drops already open keep their own expiry and claims.
- **Quotes:** `QuoteRules.Observe` reports nothing due at or after the end.

The default is "never", not the real date, because a default in the past would turn the drops off in every test that uses the real clock. The shipped `tuning.yaml` sets the date, so `TestShippedFileEqualsTheDefaults` now compares everything but this one key and checks the key itself.

## Why not a flag or the channel toggles

A date reads like `tree.event_end`, needs no second change to turn on, and cannot be forgotten on. The channel toggles (`/setup channel boss: false quotes: false`) work at once without a deploy, but they cannot stop the drops without also disabling commands, so they are only a stopgap until the deploy.

## Not decided here

The tree, the Advent calendar, the snowman builder, the daily claim and the flame keep running. The developer said only the Snowballs, sending gifts and Coal, and opening gifts continue; the others were left on until the developer says to stop them.

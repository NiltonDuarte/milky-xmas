# Design

## Loss per interval

`Tree.At` applies the intervals one by one, because each loss depends on the level at that moment:

```
loss(level) = 0                                  if level is 0
            = max(1, level * decay_percent / 100) otherwise (integer division, so rounded down)
```

It keeps the existing rules: `Since` advances by whole intervals, a watering does not move it, and a tree that reaches 0% restarts `Since` at `now`, so it owes nothing for the time it was dry. The loop stops early at 0%. A tree read after a long gap runs at most one loop step per hour since the last read, which is under a thousand for the whole event.

With the default 3%:

| Level | Loss per hour |
| --- | --- |
| 100–110% | 3% |
| 67–99% | 2% |
| 1–66% | 1% |

At 66% the loss is 1.98%, rounded down to 1%. That is why the lower half behaves as today and the change only bites above 67%. That is intended: the tree is hard to keep full but does not die quickly.

## Tuning

`tree.decay_percent` is an integer from 0 to 100; anything else stops the bot with a message naming the setting and the range, like the other tree settings. 0 gives the old fixed 1% per interval, which is a rollback without a code change. A missing value uses the default 10. It was 3 until December 21, when the tree turned out to stay full with a few players watering; the scenarios use 3% for their numbers, and the tests fix `decay_percent: 3` for them.

## Texts

The loss is no longer one number, so the texts say "loses 3% of its water every hour (at least 1%)" and use the tuning value. With `decay_percent: 0` they say "loses 1% every hour" as today.

The changelog and the updates topic tell only the story; the exact numbers are in the guides.

`CHANGELOG.md`, under the release date:

> ### Changed
>
> - **❄️ The Big Freeze.** A cold front has settled over the Milky Way Galaxy. Frost bites the needles, heavy snow weighs on the branches, and the Grinch has been seen sneaking out at night with a bucket. The fuller the tree, the faster it dries. Keep watering together!

Updates topic, one line in the date's entry:

> ❄️ **The Big Freeze:** frost, heavy snow and a sneaky Grinch with a bucket. The fuller the tree, the faster it dries. Water it together!

## Alternatives

- **10% per hour** (first idea): at today's activity the tree would settle around 12% and need about 109 waterings a day to stay full.
- **A fixed 2% per hour:** harder at every level, including a nearly dry tree, which would make a dead tree hard to bring back.
- **Rounding to the nearest:** 3% of 50 would round to 2, making the middle harsher; the developer chose rounding down.

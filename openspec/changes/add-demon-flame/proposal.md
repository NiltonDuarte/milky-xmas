# Add the demon's flame

## Why

Coal has few uses: it is sent to other players, it moves the aura toward bad, and it is a prize in Gift Rain and in a lost Grinch fight. The developer wants a shared goal for it. The idea comes from the Badalona demon (burned every May, at the Festes de Maig) and the Gävle Yule goat (the straw goat of Sweden, built every Advent and burned, mostly by vandals, almost every year): a demon keeps a flame alive for the whole server, and players throw their Coal into it, the same way they water the tree.

## What Changes

- A new shared **flame**, one per server, from 0% to 100%. It loses a fixed number of points every hour and goes out at 0%.
- **`/fire festival`** opens a private panel with the flame, a **Feed the flame** button that spends 1 Coal (5% of the flame), a menu to choose a player and, below it, a **Dedicate to someone** button that burns 1 Coal and posts in the channel naming the chosen player. It also shows the top three burners, and the demon topic of `/guide` ranks everybody. (The first plan was `/burn coal` and `/burn view`.)
- Feeding the flame is private and updates the panel in place; only a dedication is posted in the channel.
- The flame has **no gameplay effect**: no bonus while it burns and no penalty when it goes out. It is a shared goal and a ranking of burners.
- Both interfaces get the command; the buttons and the menu are Discord only (the local chat has `feed` and `dedicate` words instead). The numbers are a new `demon` section in `tuning.yaml`. The flame stops falling when the event ends, like the tree.
- The guide, the moderator guide, the help, the README, the CHANGELOG and the updates topic describe it.

## Capabilities

### New Capabilities

- `demon-flame`: the shared flame, burning Coal in it, and viewing it.

### Modified Capabilities

None.

## Impact

Adds a `Flame` rule in `core` (like `Tree`), a `DemonFlame` use case in `app`, a flame store in `giftstore` (SQLite, with the per-player Coal totals), the `/fire festival` command in the Discord and web adapters, `gifttext` texts, and tuning. Burning records a `burn_coal` reason in `player_history`, so the Coal spent is traceable. It does not change the aura or any leaderboard.

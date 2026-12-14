# Remove /give gift

## Why

A moderator used `/give gift` by mistake and handed more than 1,400 gifts to one player in minutes. The command has no per-use limit and does not record who used it, so a slip cannot be traced or contained. The developer decided to remove it.

## What Changes

- **BREAKING** `/give gift` is removed from Discord and from the local chat, and from the help, the moderator guide, the README and the website.
- The gifts it gave are taken back from the players with a one-off SQL script run by the developer on the production database (`/home/krncx/milky-fix/`). The `mod_gift` history rows stay as a record.

## Capabilities

### New Capabilities

- `gift-sources`: which things put gifts in a player's stocking.

### Modified Capabilities

None. The old requirement lives in `add-mod-give-gift-and-reply-formats`, an unarchived change; it is superseded by this one.

## Impact

Removes the `GiveGift` use case, `GrantGift` rule, the Discord command and handler, the local chat command and their tests. Discord removes the command on the next start, because the commands are re-registered each time.

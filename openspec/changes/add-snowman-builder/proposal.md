# Snowman builder

## Why

Players collect Snowballs but can only throw them. Building a snowman gives them something of their own to show.

## What Changes

- `/snowman build` lets a player choose eyes, nose, mouth, arms, buttons, ground and hat, with a picture that follows each choice.
- Building costs Snowballs once. The player has one snowman and can change it for free afterwards.
- A new snowman is posted in the channel.
- The first time a player builds (while they have no snowman), a box with an animated picture asks "Do you wanna build a snowman?" with two buttons; sending Anna away changes the picture and the button, and both lead to the builder.
- The builder shows the sky and a bare body in two pages: the head and face (hat, eyes, nose, mouth), then the body (arms, chest, feet), reached by a button. Each menu shows its item with an emoji, a lock marks the ones not found yet, and a note says to open gifts.
- The builder's picture is small and is not sent again when only the page changes, so it shows quickly.
- `/snowman view` shows your own snowman or another player's.
- The pieces drop from the gifts a player opens: a chance for each normal and rare gift, always from an epic gift, never twice. A few plain items are free, and a new snowman starts bare.
- Some items are only for the Nice list (angel horns) or the Naughty list (little horns).

## Capabilities

### New Capabilities

- `snowman-builder`: building, changing and viewing a snowman.

### Modified Capabilities

None.

## Impact

New rules and use case, a snowman table, commands in both adapters, picture layers drawn by the developer, tuning, guides and docs.

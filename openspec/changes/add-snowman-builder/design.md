# Design

## Decided with the developer

- One snowman per player, editable.
- `/snowman view` for your own or another player's.
- Exclusive items for the Nice and Naughty lists.
- The developer draws the pictures.

## Chosen, awaiting the developer's confirmation

- The price is 15 normal Snowballs (it was 5; raised on 2026-12-14 so players stay active), `snowman.price` in `tuning.yaml`. Yellow Snowballs do not count. On 2026-12-13 only 7 of the 35 players had 15 or more, so most have to earn more Snowballs to build.
- An exclusive item shows only while its owner is on that list. Off the list, the snowman shows no hat, and the choice comes back when they return, even if they changed other parts meanwhile.
- The first snowman is posted in the channel where it was built. Changes are private, with a button to show the snowman again.
- `/snowman view` answers privately.

## Parts and options

Each option's ID is what is saved, so it never changes. Eyes: coal, lashes, evil, scout, fairy, bunny, goat, pigeon, hen. Nose: carrot, reindeer, bat, fairy, bunny, cow, pigeon (pigeon beak), hen (hen beak). Mouth: stones, smile, fangs, straight, lips (red lips), bunny, cow (chewing grass), hen (wattles). Arms: branches, hooves (reindeer legs), wings (bat wings), hands (scout hands, drawn in front of the body), fairy (fairy wings). Buttons: coal, fur (deer fur), abs (burning abs), neckerchief, corset, hijab (the neck piece, "Hijab scarf"; the head piece is a hat), goat (goat beard), cow (cow udder). Ground: snow, grass, coal (burning coal), boots (scout boots), elf (elf boots), pigeon (pigeon branch, with the bird's feet). Hat: none, santa, antlers, devil (devil horns), scout (scout hat), fairy (fairy antlers), bunny (bunny ears), hijab (the head piece), cow (cow ears and horns), goat (goat horns), hen (furry hen crest), angel (angel horns, Nice), horns (little horns, Naughty). Every part also has "none" as its first option, and a new snowman is all "none": the sky and the bare body. The devil horns are for everyone. Eye colour is not a choice yet: the drawn eyes are dark.

## Finding items

Leaving a part bare, the six plain options (coal eyes, carrot, stones, branches, coal buttons, snow) and the options of one list (angel horns, little horns) are free to use; the other 48 items are found (34 until the farm pieces of 2026-12-22: a cow, a goat, a pigeon and a furry hen, 14 in all). Each opened gift rolls a percentage against its rarity's chance (`snowman.drops`: normal 10, rare 30, epic 100) and, on a hit, holds one item chosen at random among those the player has not found, so nothing repeats and nothing drops once all are found. The items are saved in the same transaction as the opened gifts (`snowman_items`), so an opening and its items stand or fall together. For testing, `snowman.unlock_all` in the tuning lets every player use every item; openings still record what they find. It is false in the shipped file, and the test bot reads its own tuning file. The builder shows an unfound item with a 🔒 and refuses it with the reason, as it does for another list's hat. No snowman exists in production yet, so nothing is granted by code; on the test server the items the saved snowmen wear were added by hand.

## Draft in the component IDs

One character per part, the position of the option in its list (0 is "none"): 0-9, then a-z, so a part may have up to 25 options, which is what a Discord menu holds. The first ten positions are the same digits as before, so a builder opened earlier keeps working. Every menu and button carries it. Earlier builders used other IDs (`snowman:opt:`, `snowman:save:<draft>`) whose digits meant something else, so one opened before the change is answered as out of date.

The builder has two pages. The first is the head and face: one single-choice menu each for the hat, eyes, nose and mouth, and a "Body" button below them. The second is the body: one menu each for the arms, chest (the buttons part) and feet (the ground part), and a "Head" button to go back. Both pages have the Build or Save button. Every part's list starts with "none" (No hat, No eyes, ..., Bare chest, Bare feet), the current choice is the menu's default, so a closed menu shows its item with the item's emoji. An item not found yet, or kept for the other list, has "🔒 " before its name. Menu, page and build IDs are `snowman:pick:<part>:<draft>`, `snowman:page:<page>:<draft>` and `snowman:build:<page>:<draft>`, with the page `face` or `body`.

Speed. The edit after a choice is dominated by uploading the picture, so the builder draws a 600×600 preview (about 85 KB at quality 80, against about 310 KB for the 1000×1000 picture); the saved, shown and announced pictures keep the full size. When only the page changes, or a choice is refused, the edit points at the picture already in the message and uploads nothing. The pictures are decoded when the bot starts.

The text under the menus says what saving costs and "Open gifts for a chance to find a new item."

## Introduction

A player who has no saved snowman first sees a box with an animated picture (498×280, Anna asking) and two buttons below it, "YES!" and "Go away, Anna!". "Go away" replaces the picture with Anna leaving and the buttons with "I was kidding!". "YES!" and "I was kidding!" both open the builder. The pictures are embedded in the binary and uploaded with the message. The steps travel in the button IDs (`snowman:intro:yes`, `away`, `kidding`), so nothing is stored: the introduction shows again on every `/snowman build` until a snowman is built. The local chat has no introduction.

## Pictures

Each part option is a transparent PNG of 800×1000 (the sky behind them is 1000×1000, so the picture is square), already in its place over `art/molde-boneco.png`. The bot stacks them: arms, body, ground, buttons, mouth, eyes, nose, hat. The art is in `src/internal/adapter/snowmanart/art/`, embedded in the binary.

## Discord

The builder is one Components V2 box with the picture, a text and a menu for each of the four places, the button, and the price text. The choices travel in the component IDs, so a restart does not lose a draft. Every handler acknowledges before any work.

## Boundaries

The choices, price and list rules are in the core. The use case loads the player, charges and saves in one transaction. Each adapter renders the picture or text.

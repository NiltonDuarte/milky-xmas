# Aura scale

## Purpose

Show where each player stands between bad deeds and good deeds on one scale.

## ADDED Requirements

### Requirement: One aura from -50 to +50

Each player SHALL have one aura between -50 and +50, starting at 0. Good actions SHALL raise it and bad actions SHALL lower it, without leaving the scale.

#### Scenario: Send gifts

- **GIVEN** a neutral player with two rare gifts
- **WHEN** they send both
- **THEN** their aura is +20 and the recipient's aura does not change

#### Scenario: Send Coal or a yellow snowball

- **GIVEN** a player with an aura of +5
- **WHEN** they send three Coal
- **THEN** their aura is -10

#### Scenario: Limit of the scale

- **GIVEN** a player with an aura of +45
- **WHEN** they send an epic gift
- **THEN** the gift is sent and the aura is +50

#### Scenario: Upgrade

- **GIVEN** a player with Bad and Good percentages from before
- **WHEN** the upgraded bot opens the database
- **THEN** their aura is 0 and their items are unchanged

### Requirement: Aura check shows the scale

`/naughty or-nice-list` SHALL show the scale from bad to good as a line with a marker that stays on its middle, and a 👆🏻 under the player's position. A number SHALL appear before 😈 and after 😇: the player's value on their side and 0 on the other. The limits -50 and +50 SHALL NOT be shown. In Discord, replies that have an image (`/naughty or-nice-list`, `/look in-your-stocking`, and the Advent calendar) SHALL show the image, the text, and any buttons together in one box.

#### Scenario: Bad side

- **GIVEN** a player with an aura of -15
- **WHEN** they run `/naughty or-nice-list`
- **THEN** the marker stays in the middle, the 👆🏻 is under the bad side, `-15` before 😈, and `0` after 😇

### Requirement: Drop bonus from +25

A player with an aura at or above the configured threshold, +25 by default, SHALL use the boosted rarity odds on a Random Active Drop.

#### Scenario: Below the threshold

- **GIVEN** a player with an aura of +24 or any negative aura
- **WHEN** they collect from a Random Active Drop
- **THEN** the normal odds apply

### Requirement: Send gift messages

`/send gift` SHALL name the quantity, item, and recipient without percentages.

#### Scenario: Gifts

- **GIVEN** a sender with two rare gifts
- **WHEN** they send both to Bob
- **THEN** they see `Sent 2 🎁 rare gifts to Bob. Your 😇 good deeds are going up.`

#### Scenario: Coal

- **GIVEN** a sender with two Coal
- **WHEN** they send both to Bob
- **THEN** they see `Sent 2 🌑 Coal to Bob. Your 😈 bad deeds are increasing. Beware!`

These apply to both interfaces. The aura image and its box are Discord only.

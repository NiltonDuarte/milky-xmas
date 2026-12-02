## ADDED Requirements

### Requirement: A 🎁 pick gives a gift by its points

An accepted 🎁 pick in the final attack SHALL draw its points and add one gift to the player's stocking in the same save as the pick: Normal for 1 or 2 points, Rare for 3 or 4, Epic for 5. It SHALL be recorded in the player's history. A refused or repeated click SHALL give nothing.

#### Scenario: A player picks 🎁

- **GIVEN** a player in the final attack
- **WHEN** they pick a 🎁 tile and draw 3 points
- **THEN** the reply says they got a Rare gift for their stocking
- **AND** `/look in-your-stocking` shows one more Rare gift

#### Scenario: A stale click

- **GIVEN** the final row changed after a 🎁 pick
- **WHEN** the same click arrives again
- **THEN** no gift is added

### Requirement: Old fights are paid once

When the bot starts, the finished fights of its server that kept 🎁 picks only as points SHALL be paid once: every 3 points of a player in a fight give a Rare gift and the rest Normal gifts. Fights that already paid gifts, and fights of other servers, SHALL not be paid. Later starts SHALL pay nothing.

#### Scenario: The first start after the update

- **GIVEN** an old fight where a player made 7 gift points
- **WHEN** the bot starts
- **THEN** the player gets 2 Rare gifts and 1 Normal gift
- **AND** the next start gives nothing more

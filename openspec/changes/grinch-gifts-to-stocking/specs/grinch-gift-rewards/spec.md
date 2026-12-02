## ADDED Requirements

### Requirement: A 🎁 pick gives a Normal gift

An accepted 🎁 pick in the final attack SHALL add the drawn number of Normal gifts, 1 by default, to the player's stocking in the same save as the pick, and record it in the player's history. A refused or repeated click SHALL give nothing.

#### Scenario: A player picks 🎁

- **GIVEN** a player in the final attack with 0 Normal gifts
- **WHEN** they pick a 🎁 tile
- **THEN** the reply says they got 1 Normal gift for their stocking
- **AND** `/look in-your-stocking` shows 1 Normal gift

#### Scenario: A stale click

- **GIVEN** the final row changed after a 🎁 pick
- **WHEN** the same click arrives again
- **THEN** no gift is added

## ADDED Requirements

### Requirement: The attack tiles shuffle after every hit

In the attack phase, every accepted attack that does not end the phase SHALL draw the eight tiles again, so that the 🧊 tiles are never on the same buttons as before. A refused click SHALL leave the tiles as they are.

#### Scenario: A player keeps clicking the same button

- **GIVEN** a Grinch in the attack phase
- **WHEN** a player attacks and then looks at the board
- **THEN** the 🧊 and ☃️ tiles are in different positions from before the hit

#### Scenario: A fallen player clicks

- **GIVEN** a player with no HP left in the attack phase
- **WHEN** they click a tile
- **THEN** they are refused and the tiles stay

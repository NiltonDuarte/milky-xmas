## ADDED Requirements

### Requirement: Each door gives a toy

Opening an Advent door SHALL give the player one of 24 toys with the text "You received" and the toy's name. A player SHALL get each toy behind exactly one door. In Discord the private surprise SHALL include the toy's picture; the local chat shows the text only.

#### Scenario: Open a door

- **GIVEN** door 3 is available and holds the Furby for this player
- **WHEN** the player opens it
- **THEN** they privately receive "🎄 You received a Furby!" with the Furby picture

#### Scenario: Read an opened door again

- **GIVEN** door 3 is open
- **WHEN** the player clicks it again
- **THEN** they receive the same toy

#### Scenario: Storage failure

- **GIVEN** the opening cannot be saved
- **WHEN** the player clicks a door
- **THEN** they are told privately and no toy is shown

## ADDED Requirements

### Requirement: Picture of the opened doors

The Discord Advent calendar SHALL show the picture with days 1 to N ticked, where N is the highest door the player opened this year, and the picture without ticks when none is open. A missed door below N shows as ticked and stays openable. The local chat has no picture.

#### Scenario: First view

- **GIVEN** a player who opened no door
- **WHEN** they run `/advent calendar`
- **THEN** the picture has no ticks

#### Scenario: Open a door

- **GIVEN** a player who opened door 1
- **WHEN** they click door 2
- **THEN** the same message now shows the picture with days 1 and 2 ticked

#### Scenario: Open a missed door or read one again

- **GIVEN** a player whose highest opened door is 3
- **WHEN** they click door 1
- **THEN** the picture still has days 1 to 3 ticked

#### Scenario: Storage failure

- **GIVEN** the opening cannot be saved
- **WHEN** the player clicks a door
- **THEN** the picture stays as it was

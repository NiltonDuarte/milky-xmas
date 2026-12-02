## ADDED Requirements

### Requirement: The event's days follow EST

Every calendar day of the event SHALL start at 00:00 EST (UTC-5, fixed all year): the Advent doors and the aura's daily limit. Times shown to players SHALL be worded in EST.

#### Scenario: The aura's limit starts over at midnight EST

- **GIVEN** a player whose aura already rose by the daily limit
- **WHEN** they move it up again at 04:00 UTC, which is 23:00 EST of the same day
- **THEN** the move is limited
- **AND** at 05:00 UTC, midnight EST, the same move counts again

#### Scenario: The tree's end is shown in EST

- **GIVEN** the default end of the event
- **WHEN** a player reads the tree topic of `/guide`
- **THEN** it says the tree can be watered until January 4, 2027 at 20:00 EST

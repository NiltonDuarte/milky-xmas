## ADDED Requirements

### Requirement: Doors follow Eastern Standard Time

Door N SHALL unlock at 00:00 EST (UTC-5, fixed all year) on December N and stay available until the end of December 24 EST. Before that it SHALL be locked, and after that expired unless the player opened it. The texts that name the time zone SHALL say EST.

#### Scenario: A door opens at midnight EST

- **GIVEN** it is 04:59 UTC on December 4
- **WHEN** a player looks at the calendar
- **THEN** door 4 is locked
- **AND** at 05:00 UTC door 4 is available

#### Scenario: The last day ends at midnight EST

- **GIVEN** it is 04:59 UTC on December 25
- **WHEN** a player looks at the calendar
- **THEN** a door they have not opened is still available
- **AND** at 05:00 UTC it is expired

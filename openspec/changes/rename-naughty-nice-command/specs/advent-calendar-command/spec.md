## ADDED Requirements

### Requirement: Advent calendar command

Both interfaces SHALL show the player's Advent calendar with `/advent calendar` and SHALL NOT offer `/advent view`.

#### Scenario: Open the calendar

- **GIVEN** a player in the server
- **WHEN** they run `/advent calendar`
- **THEN** they privately see their calendar and its 24 doors

## ADDED Requirements

### Requirement: Pictures of a Grinch fight

The announcement SHALL show the Grinch's portrait, the normal fight the fight picture, the defense the defense animation, the last 5% the escape picture, a win the picture of the Grinch's heart, and a loss Max's picture.

#### Scenario: Defense

- **GIVEN** a running fight
- **WHEN** the defense starts and then ends
- **THEN** the message shows the defense animation and then the fight picture again

#### Scenario: A slow announcement

- **GIVEN** sending the announcement takes longer than the command's own time
- **WHEN** Discord accepts it
- **THEN** the encounter keeps the sent message

#### Scenario: The fight starts

- **GIVEN** an announcement waiting for players
- **WHEN** the fight starts
- **THEN** the portrait gives way to the fight picture

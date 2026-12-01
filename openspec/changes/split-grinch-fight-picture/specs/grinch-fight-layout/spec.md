## ADDED Requirements

### Requirement: The picture is a message of its own

The Discord bot SHALL announce a fight as a message with the Grinch's picture followed by a message with the text and buttons. A button press SHALL not edit the picture's message unless the fight needs another picture.

#### Scenario: A button press within a phase

- **GIVEN** a running fight showing the picture of its phase
- **WHEN** a player presses a button and the phase stays the same
- **THEN** only the text and buttons are edited

#### Scenario: The picture changes

- **GIVEN** a running fight
- **WHEN** it enters a phase with another picture or ends
- **THEN** the picture's message is edited to show it

### Requirement: No stray picture

The bot SHALL remove the picture's message when the text message cannot be sent, when the fight is cancelled, and when the Grinch survives but the final picture cannot be uploaded.

#### Scenario: The announcement fails halfway

- **GIVEN** the picture was sent
- **WHEN** sending the text and buttons fails
- **THEN** the picture's message is deleted and the announcement counts as failed

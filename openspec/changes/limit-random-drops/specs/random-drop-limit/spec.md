## ADDED Requirements

### Requirement: Random Active Drops are spaced

Each qualifying message SHALL start a Random Active Drop with a chance of 1 in 50 by default, and a channel SHALL NOT get another one until 15 minutes after its last. Channels are independent, and a Gift Rain is not affected.

#### Scenario: Too soon

- **GIVEN** a channel had a Random Active Drop 14 minutes ago
- **WHEN** a message there would win the roll
- **THEN** no Random Active Drop appears

#### Scenario: After the pause

- **GIVEN** a channel had a Random Active Drop 15 minutes ago
- **WHEN** a message there wins the roll
- **THEN** a Random Active Drop appears

#### Scenario: Another channel

- **GIVEN** one channel just had a Random Active Drop
- **WHEN** a message in another channel wins the roll
- **THEN** that channel gets one

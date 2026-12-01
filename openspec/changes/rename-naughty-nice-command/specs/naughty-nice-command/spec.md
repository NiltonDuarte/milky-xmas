## ADDED Requirements

### Requirement: Naughty and Nice list command

Both interfaces SHALL show a player's aura with `/naughty or-nice-list` and SHALL NOT offer `/aura check`. The reply is unchanged and private in Discord.

#### Scenario: Check the list

- **GIVEN** a player with an aura of 10
- **WHEN** they run `/naughty or-nice-list`
- **THEN** they see their aura scale at 10

#### Scenario: Old command removed

- **GIVEN** the Discord server still lists `/aura`
- **WHEN** the bot starts
- **THEN** it removes `/aura` and registers `/naughty`

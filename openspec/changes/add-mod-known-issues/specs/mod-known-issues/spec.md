## ADDED Requirements

### Requirement: Moderators can read the known issues

The Discord moderator guide SHALL offer a "Known issues" topic saying that the Grinch fight countdowns do not update in the phone app because of a Discord limitation. The list SHALL not appear in guides players can read.

#### Scenario: A moderator picks the topic

- **GIVEN** a moderator reading `/mod-guide`
- **WHEN** they pick "Known issues"
- **THEN** they privately read about the phone timers

#### Scenario: A player without moderator permission

- **GIVEN** a member who may not manage messages or the server
- **WHEN** they use `/mod-guide`
- **THEN** they are refused and see no known issues

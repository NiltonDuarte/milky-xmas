## ADDED Requirements

### Requirement: Both guides show the updates and known issues

`/guide` and `/mod-guide` SHALL offer the topic "Updates & Known issues" with the same text: a short summary of the newest changelog entry, then the known issues.

#### Scenario: A player opens the topic

- **GIVEN** a player using `/guide`
- **WHEN** they pick "Updates & Known issues"
- **THEN** they see the latest changes in a few lines and that fight countdowns do not tick in the Discord phone app

#### Scenario: A moderator opens the topic

- **GIVEN** a moderator using `/mod-guide`
- **WHEN** they pick "Updates & Known issues"
- **THEN** they see the same text as players

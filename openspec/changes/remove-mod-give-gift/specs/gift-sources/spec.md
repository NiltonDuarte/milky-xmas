## ADDED Requirements

### Requirement: Gifts come only from play

A player's gifts SHALL come only from the daily claim, gift drops, opened gifts, the Grinch fight and other players' `/send gift`. No command SHALL let a moderator add gifts to a player.

#### Scenario: The command is gone (Discord)
- **WHEN** the bot registers its commands
- **THEN** there is no `/give` command, in any server

#### Scenario: The command is gone (local chat)
- **WHEN** someone types `/give gift friend 3 rare`
- **THEN** the chat answers "Unknown command." and nothing changes

#### Scenario: Help and guides (both interfaces)
- **WHEN** a moderator reads `/help me-milky` or the moderator guide
- **THEN** neither mentions `/give`

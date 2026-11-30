# Spec Delta

## Purpose

Define that each running Discord bot serves one configured server, so that a test bot and a production bot can share one token.

## ADDED Requirements

### Requirement: Required server

The Discord bot SHALL require `DISCORD_GUILD_ID`, a valid Discord server ID, and SHALL stop before connecting when it is missing or invalid. This is Discord-specific; the local chat does not use it.

#### Scenario: Missing server

- **GIVEN** no `DISCORD_GUILD_ID`
- **WHEN** the bot starts
- **THEN** it stops with a message naming the setting and does not connect to Discord

#### Scenario: Old name

- **GIVEN** only `DISCORD_TEST_GUILD_ID` is set
- **WHEN** the bot starts
- **THEN** it stops with a message saying to rename it to `DISCORD_GUILD_ID`

#### Scenario: Invalid server

- **GIVEN** `DISCORD_GUILD_ID` is not a server ID
- **WHEN** the bot starts
- **THEN** it stops with a message saying that the value is invalid

### Requirement: One server per bot

The Discord bot SHALL register its commands only in its configured server and SHALL ignore messages, commands, buttons, and availability events of any other server.

#### Scenario: Two bots sharing a token

- **GIVEN** a test bot and a production bot with the same token and different servers
- **WHEN** a player uses a command or button in the production server
- **THEN** only the production bot answers and only its database changes

#### Scenario: Messages elsewhere

- **GIVEN** the test bot
- **WHEN** players talk in the production server
- **THEN** the test bot posts no drops, quotes, or Grinch there

### Requirement: Avatars per server

The Discord bot SHALL use, replace, and delete only the avatar emojis made for its configured server.

#### Scenario: Avatar changes elsewhere

- **GIVEN** a player in both servers whose avatar emoji exists for each
- **WHEN** the test bot sees a new avatar
- **THEN** it replaces only the test server's emoji and production's emoji still works

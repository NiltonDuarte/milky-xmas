## ADDED Requirements

### Requirement: Moderators post the elf army button

`/elf-army` SHALL post the "Join the elf army 🛷" button in the current channel or the chosen text channel, without the Christmas introduction, and SHALL reply privately. Members without Manage Messages or Manage Server SHALL be refused.

#### Scenario: A moderator posts it

- **GIVEN** a moderator in a channel with commands on
- **WHEN** they use `/elf-army`
- **THEN** the button is posted there and clicking it gives the `elfs` role

#### Scenario: The post fails

- **GIVEN** the bot may not write in the chosen channel
- **WHEN** a moderator uses `/elf-army`
- **THEN** the private reply says the button could not be posted

#### Scenario: A player tries

- **GIVEN** a player without moderator permission
- **WHEN** they use `/elf-army`
- **THEN** they are refused and nothing is posted

### Requirement: Drops and fights tag the elfs

A gift drop and a Grinch fight announcement SHALL tag the server's `elfs` role once, notifying only that role. Later edits SHALL notify nobody. Without the role, the announcement SHALL be sent without a tag.

#### Scenario: A drop appears

- **GIVEN** the server has the `elfs` role
- **WHEN** a Random Active Drop or Gift Rain appears
- **THEN** its message tags the role

#### Scenario: A fight is announced

- **GIVEN** the server has the `elfs` role
- **WHEN** the Grinch appears
- **THEN** the first message of the fight tags the role

#### Scenario: No role

- **GIVEN** the server has no `elfs` role
- **WHEN** a drop or fight is announced
- **THEN** it is announced without a tag

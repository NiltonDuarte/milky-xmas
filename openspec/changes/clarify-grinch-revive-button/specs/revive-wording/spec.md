## ADDED Requirements

### Requirement: The fight explains revival

While a player is out of HP, the Discord fight message SHALL say to use your gift to revive that player. A player who is out of HP after pressing a fight button SHALL privately receive "You died! Use your gift to revive." while the fight runs. The buttons SHALL show rarity and HP, grey for Normal, green for Rare, and blurple for Epic, as Discord has no purple button.

#### Scenario: A player falls

- **GIVEN** Bob presses a fight button and loses his last HP
- **WHEN** the move is recorded
- **THEN** the shared message asks to use your gift to revive Bob, and only Bob is told that he died

#### Scenario: A standing player

- **GIVEN** Alice is standing and Bob is down
- **WHEN** Alice presses a fight button
- **THEN** she receives no death notice

#### Scenario: The fight is over

- **GIVEN** the last move ends the fight
- **WHEN** it is recorded
- **THEN** no death notice is sent

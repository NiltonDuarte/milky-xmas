## ADDED Requirements

### Requirement: Deaths appear in the Grinch's text area

When a player loses their last HP, the fight's Grinch text area SHALL say that the player died.

#### Scenario: A hit takes the last HP

- **GIVEN** Alice has 20% HP
- **WHEN** the Grinch hits Alice for 20%
- **THEN** the text area says Alice died

### Requirement: A revival of someone else is named in the text area

When a player's gift brings back another player, the fight's Grinch text area SHALL say who used a gift to revive whom. The bot SHALL post no separate channel message.

#### Scenario: Alice revives Bob

- **GIVEN** Bob is down and Alice owns a Rare gift
- **WHEN** Alice presses the Rare button
- **THEN** the text area reads that Alice used a gift to revive Bob

#### Scenario: Players revive themselves

- **GIVEN** Alice is down and owns a gift
- **WHEN** Alice uses it
- **THEN** the text area says Alice got back up

### Requirement: The last chance is shown above the gift buttons

The revive hint SHALL sit above the gift buttons. While nobody is standing it SHALL write how long the players have to use a gift and when that time runs out, ending earlier if the fight clock does.

#### Scenario: A lone fighter dies

- **GIVEN** only Alice is in the fight
- **WHEN** Alice loses their last HP
- **THEN** above the gift buttons Alice reads the time they have to get back up and a timestamp for its end

## ADDED Requirements

### Requirement: A neutral player claims one gift or Coal

On a successful daily claim, a player with an aura from −24 to +24 SHALL get one gift of the drawn rarity or, when the draw misses, the daily Coal instead. The gift chance SHALL be 50% at aura 0 plus 2 points for each point of aura away from 0. The Naughty list SHALL get its yellow snowballs and the daily Coal; the Nice list SHALL keep its gifts and extra gifts and get no Coal.

#### Scenario: A neutral player draws a gift

- **GIVEN** a player with aura 0
- **WHEN** they claim and the draw is under 50%
- **THEN** their stocking gets exactly one gift
- **AND** the reply says one gift today with a 50% chance

#### Scenario: A neutral player draws Coal

- **GIVEN** a player with aura 24
- **WHEN** they claim and the draw misses the 98% chance
- **THEN** their stocking gets 1 Coal and no gift

#### Scenario: The Naughty list

- **GIVEN** a player with aura −25
- **WHEN** they claim
- **THEN** they get the daily gifts, 1 🟡 yellow snowball and 1 Coal

### Requirement: Watering counts outside the Naughty list

A watering SHALL raise the aura of a player who is not on the Naughty list, and SHALL leave the aura of a Naughty player unchanged.

#### Scenario: A slightly negative player waters

- **GIVEN** a player with aura −24
- **WHEN** they water the tree
- **THEN** their aura goes up by the watering's points

## ADDED Requirements

### Requirement: Coal gets likelier toward the Naughty list

A neutral player's chance of a gift on `/daily claim` SHALL be 50% at 0, rise by 2 points per point of good aura, and fall by 5 points for every 3 points of bad aura, to no less than 10%. A missed gift SHALL give the daily Coal.

#### Scenario: Toward the Naughty list (both interfaces)
- **GIVEN** a player at aura −20
- **WHEN** they claim
- **THEN** the gift chance is 17%

#### Scenario: Toward the Nice list (both interfaces)
- **GIVEN** a player at aura 20
- **WHEN** they claim
- **THEN** the gift chance is 90%

### Requirement: Normal gifts can hold a Yellow Snowball

An opened Normal gift SHALL hold a Snowball, a Coal, a Yellow Snowball, or a Christmas quote, each with the same chance. Opening SHALL NOT move the aura.

#### Scenario: A Yellow Snowball comes out (both interfaces)
- **GIVEN** a player with a Normal gift
- **WHEN** they open it and the draw is the Yellow Snowball
- **THEN** their stocking gets 1 Yellow Snowball and one Normal gift less
- **AND** their aura does not change

### Requirement: A Yellow Snowball throw warns the thrower

The confirmation of a Yellow Snowball throw SHALL say that the thrower's bad deeds are increasing, or why the aura did not change. A normal Snowball SHALL say nothing about the aura.

#### Scenario: The throw counts (both interfaces)
- **GIVEN** a player with a Yellow Snowball and no bad deed on the target in the last 24 hours
- **WHEN** they throw it
- **THEN** their confirmation ends with "Your 😈 bad deeds are increasing. Beware!"

#### Scenario: The throw does not count (both interfaces)
- **GIVEN** the player already sent Coal to the target today
- **WHEN** they throw a Yellow Snowball at them
- **THEN** the confirmation says the aura did not change

#### Scenario: A normal Snowball (both interfaces)
- **GIVEN** a player with a normal Snowball
- **WHEN** they throw it
- **THEN** the confirmation says nothing about the aura

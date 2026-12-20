## MODIFIED Requirements

### Requirement: Steady water loss

For every full decay interval (one hour by default) the tree SHALL lose `tree.decay_percent` (10 by default since December 21, 3 before) percent of its water at the start of that interval, rounded down, and at least 1 point, down to 0%. A tree at 0% SHALL lose nothing. A watering SHALL NOT delay or restart that loss. Both adapters apply this.

#### Scenario: Watering just before a loss

- **GIVEN** a tree at 50% whose next loss is due in one minute
- **WHEN** a player waters it and two minutes pass
- **THEN** the level is 51%: 2 points gained and 1 lost (3% of 52 rounded down)

#### Scenario: Full tree

- **GIVEN** a tree at 105%
- **WHEN** one decay interval passes
- **THEN** it is at 102%: 3% of 105 is 3.15, rounded down to 3

#### Scenario: Middle of the bar

- **GIVEN** a tree at 80%
- **WHEN** one decay interval passes
- **THEN** it is at 78%: 3% of 80 is 2.4, rounded down to 2

#### Scenario: Minimum loss

- **GIVEN** a tree at 20%
- **WHEN** one decay interval passes
- **THEN** it is at 19%: 3% of 20 is 0.6, and the loss is at least 1

#### Scenario: Several intervals at once

- **GIVEN** a tree at 110% that nobody waters
- **WHEN** the bot reads it eight intervals later
- **THEN** it is at 90%, each loss taken from the level after the previous one (107, 104, 101, 98, 96, 94, 92, 90)

#### Scenario: Frequent waterings

- **GIVEN** a tree at 50% and different players watering it every 30 minutes, the first one 30 minutes after a loss
- **WHEN** three hours pass with six waterings
- **THEN** the tree has gained 12 points and lost 3, and is at 59%

#### Scenario: Dry tree

- **GIVEN** a tree that has been at 0% for many hours
- **WHEN** a player waters it
- **THEN** the level becomes 2% and the tree owes nothing for the time it was dry

#### Scenario: Restart

- **GIVEN** a tree watered 30 minutes after a loss
- **WHEN** the bot restarts and 30 more minutes pass
- **THEN** the tree has lost one interval's water since the watering

#### Scenario: Old rule

- **GIVEN** `tree.decay_percent: 0` and a tree at 105%
- **WHEN** one decay interval passes
- **THEN** it is at 104%

#### Scenario: End of the event

- **GIVEN** a watered tree when the event ends
- **WHEN** it is read later
- **THEN** it shows the level it had at the end of the event

### Requirement: Water reserve

The tree SHALL hold up to 110% water. It SHALL be full and alive from 100% up, with the same text and picture at every level from 100% to 110%. A watering that would pass 110% SHALL stop at 110%.

#### Scenario: Watering an alive tree

- **GIVEN** a tree at 100%
- **WHEN** a player waters it
- **THEN** the watering counts, the level becomes 102%, and the tree is shown as full and alive

#### Scenario: Reaching the limit

- **GIVEN** a tree at 109%
- **WHEN** a player waters it
- **THEN** the level becomes 110%

#### Scenario: Reserve keeps the tree alive

- **GIVEN** a tree at 110% that nobody waters, with the default tuning
- **WHEN** three decay intervals pass
- **THEN** it is at 101% and still alive, and at 98% and no longer alive after one more

#### Scenario: Watering at the limit

- **GIVEN** a tree at 110%
- **WHEN** a player runs `/water`
- **THEN** no water or good deed is added, no wait begins, and only that player sees the decorated tree with `🎄 The tree is fully watered. Try again later!`

### Requirement: Guides describe the reserve

The player guide SHALL say that the tree is alive from 100% and holds up to 110%, and how much water it loses. The moderator guide SHALL say that `/water` is refused at 110% and how much water the tree loses. The `/water` reply SHALL describe the same loss. All three SHALL use the tuning in use.

#### Scenario: Reading the guides

- **GIVEN** the default numbers
- **WHEN** a player opens the tree guide and a moderator opens the world guide
- **THEN** both show 110% as the limit and say that the tree loses 3% of its water every hour, at least 1%

#### Scenario: Old rule in the guides

- **GIVEN** `tree.decay_percent: 0`
- **WHEN** a player opens the tree guide
- **THEN** it says that the tree loses 1% every hour

## ADDED Requirements

### Requirement: Decay percent range

The tuning file SHALL accept a `tree.decay_percent` from 0 to 100, use 10 when it is missing, and refuse to start the bot with any other value.

#### Scenario: Above the range

- **GIVEN** a tuning file with `tree.decay_percent: 101`
- **WHEN** the bot starts
- **THEN** it stops with a message that names `tree.decay_percent` and the range 0 to 100

#### Scenario: Missing value

- **GIVEN** a tuning file without `tree.decay_percent`
- **WHEN** the bot starts
- **THEN** the tree loses 10% of its water every hour

# tree-water-reserve Specification

## Purpose

Define how the shared Christmas tree loses water over time and how much water it can keep in reserve above the level at which it is alive.

## Requirements

### Requirement: Steady water loss

The tree SHALL lose 1 point of water for every full decay interval (one hour by default), down to 0%, and a watering SHALL NOT delay or restart that loss. Both adapters apply this.

#### Scenario: Watering just before a loss

- **GIVEN** a tree at 50% whose next loss is due in one minute
- **WHEN** a player waters it and two minutes pass
- **THEN** the level is 51%: 2 points gained and 1 lost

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
- **THEN** the tree has lost 1 point since the watering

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

- **GIVEN** a tree at 110% that nobody waters
- **WHEN** ten decay intervals pass
- **THEN** it is at 100% and still alive, and at 99% and no longer alive after one more

#### Scenario: Watering at the limit

- **GIVEN** a tree at 110%
- **WHEN** a player runs `/water`
- **THEN** no water or good deed is added, no wait begins, and only that player sees the decorated tree with `🎄 The tree is fully watered. Try again later!`

### Requirement: Water bar above 100%

The water bar SHALL keep ten squares. At 100% or more all ten SHALL be blue, followed by the actual percentage.

#### Scenario: Tree with a reserve

- **GIVEN** a tree at 110%
- **WHEN** it is shown in Discord or the local chat
- **THEN** the bar has ten blue squares, no white squares, and `110%`

### Requirement: Guides describe the reserve

The player guide SHALL say that the tree is alive from 100% and holds up to 110%. The moderator guide SHALL say that `/water` is refused at 110%.

#### Scenario: Reading the guides

- **GIVEN** the default numbers
- **WHEN** a player opens the tree guide and a moderator opens the world guide
- **THEN** both show 110% as the limit

### Requirement: Starting level range

The tuning file SHALL accept a `tree.start_level` from 0 to 110 and refuse to start the bot with any other value.

#### Scenario: Above the limit

- **GIVEN** a tuning file with `tree.start_level: 111`
- **WHEN** the bot starts
- **THEN** it stops with a message that names `tree.start_level` and the range 0 to 110

## ADDED Requirements

### Requirement: Watering follows the player's side

A watering that counts SHALL move the player's aura by `tree.water_aura` away from 0 when the aura is beyond ±`aura.water_neutral` (±3 by default), and SHALL NOT move it within that range. It SHALL use the aura at the moment of watering and respect the scale and the daily limit. A refused watering SHALL NOT change the aura. Both adapters apply this.

#### Scenario: Good side

- **GIVEN** a player with aura +4
- **WHEN** they water the tree
- **THEN** their aura is +5 and the reply says `😇 Good deeds +1`

#### Scenario: Bad side

- **GIVEN** a player with aura −4
- **WHEN** they water the tree
- **THEN** their aura is −5 and the reply says `😈 Bad deeds +1`

#### Scenario: Middle zone

- **GIVEN** a player with aura −3, 0, or +3
- **WHEN** they water the tree
- **THEN** the watering counts, their aura does not change, and the reply has no deed line

#### Scenario: Naughty list

- **GIVEN** a player with aura −30
- **WHEN** they water the tree
- **THEN** the tree gains 1%, their aura is −31, and the reply says `😈 Bad deeds +1`

#### Scenario: End of the scale

- **GIVEN** a player with aura −50
- **WHEN** they water the tree
- **THEN** the watering counts, the aura stays −50, and there is no deed line

#### Scenario: Daily limit

- **GIVEN** a player at −10 whose aura already fell 15 points today
- **WHEN** they water the tree
- **THEN** the watering counts, the aura stays −10, and there is no deed line

#### Scenario: Refused watering

- **GIVEN** a player who watered within the last hour
- **WHEN** they run `/water` again
- **THEN** their aura does not change

#### Scenario: Aura cannot be saved

- **GIVEN** the aura cannot be saved
- **WHEN** a player with aura −10 waters the tree
- **THEN** the watering still counts, the reply has no deed line, and the failure is logged

### Requirement: Watering deeds on the leaderboards

Good eggs SHALL count a good-side watering as a good deed and Bad eggs a bad-side watering as a bad deed, each worth `tree.water_aura`, without the aura's limits. A middle-zone watering SHALL count in neither. Waterings made before this change SHALL keep counting as good deeds. Plant moms and dads SHALL count every watering.

#### Scenario: One watering on each side

- **GIVEN** a player who watered once at +10, once at −10, and once at 0
- **WHEN** someone opens the Good eggs, Bad eggs, and Plant moms and dads leaderboards
- **THEN** the player has 1 point from watering in Good eggs, 1 in Bad eggs, and 3 waterings

#### Scenario: Earlier waterings

- **GIVEN** a tree saved before this change with 4 waterings by a player
- **WHEN** the bot loads it
- **THEN** the player still has 4 points from watering in Good eggs

### Requirement: Middle zone range

The tuning file SHALL accept an `aura.water_neutral` from 0 to 49, use 5 when it is missing, and refuse to start the bot with any other value.

#### Scenario: Out of range

- **GIVEN** a tuning file with `aura.water_neutral: 50`
- **WHEN** the bot starts
- **THEN** it stops with a message that names `aura.water_neutral` and the range 0 to 49

#### Scenario: No middle zone

- **GIVEN** `aura.water_neutral: 0`
- **WHEN** players with aura +1 and −1 water the tree
- **THEN** the first gets good deeds +1 and the second bad deeds +1

### Requirement: Guides describe watering deeds

The player guide's aura and tree topics, and the moderator guide, SHALL say that watering is a good deed from +4, a bad deed from −4, and nothing in between, using the tuning in use.

#### Scenario: Reading the aura topic

- **GIVEN** the default numbers
- **WHEN** a player opens the aura topic
- **THEN** it lists watering at +4 or more under Up, watering at −4 or less under Down, and says that from −3 to +3 watering does not move the aura

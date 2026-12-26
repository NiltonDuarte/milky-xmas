## ADDED Requirements

### Requirement: Random events stop at a set time

The tuning SHALL have `random_events.end`, a date and time. At and after it the bot SHALL start no Grinch fight by itself, SHALL create no Random Active Drop or Gift Rain, and SHALL post no Christmas quote. Without the key the random events SHALL never end. Nothing else SHALL change.

#### Scenario: The Grinch no longer appears (both interfaces)
- **GIVEN** the end time has passed and a channel with recent activity
- **WHEN** the bot checks whether the Grinch appears, with a roll that would make it appear
- **THEN** no fight starts

#### Scenario: A fight already running finishes
- **GIVEN** a fight that started before the end time
- **WHEN** the end time passes
- **THEN** the fight goes on to its normal result

#### Scenario: A moderator can still start a fight
- **GIVEN** the end time has passed
- **WHEN** a moderator starts a fight by hand
- **THEN** the fight starts

#### Scenario: No new drops
- **GIVEN** the end time has passed
- **WHEN** players send enough messages for a Gift Rain or a Random Active Drop
- **THEN** no drop appears

#### Scenario: Open drops can be collected
- **GIVEN** a drop created before the end time
- **WHEN** a player collects it after the end time and before it expires
- **THEN** the collection works as usual

#### Scenario: No quotes
- **GIVEN** the end time has passed
- **WHEN** a channel with quotes turned on receives enough messages
- **THEN** no quote is posted

#### Scenario: Before the end time nothing changes
- **GIVEN** a time before the end
- **WHEN** the Grinch roll, the drop messages or the quote messages are met
- **THEN** they behave as before

#### Scenario: No key
- **GIVEN** a tuning without `random_events.end`
- **WHEN** any time passes
- **THEN** the random events never end

#### Scenario: Players keep playing
- **GIVEN** the end time has passed
- **WHEN** a player throws a Snowball, sends a gift or Coal, or opens a gift
- **THEN** each works as before

### Requirement: The guide says it ended

The updates topic of both guides SHALL say that the Grinch, the gift drops and the Christmas quotes are over, and that players can still throw Snowballs, send gifts and Coal, and open gifts.

#### Scenario: The updates topic
- **WHEN** a player or moderator opens the updates topic
- **THEN** it says the Grinch, the drops and the quotes are over

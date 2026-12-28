## ADDED Requirements

### Requirement: The server has one flame

The server SHALL have one flame between 0% and 100%. A flame nobody has touched SHALL start at `demon.start_level` (default 50). Every `demon.decay_interval` (default one hour) it SHALL lose `demon.decay_points` (default 2) points, down to 0%. A flame at 0% SHALL be out and SHALL lose nothing more. Both interfaces apply this. When the event ends the flame SHALL stop falling and keep its level.

#### Scenario: The flame burns down
- **GIVEN** a flame at 50%
- **WHEN** three hours pass without Coal
- **THEN** it is at 44%

#### Scenario: The flame goes out
- **GIVEN** a flame at 3%
- **WHEN** two hours pass
- **THEN** it is at 0% and `/fire festival` says the flame is out

#### Scenario: A new server
- **GIVEN** a server where nobody has used `/fire festival`
- **WHEN** someone runs `/fire festival`
- **THEN** the flame is at 50% and lit

#### Scenario: The event is over
- **GIVEN** the event has ended with the flame at 20%
- **WHEN** days pass
- **THEN** the flame is still at 20%

### Requirement: The festival panel

`/fire festival` SHALL show only to the player the flame as a ten-square bar with its percentage, a mood line and the three players who burned the most Coal. In Discord the panel SHALL have a **Feed the flame** button, below it a menu of players and below the menu a **Dedicate to someone** button that is off until a player is chosen. The local chat has `/fire festival feed` and `/fire festival dedicate <player>` instead of buttons.

#### Scenario: The ranking
- **GIVEN** four players who burned 12, 7, 3 and 1 Coal
- **WHEN** anyone runs `/fire festival`
- **THEN** the reply lists the first three in that order with their totals

#### Scenario: Nobody has burned Coal
- **WHEN** `/fire festival` runs on a flame nobody burned Coal in
- **THEN** the reply shows the bar and says nobody has burned Coal for the demon yet

#### Scenario: The panel in Discord
- **WHEN** a player runs `/fire festival`
- **THEN** only the player sees the flame with a **Feed the flame** button, a menu of players and a **Dedicate to someone** button that is off, and nothing is posted in the channel

#### Scenario: Discord acknowledgement
- **WHEN** a player runs `/fire festival`, presses a button or chooses a player in Discord with a slow store
- **THEN** the interaction is acknowledged before the store is read, and a failure reaches the player privately

#### Scenario: The command is renamed
- **WHEN** a player looks for `/burn`
- **THEN** there is no such command: `/fire festival` replaces `/burn coal` and `/burn view`

### Requirement: Feeding the flame

**Feed the flame** SHALL take 1 piece of Coal from the player's stocking and add `demon.coal_points` (default 5) percent to the flame, never above 100%. The private panel SHALL be edited in place to show the new flame and, right above the button, all the Coal thrown since the panel was opened and the Coal the player has left, and its chosen player and buttons SHALL stay. Burning SHALL NOT change the aura.

#### Scenario: One piece of Coal
- **GIVEN** a player with 3 Coal and a flame at 50%
- **WHEN** the player presses **Feed the flame**
- **THEN** the player has 2 Coal, the flame is at 55% and the panel says "You threw 1 Coal into the flame! +5%" and "You have 2 Coal left"

#### Scenario: Pressing again
- **GIVEN** the panel after a burning
- **WHEN** the player presses **Feed the flame** again
- **THEN** another piece is burned and the panel shows the new level, "You threw 2 Coal into the flame! +10%" and one Coal fewer left; running `/fire festival` again starts a new count

#### Scenario: The last piece
- **GIVEN** a player with 2 Coal and a flame at 98%
- **WHEN** the player presses **Feed the flame**
- **THEN** the flame is at 100%, the player has 1 Coal and the panel says it added 2%

#### Scenario: The flame is full
- **GIVEN** a flame at 100%
- **WHEN** a player with Coal presses **Feed the flame**
- **THEN** the panel says the flame cannot burn higher and the player keeps all the Coal

#### Scenario: No Coal
- **GIVEN** a player with 0 Coal
- **WHEN** the player presses **Feed the flame**
- **THEN** the panel says they have no Coal, keeps its buttons and nothing changes

#### Scenario: The aura stays
- **GIVEN** a player at aura +10
- **WHEN** the player burns Coal
- **THEN** the aura is still +10

#### Scenario: The event is over
- **GIVEN** the event has ended
- **WHEN** a player runs `/fire festival` or presses **Feed the flame**
- **THEN** the panel says the event is over, shows the flame's final state, has no buttons, and the Coal stays

### Requirement: Dedicating a burning to a player

Choosing a player in the menu SHALL burn nothing: it keeps the choice and turns **Dedicate to someone** on. Pressing that button SHALL burn 1 Coal as **Feed the flame** does and post in the channel that the burner dedicated it to the chosen player, mentioning only the two. A dedication to the burner, a bot or someone not in the server SHALL be refused.

#### Scenario: Choosing a player
- **WHEN** the player chooses another player in the menu
- **THEN** the panel shows the player chosen, **Dedicate to someone** is on, no Coal is burned and nothing is posted

#### Scenario: Dedicate
- **GIVEN** a player with Coal who chose another player
- **WHEN** the player presses **Dedicate to someone**
- **THEN** 1 Coal is burned, the channel gets "<burner> threw 1 Coal into the demon's flame and dedicated it to <chosen>" with the flame, and the private panel says it was dedicated and keeps its buttons

#### Scenario: Dedicating to nobody valid
- **WHEN** the player chooses themself or a bot
- **THEN** a private note asks them to choose another player, the choice is not kept and nothing is burned or posted

#### Scenario: Dedicating without Coal
- **GIVEN** a player with 0 Coal who chose another player
- **WHEN** the player presses **Dedicate to someone**
- **THEN** the panel says they have no Coal and nothing is posted

#### Scenario: The post fails
- **GIVEN** the bot cannot write in the channel
- **WHEN** the player presses **Dedicate to someone**
- **THEN** the Coal is burned and the panel says it could not post to the channel

#### Scenario: The choice stays
- **GIVEN** a player who chose someone and then presses **Feed the flame**
- **THEN** the panel still shows the chosen player and **Dedicate to someone** is still on

#### Scenario: Old buttons
- **WHEN** a player presses a button of a panel from before a restart that the bot no longer knows
- **THEN** a private note says the buttons are out of date and asks them to run `/fire festival` again

### Requirement: A picture of the flame in Discord

In Discord the `/fire festival` panel SHALL include a picture of a living room with a fireplace and a sofa, chosen by the flame's level: out (0%), low (under 25%), steady (25% to 74%), roaring (75% to 99%) or full (100%). The picture SHALL be the same one in the panel and in the channel post of a dedication. The local chat has no picture.

#### Scenario: The flame is out (Discord)
- **GIVEN** a flame at 0%
- **WHEN** a player runs `/fire festival`
- **THEN** the picture shows the room with a cold fireplace and an empty sofa, with no goat and no monkey

#### Scenario: The flame is low (Discord)
- **GIVEN** a flame at 10%
- **WHEN** a player runs `/fire festival`
- **THEN** the picture shows a small fire and the Yule goat as a decoration on the sofa

#### Scenario: The flame is steady (Discord)
- **GIVEN** a flame at 50%
- **WHEN** a player runs `/fire festival`
- **THEN** the picture shows a medium fire, Christmas decorations on the mantel and tiny red horns on the Yule goat

#### Scenario: The flame is roaring (Discord)
- **GIVEN** a flame at 80%
- **WHEN** a player runs `/fire festival`
- **THEN** the picture shows a big fire and the demon monkey, in a Santa hat with a sack of Coal, setting the Yule goat on fire

#### Scenario: The flame is full (Discord)
- **GIVEN** a flame at 100%
- **WHEN** a player runs `/fire festival`
- **THEN** the picture shows flames out of the fireplace, many sparks, the Yule goat fully on fire and the monkey dancing

#### Scenario: The picture follows the flame (Discord)
- **GIVEN** a flame at 98% shown with the roaring picture
- **WHEN** the player presses **Feed the flame** and the flame reaches 100%
- **THEN** the panel shows the full picture

#### Scenario: A dedication shows the picture (Discord)
- **WHEN** a player dedicates a burning that leaves the flame in the steady state
- **THEN** the channel post shows the steady picture

#### Scenario: The local chat
- **WHEN** a player runs `/fire festival` in the local chat
- **THEN** the reply is the text with the bar, and there is no picture

### Requirement: Tuning

The `demon` section of the tuning file SHALL accept `start_level` (0 to 100), `coal_points` (1 to 100), `decay_points` (0 to 100), and `decay_interval` (above 0), use the defaults above when a value is missing, and refuse to start the bot with any other value, naming the setting and the range. `decay_points: 0` SHALL keep the flame from falling.

#### Scenario: A value out of range
- **GIVEN** a tuning file with `demon.coal_points: 0`
- **WHEN** the bot starts
- **THEN** it stops with a message that names `demon.coal_points` and the range 1 to 100

#### Scenario: Defaults
- **GIVEN** a tuning file without a `demon` section
- **THEN** the flame starts at 50%, loses 2 points an hour and each Coal adds 5%

### Requirement: Guides

The `/guide`, `/mod-guide` and `/help` texts and the README SHALL describe the demon and its numbers from the tuning. The demon topic of `/guide` SHALL rank every player who burned Coal, the most first; a ranking too long for one message ends with how many players it left out.

#### Scenario: A guide topic
- **WHEN** a player reads the guide
- **THEN** it says what `/fire festival` does and uses the tuning values

#### Scenario: The full ranking
- **GIVEN** five players who burned Coal
- **WHEN** a player opens the demon topic of `/guide`
- **THEN** the interaction is acknowledged before the flame is read, and the topic lists the five with their totals

#### Scenario: The ranking cannot be read
- **WHEN** the store fails while the demon topic opens
- **THEN** the topic still shows, with a note that the ranking could not be loaded

## ADDED Requirements

### Requirement: Building a snowman

A player SHALL choose each part of a snowman and build it for the Snowball price. Building SHALL charge once and keep one snowman per player.

#### Scenario: Enough Snowballs (both interfaces)
- **GIVEN** a player with 20 Snowballs and no snowman, and a price of 15
- **WHEN** they build one
- **THEN** the snowman is saved with their choices and they have 5 Snowballs

#### Scenario: Yellow Snowballs do not pay (both interfaces)
- **GIVEN** a player with 2 Snowballs and 30 Yellow Snowballs
- **WHEN** they try to build
- **THEN** nothing is charged or saved

#### Scenario: Not enough Snowballs (both interfaces)
- **GIVEN** a player with 4 Snowballs
- **WHEN** they try to build
- **THEN** nothing is charged or saved and they are told how many they need

#### Scenario: Changing it (both interfaces)
- **GIVEN** a player with a snowman
- **WHEN** they change a part
- **THEN** the change is saved at no cost

#### Scenario: The picture follows the choices (Discord)
- **GIVEN** the builder is open
- **WHEN** the player chooses an item in a menu
- **THEN** the private picture updates

#### Scenario: A new snowman is bare (both interfaces)
- **GIVEN** a player with no snowman
- **WHEN** the builder opens
- **THEN** the picture is the sky and the bare body, and no part has an item

#### Scenario: The head and face page (Discord)
- **GIVEN** the builder is open
- **THEN** the first page has a menu each for the hat, eyes, nose and mouth, each showing the current item with its emoji, and a Body button below them
- **AND** an item the player has not found yet, or that is for the other list, shows a 🔒
- **AND** the text below says to open gifts for a chance to find a new item

#### Scenario: The body page (Discord)
- **GIVEN** the player presses Body
- **THEN** the page shows a menu each for the arms, chest and feet and a Head button, and the draft and picture are unchanged
- **AND** pressing Head returns to the first page
- **AND** the Build or Save button is on both pages

#### Scenario: Leaving a part bare (Discord)
- **GIVEN** a menu with an item chosen
- **WHEN** the player chooses its "none" option
- **THEN** that part is bare in the picture

#### Scenario: A quick picture (Discord)
- **GIVEN** the builder is open
- **WHEN** the player chooses an item
- **THEN** the picture sent is the small preview
- **AND** changing page or choosing an item the player cannot use does not send a picture again

### Requirement: Introduction

A player who has not built a snowman SHALL meet Anna before the builder in Discord. Nothing about it is stored.

#### Scenario: First time (Discord)
- **GIVEN** a player with no snowman
- **WHEN** they use `/snowman build`
- **THEN** a box shows the animated "Do you wanna build a snowman?" picture with the buttons YES! and Go away, Anna! below it

#### Scenario: Saying yes (Discord)
- **GIVEN** the introduction is shown
- **WHEN** the player presses YES!
- **THEN** the same message becomes the builder

#### Scenario: Sending Anna away (Discord)
- **GIVEN** the introduction is shown
- **WHEN** the player presses Go away, Anna!
- **THEN** the picture changes to "Okay, bye..." and the only button is I was kidding!
- **AND** pressing it opens the builder

#### Scenario: Already built (Discord)
- **GIVEN** a player with a snowman
- **WHEN** they use `/snowman build`
- **THEN** the builder opens at once, with no introduction

### Requirement: Viewing a snowman

`/snowman view` SHALL show the player's snowman, or another player's.

#### Scenario: Another player's (both interfaces)
- **GIVEN** another player has a snowman
- **WHEN** a player views it
- **THEN** they see its parts

#### Scenario: No snowman (both interfaces)
- **GIVEN** the chosen player has none
- **WHEN** a player views it
- **THEN** they are told there is no snowman yet

### Requirement: Finding items in gifts

Every option of a part except the first, and except the options kept for a list, SHALL be found in an opened gift before it can be used. Each opened gift SHALL hold one item the player has not found yet with a chance set by the gift's rarity in the tuning (normal 10%, rare 30%, epic 100% by default). No item SHALL drop twice.

#### Scenario: Finding an item (both interfaces)
- **GIVEN** a player with an epic gift
- **WHEN** they open it
- **THEN** it holds an item they did not have, and the reply names it
- **AND** the item is kept together with the opened gift

#### Scenario: No chance (both interfaces)
- **GIVEN** a chance of 0% for a rarity in the tuning
- **WHEN** a gift of that rarity is opened
- **THEN** no item is found

#### Scenario: Everything found (both interfaces)
- **GIVEN** a player who has found every item
- **WHEN** they open an epic gift
- **THEN** it holds no item

#### Scenario: Using an item not found yet (both interfaces)
- **GIVEN** a player who has not found the fairy wings
- **WHEN** they choose them
- **THEN** it is refused with the reason and nothing is charged
- **AND** the builder shows the option with a lock (Discord)

### Requirement: Exclusive items

The angel horns SHALL be only for the Nice list and the little horns only for the Naughty list.

#### Scenario: Choosing without the list (both interfaces)
- **GIVEN** a neutral player
- **WHEN** they try to choose an exclusive item
- **THEN** it is refused with the reason

#### Scenario: Leaving the list (both interfaces)
- **GIVEN** a snowman wearing the angel horns
- **WHEN** its owner is no longer on the Nice list
- **THEN** it is shown without a hat
- **AND** the angel horns show again if the owner returns to the list, even if they changed other parts meanwhile

#### Scenario: Announcing (Discord)
- **GIVEN** a player builds their first snowman
- **WHEN** it is saved
- **THEN** the channel is told with its picture, tagging the owner
- **AND** a later change stays private, with a button to show the snowman again

#### Scenario: Restarting the bot (Discord)
- **GIVEN** a builder is open
- **WHEN** the bot restarts and the player keeps choosing
- **THEN** the draft is not lost

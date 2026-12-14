## ADDED Requirements

### Requirement: Offering a trade

A player SHALL be able to offer another player in the same server a trade. Each side of the offer is an optional snowman item and an optional number of normal Snowballs, and the offer SHALL give or ask for something. Only an item the offerer found, and that is neither a plain item nor a list hat, can be given. The offer SHALL change nothing until it is accepted.

#### Scenario: Swapping two items (both interfaces)
- **GIVEN** Ana found the fur chest and Bia found the bat wings, and neither has the other's item
- **WHEN** Ana offers Bia the fur chest for the bat wings and Bia accepts
- **THEN** Ana has the bat wings and no fur chest, and Bia has the fur chest and no bat wings

#### Scenario: Selling an item (both interfaces)
- **GIVEN** Ana found the fairy nose and Bia has 12 Snowballs
- **WHEN** Ana offers the fairy nose for 10 Snowballs and Bia accepts
- **THEN** Bia has the fairy nose and 2 Snowballs, and Ana has 10 more Snowballs and no fairy nose

#### Scenario: Buying an item from another player (both interfaces)
- **GIVEN** Bia found the fairy nose and Ana has 12 Snowballs
- **WHEN** Ana offers Bia 10 Snowballs for the fairy nose and Bia accepts
- **THEN** Ana has the fairy nose and 2 Snowballs, and Bia has 10 more Snowballs

#### Scenario: Nothing is offered (both interfaces)
- **WHEN** a player offers a trade that gives nothing and asks for nothing
- **THEN** the offer is refused and the player is told to choose something

#### Scenario: An item that cannot be traded (both interfaces)
- **WHEN** a player offers a plain item (such as the carrot) or a list hat (the angel horns or the little horns), or an item they have not found
- **THEN** the offer is refused with the reason and nothing is saved

#### Scenario: Someone who cannot receive (both interfaces)
- **WHEN** a player offers a trade to themselves, to a bot, or to a member of another server
- **THEN** the offer is refused and the player is told to choose another player

#### Scenario: The offer builder (Discord)
- **GIVEN** a player opens `/snowman trade` for another player
- **THEN** a private message has a menu for the item they give, one for the Snowballs they give, one for the item they ask (the other player's found items that the first player has not found), one for the Snowballs they ask, and a Send button
- **AND** the Send button shows what the offer is before it is sent

### Requirement: Answering an offer

The player who receives an offer SHALL be able to accept or decline it, and the offerer SHALL be able to cancel it. An offer SHALL expire after a time set in the tuning (24 hours at first). Accepting SHALL check everything again, move the items and Snowballs in one change, and be possible only once.

#### Scenario: Declining (Discord)
- **GIVEN** Bia received an offer
- **WHEN** she declines
- **THEN** nothing is moved, the offer shows as declined, and Ana is told

#### Scenario: Only the right player answers (Discord)
- **GIVEN** an offer from Ana to Bia
- **WHEN** another player presses Accept or Decline
- **THEN** they are told privately that the offer is not for them and nothing changes
- **AND** only Ana can cancel it

#### Scenario: An offer expires (both interfaces)
- **GIVEN** an offer older than its time limit
- **WHEN** it is accepted
- **THEN** nothing is moved and the player is told it expired

#### Scenario: Accepting twice (both interfaces)
- **GIVEN** a Snowballs-only offer that was accepted
- **WHEN** it is accepted again
- **THEN** nothing is moved again and the player is told it was already answered

#### Scenario: Things changed since the offer (both interfaces)
- **GIVEN** an offer is open
- **WHEN** it is accepted but the giver no longer has the item, a payer no longer has enough Snowballs, or the receiver already has the item they would get
- **THEN** nothing is moved, the offer is closed, and both are told why

#### Scenario: The giver was wearing the item (both interfaces)
- **GIVEN** Ana's snowman wears the bat wings
- **WHEN** she trades them away
- **THEN** her snowman has no arms from then on and every other part stays as it was

#### Scenario: Open offers are limited (both interfaces)
- **GIVEN** a player already has the maximum number of open offers (3 at first)
- **WHEN** they make another
- **THEN** it is refused and they are told to wait for an answer or cancel one

### Requirement: Buying an unfound item

A player SHALL be able to buy a snowman item they have not found with normal Snowballs at the shop price. The shop SHALL sell only the 28 found items, never a plain item or a list hat. Buying SHALL charge and add the item in one change. Yellow Snowballs SHALL NOT pay.

#### Scenario: Enough Snowballs (both interfaces)
- **GIVEN** a player with 40 Snowballs who has not found the bat wings, and a price of 30
- **WHEN** they buy the bat wings
- **THEN** they have 10 Snowballs and the bat wings can be used on their snowman

#### Scenario: Not enough Snowballs (both interfaces)
- **GIVEN** a player with 29 Snowballs and 100 Yellow Snowballs
- **WHEN** they try to buy an item
- **THEN** nothing is charged or added and they are told how many they need

#### Scenario: Already found (both interfaces)
- **WHEN** a player tries to buy an item they already have
- **THEN** nothing is charged and they are told they already have it

#### Scenario: The shop list (Discord)
- **GIVEN** a player opens `/snowman shop`
- **THEN** a private message lists, in menus by part, only the items they have not found, each with its emoji, and says what they cost and how many Snowballs they have
- **AND** choosing an item shows a button to buy it, and nothing is charged before the button is pressed

### Requirement: A record of every move

Every accepted trade and every purchase SHALL be saved in the player history, with who gave and who received, the items, and the Snowballs.

#### Scenario: History of a trade (both interfaces)
- **WHEN** a trade is accepted
- **THEN** the history of both players has a row with the other player, the item or items and the Snowballs

#### Scenario: Responses are acknowledged first (Discord)
- **WHEN** any trade or shop button or command is used
- **THEN** the interaction is acknowledged before the store is used, and a failure reaches the player

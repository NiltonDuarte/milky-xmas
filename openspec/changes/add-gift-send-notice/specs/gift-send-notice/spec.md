## ADDED Requirements

### Requirement: Anonymous notice to the recipient

A successful `/send gift` SHALL produce a public notice that names the recipient, the item and the quantity, and SHALL NOT identify the sender.

#### Scenario: Gifts are sent (both interfaces)
- **GIVEN** a player owns 2 rare gifts
- **WHEN** they send both to another player
- **THEN** a notice says the recipient got 2 rare gifts from a secret someone
- **AND** the notice does not name the sender

#### Scenario: Coal is sent (both interfaces)
- **GIVEN** a player owns 1 Coal
- **WHEN** they send it to another player
- **THEN** a notice says the recipient got 1 Coal from a secret someone

#### Scenario: A send is refused (both interfaces)
- **GIVEN** a player does not own the items
- **WHEN** they try to send them
- **THEN** no notice appears

### Requirement: Notice channel in Discord

In Discord the notice SHALL be posted in the one channel chosen for gift notices, and SHALL ping only the recipient.

#### Scenario: A channel is chosen (Discord)
- **GIVEN** a moderator ran `/setup channel` with `gifts` on for a channel
- **WHEN** a player sends a gift from any channel with commands on
- **THEN** the notice is posted in the chosen channel and the sender's reply stays private

#### Scenario: The choice moves (Discord)
- **GIVEN** gift notices are on in one channel
- **WHEN** a moderator turns `gifts` on in another
- **THEN** only the new channel holds the choice

#### Scenario: Leaving the option out (Discord)
- **GIVEN** gift notices are on in a channel
- **WHEN** a moderator changes that channel without `gifts`
- **THEN** the choice is kept

#### Scenario: No channel, or the post fails (Discord)
- **GIVEN** no channel is chosen, or the bot cannot post there
- **WHEN** a player sends a gift
- **THEN** the items move and the sender gets the usual confirmation

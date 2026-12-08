## ADDED Requirements

### Requirement: Open several gifts in one command

`/open gift` SHALL accept a quantity from 1 to 50, default 1, draw a surprise for each gift, and reply privately with the totals. It SHALL open all of them or none.

#### Scenario: Several gifts (both interfaces)
- **GIVEN** a player with 3 rare gifts and draws that give Snowballs
- **WHEN** they open 3
- **THEN** one reply says they found 9 Snowballs and the 3 gifts are gone

#### Scenario: More than they have (both interfaces)
- **GIVEN** a player with 4 rare gifts
- **WHEN** they open 5
- **THEN** nothing is opened and the reply says they don't have that many

#### Scenario: Outside the range (both interfaces)
- **GIVEN** any player
- **WHEN** they ask for 0 or more than 50
- **THEN** nothing is opened and the reply gives the range

#### Scenario: One kept shield or watering (both interfaces)
- **GIVEN** a player without a shield opens 2 epic gifts and both draws are the shield
- **THEN** they get one shield and the other gift gives 2 normal gifts

#### Scenario: No quantity (both interfaces)
- **GIVEN** a player with a gift
- **WHEN** they open without a quantity
- **THEN** one gift is opened with the same reply as before

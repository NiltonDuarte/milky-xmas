## ADDED Requirements

### Requirement: Advent doors open until the event ends

A door SHALL open at midnight EST on its December date and stay available until the event ends. In January before the end, the calendar SHALL be the December one. An opened door SHALL always be readable. When the event's end belongs to another season, the calendar SHALL close when December 24 ends in EST.

#### Scenario: A missed door after Christmas

- **GIVEN** a player who never opened door 3
- **WHEN** they open it on December 26
- **THEN** it opens

#### Scenario: The event has ended

- **GIVEN** the event ended on January 4 at 20:00 EST
- **WHEN** a player tries an unopened door after that
- **THEN** the door is expired
- **AND** a door they opened before can still be read

# grinch-ice-attack Specification

## Purpose

Define how much harder the 🧊 button hits than the ☃️ button in the attack phase of the Grinch fight, for every group size.

## Requirements

### Requirement: Ice hits harder

In the attack phase a 🧊 SHALL deal 20% more damage than a ☃️ with the default numbers, rounded down to a hundredth of HP, before any list bonus. It SHALL never take the Grinch below the HP at which the phase ends. Both adapters apply this.

#### Scenario: Three players

- **GIVEN** three neutral players in the attack phase, where a ☃️ deals 1.67 HP
- **WHEN** one of them hits with 🧊
- **THEN** the Grinch loses 2 HP

#### Scenario: Ten players

- **GIVEN** ten neutral players in the attack phase, where a ☃️ deals 0.5 HP
- **WHEN** one of them hits with 🧊
- **THEN** the Grinch loses 0.6 HP

#### Scenario: Last hit

- **GIVEN** a Grinch at 5.5% HP in the attack phase, with one player in the fight
- **WHEN** the player hits with 🧊
- **THEN** the Grinch is at 5% HP and the final attack begins

#### Scenario: Moderator guide

- **GIVEN** the default numbers
- **WHEN** a moderator reads the fight guide
- **THEN** it says that 🧊 hits about 20% harder than ☃️

### Requirement: Solo fights stay harder

With the default numbers a lone player SHALL need 15 ☃️ hits to clear the attack phase, while two players together SHALL need 16, or 8 each.

#### Scenario: Alone

- **GIVEN** one neutral player at the start of the attack phase
- **WHEN** they hit only with ☃️
- **THEN** the phase ends on the fifteenth hit

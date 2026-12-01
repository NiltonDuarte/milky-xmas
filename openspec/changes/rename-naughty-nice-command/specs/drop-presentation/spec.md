## ADDED Requirements

### Requirement: Gift Rain picture varies

Each Discord Gift Rain SHALL show one of three Gift Rain pictures chosen at random.

#### Scenario: A rain starts

- **GIVEN** a channel is due for a Gift Rain
- **WHEN** it is announced
- **THEN** it shows one of the three pictures with the eight gift buttons

### Requirement: Random Active Drop headline

A Random Active Drop SHALL say `The Grinch's heart grew three sizes and he brought you a present! Collect it quick before he changes his mind!` in both interfaces.

#### Scenario: A drop appears

- **GIVEN** a channel gets a Random Active Drop
- **WHEN** it is announced
- **THEN** it shows the new headline, the Grinch picture, and eight gift buttons

### Requirement: Gift Rain headline

A Gift Rain SHALL say `Oh look! Presents are falling from the sky! Collect one while you can.` in both interfaces.

#### Scenario: The headline of a rain

- **GIVEN** a channel is due for a Gift Rain
- **WHEN** it is announced
- **THEN** it shows the headline above the eight gift buttons

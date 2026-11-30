# Spec Delta

## Purpose

Define private copies of the production database and how one is restored.

## ADDED Requirements

### Requirement: Regular backup

The system SHALL save a consistent, verified copy of the database, and nothing else, to private Google Cloud Storage every day and on request, without stopping the bot. Copies SHALL be kept for 14 days.

#### Scenario: Backup while playing

- **GIVEN** players are using the bot
- **WHEN** a backup runs
- **THEN** the bot keeps answering and a complete copy with the time in its name is in the bucket

#### Scenario: Failed backup

- **GIVEN** the database cannot be copied, verified, or uploaded
- **WHEN** a backup runs
- **THEN** the workflow fails and existing copies are unchanged

### Requirement: Private backups

Backups SHALL NOT be publicly readable or stored as GitHub artifacts, caches, or logs. The backup credential SHALL only be able to add copies.

#### Scenario: Public access

- **GIVEN** a saved backup
- **WHEN** someone without access to the GCP project requests it
- **THEN** access is denied

### Requirement: Restore

A maintainer SHALL be able to replace the production database with a saved copy by following the guide.

#### Scenario: Restore a copy

- **GIVEN** a backup with a known inventory, and later changes
- **WHEN** a maintainer restores it
- **THEN** the bot starts with the inventory of the backup

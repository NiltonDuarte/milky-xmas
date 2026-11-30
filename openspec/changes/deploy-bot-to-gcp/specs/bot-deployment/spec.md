# Spec Delta

## Purpose

Define how the production bot is built, deployed, verified, and rolled back on its VM.

## ADDED Requirements

### Requirement: Build after checks

The pipeline SHALL publish an image of a `main` commit only after CI passes for that commit, and the image SHALL contain no token or player data.

#### Scenario: Failing checks

- **GIVEN** a commit on `main` whose CI fails
- **WHEN** the pipeline runs
- **THEN** no image is published or deployed

### Requirement: Automatic deploy toggle

A published image SHALL be deployed automatically only while the repository variable `AUTO_DEPLOY` is `true`. A manual deploy of a published version SHALL be available either way.

#### Scenario: Toggle off

- **GIVEN** `AUTO_DEPLOY` is missing or not `true`
- **WHEN** a commit on `main` passes CI
- **THEN** its image is published and production does not change

#### Scenario: Toggle on

- **GIVEN** `AUTO_DEPLOY` is `true`
- **WHEN** a commit on `main` passes CI
- **THEN** its image is published and deployed

#### Scenario: Deploy button

- **GIVEN** a published version, newer or older than the current one
- **WHEN** a maintainer runs the deploy workflow with it
- **THEN** production runs that version

### Requirement: Verified deploy

A deploy SHALL succeed only when the new bot reports that it is ready within 60 seconds. Otherwise the previous image and database SHALL be restored and the deploy reported as failed.

#### Scenario: Bot does not start

- **GIVEN** production is running and a new image cannot become ready
- **WHEN** it is deployed
- **THEN** the previous version runs with the data from before the deploy, and the workflow fails

#### Scenario: Image cannot be downloaded

- **GIVEN** production is running
- **WHEN** the requested image cannot be downloaded or the database cannot be backed up
- **THEN** the running bot is not stopped and the workflow fails

#### Scenario: Two deploys

- **GIVEN** a deploy in progress
- **WHEN** another is requested
- **THEN** it waits for the first to finish

### Requirement: Limited access

The deploy credential SHALL allow only deploying an image of this repository by digest, requesting a backup, and reading the status.

#### Scenario: Other command

- **GIVEN** the deploy key
- **WHEN** it asks for a shell, another command, port forwarding, or another image
- **THEN** the VM refuses and nothing changes

#### Scenario: Pull request

- **GIVEN** a pull request, including one from a fork
- **WHEN** its workflows run
- **THEN** they have no production credentials

### Requirement: Survive restarts

The bot and its data SHALL return after its process ends unexpectedly and after the VM reboots, and the other bot on the VM SHALL be unaffected by deploys.

#### Scenario: VM reboot

- **GIVEN** a running production bot with saved inventories
- **WHEN** the VM reboots
- **THEN** both bots start again, the inventories are intact, and a deploy still works

# Advent pictures that follow the opened doors

## Why

The Advent calendar shows one fixed picture. The new pictures tick off one more door each, so the picture can show how far the player has got.

## What Changes

- `/advent calendar` and a door click show the picture for the highest door the player opened.
- The fixed `advent.jpg` is replaced by 25 supplied pictures.

## Capabilities

### New Capabilities

- `advent-day-pictures`: the calendar picture changes when the player opens a door.

### Modified Capabilities

None.

## Impact

`core/advent.go`, the Discord Advent adapter and its embedded pictures. Doors, surprises, and stored data are unchanged. The local chat has no pictures.

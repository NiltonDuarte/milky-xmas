# Keep the Grinch picture in its own message

## Why

The Discord phone app reloaded the animated picture on every button press, so it kept flickering.

## What Changes

- A fight is announced as two messages: the picture, then the text and buttons.
- The picture's message is edited only when the picture changes.

## Capabilities

### New Capabilities

- `grinch-fight-layout`: which messages a fight is made of and when they change.

### Modified Capabilities

None.

## Impact

The Discord fight display and the stored fight, which now remembers the picture's message. Fight rules are unchanged. The bot should not be updated while a fight runs, as a fight announced before this change would lose its picture.

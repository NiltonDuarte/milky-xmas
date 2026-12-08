# Gift send notice

## Why

A player who receives gifts or Coal through `/send gift` is not told. The team wants them to be, in public, without revealing who sent it.

## What Changes

- A successful `/send gift` posts a public notice that tags the recipient and says what arrived, without the sender.
- `/setup channel` gets an optional `gifts` choice for the one channel where the notices go (Holly-Jolly Hangout on the event server).

## Capabilities

### New Capabilities

- `gift-send-notice`: the anonymous public notice for received gifts and Coal.

### Modified Capabilities

None.

## Impact

Channel settings, the setup command, the `/send gift` handlers in both adapters, shared texts and guides.

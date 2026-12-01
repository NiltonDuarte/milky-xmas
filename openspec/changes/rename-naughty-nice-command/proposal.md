# /naughty or-nice-list and new drop presentation

## Why

The aura command should speak of the Naughty and Nice lists, Gift Rain should vary its picture, and the Random Active Drop should say that the Grinch brought a present.

## What Changes

- **BREAKING**: `/aura check` becomes `/naughty or-nice-list`. The old command is removed.
- **BREAKING**: `/advent view` becomes `/advent calendar`.
- A Gift Rain shows one of three pictures, chosen at random.
- The Random Active Drop and the Gift Rain have new headlines.

## Capabilities

### New Capabilities

- `naughty-nice-command`: players check their aura with `/naughty or-nice-list`.
- `advent-calendar-command`: players open their calendar with `/advent calendar`.
- `drop-presentation`: the pictures and headline of gift drops.

### Modified Capabilities

None.

## Impact

Discord command registration, the local chat, guides and help, and the activity drop adapter. Aura rules and drop rules are unchanged.

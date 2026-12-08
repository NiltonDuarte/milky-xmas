# Design

- The channel is a server setting chosen with `/setup channel`, like `quotes`, so no channel ID is in the code. Only one channel holds it: choosing another moves it, so a recipient is never tagged twice.
- The sender's private reply is finished first; the notice is posted afterwards. The items have already moved, so a failed or unconfigured notice does not change the sender's reply. Failures are logged, without retry, to avoid a double post.
- The notice allows only the recipient's mention.
- Anonymity: the sender appears nowhere in the notice. The command reply stays ephemeral.
- The browser chat has no channels, so it shows the notice text below the confirmation.
- `/give gift` (moderators) and drops are unchanged.
- There is no limit on notices beyond the items a player owns: each send posts one.

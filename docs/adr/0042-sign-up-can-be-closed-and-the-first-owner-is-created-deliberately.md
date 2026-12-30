# Sign-up can be closed and the first Owner is created deliberately

An Instance whose sign-up is open to anyone who reaches it hands the first Workspace to whoever arrives first
when a Self-hoster exposes it fresh. Four of the self-hosted projects surveyed have a deliberate first-admin
step or a switch that closes open registration.

## Decisions

- **Sign-up has a switch, which a Staff member turns in the Staff console.** Its default follows the Mode, and it
  is open while the Instance has no User, so the first run needs no step
  ([[0237-sign-up-follows-the-mode-and-a-bot-check-guards-what-anyone-can-trigger]]). A closed sign-up answers
  `403` with the problem code `signup_closed` before it reads or creates anything. Invitation accept is a
  different path and is untouched.
- **`sphericon user create-owner <email> <name...>` makes the first Owner**, whatever the switch. It creates a
  Verified User with their Organization and its first Workspace (the same transaction as a sign-up with the
  verification gate off) and a generated password it prints once. The bootstrap token was not reused: it mints
  an API token on the oldest Workspace and creates no User, so it cannot make an Owner.

## Considered options

- **A variable that closes sign-up** (`SPHERICON_SIGNUP_OPEN`). We did this and dropped it: the Instance's settings
  live in the Staff console, and a Staff member needs to close sign-up during an attack without a redeploy.
- **Closed from the first run**: safer for a public host, but every first run needs a CLI step before the UI
  works, against the try-it-in-a-minute path; rejected.
- **A one-time setup page for the first Owner** (as Gitea and Mattermost have): the same race, moved
  to the setup page, unless it is guarded by a token; rejected for the CLI step.

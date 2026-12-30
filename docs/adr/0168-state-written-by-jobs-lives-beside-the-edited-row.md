# State written by jobs lives beside the edited row, not in it

## Context

[[0119-an-edit-names-the-revision-it-was-made-on]] gives every edited entity a `revision` that each update
moves, so an edit made on an old revision is refused. Background work wrote some columns of the same rows: an
Integration's provider limits and quota checks, a webhook endpoint's failure counters, a Workspace's feed
position, setup and abuse notices. A job's write must not refuse an editor's save.

## Decisions

- **State that jobs write lives in a table of its own, one row per owner.** The edited row keeps only what its
  editor shows.
  - `connection_provider_state` holds what the provider says of the account: its limits, its enforcement and
    sandbox, a refusal of its credentials, when its quota was read or failed. It is the Connection's, shared by
    every Sending integration through it
    ([[0327-a-connection-owns-its-accounts-standing-and-its-provider-limit]]).
  - `integration_provider_state` holds what is about one route: the last Delivery notice, and the limit and the
    refusal a Provider reports for that route alone
    ([[0403-a-whatsapp-number-has-a-limit-and-a-standing-of-its-own-under-its-connections]]).
  - `webhook_endpoint_health` holds the failure run and the last error.
  - `workspace_standing` holds the feed position, the setup completion and the abuse notices.
- **`revision` moves on every write of an edited row that changes something**, with no exemption.
- **Reads that need the state load it through a one-to-one edge**: the API resources that show a webhook
  endpoint's health, the Integration's limits on its page and the send path's provider state. A list
  loads it eagerly where it shows it.

## Rejected

- **A list of bookkeeping columns** that the revision hook leaves alone. We did this and dropped it: the hook
  had to know the list, every new column had to join it, and an editor's row carried state no editor shows.
- **Keeping the columns with a check that jobs write only listed ones**: the hook would still know the
  list, and the row would still hold state its editor never shows.

# A Rule is deleted, not archived

A Rule had both Archive and Delete: Delete purged only a Rule that had never
fired and answered 409 for one with Firings, which had to be archived instead, and an archived view
of the Rules list restored them. The maintainer chose to drop Archive for Rules and keep Delete as
the one way to remove one, as ADR 0097 did for an Integration and a Sending domain.

## Decisions

- **One verb, Delete.** The `/site` and `/api` contracts drop `archive`, `unarchive`, the
  `archived` list filter, `archivedAt` and the Delete's 409. The Rules list has no archived view and its rows no Archive.
- **Delete keeps the history.** A Rule is always discarded, also one that never fired
  ([[0100-archive-is-not-discard]]), under the lock Publish takes, so it is made inactive in the same
  move and never fires again; its Firings stay until an
  erasure removes them (ADR 0021). The Audit entry is `rule.discard`, labelled as a delete
  that keeps the Firings.
- **A deleted Rule is read, never changed.** As for an Integration (ADR 0097), Get still answers for
  it, with `discardedAt` set, and so does the list of its Firings, so its page shows what it did. The
  list leaves it out. Update, Publish, Revert, Deactivate and the dry run answer 404: the lifecycle
  checks the row under its lock. A second Delete changes nothing.
  Nothing restores it. A Firing already running finishes,
  since the job entry points read discarded rows (ADR 0049).
- **What stays with Archive.** The Automation, the Broadcast and the Segment keep their archive (an
  Integration and a Sending domain are deleted, ADR 0097).

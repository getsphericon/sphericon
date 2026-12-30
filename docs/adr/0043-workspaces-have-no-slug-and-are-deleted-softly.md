# Workspaces have no slug and are deleted softly

A Workspace was addressed by a slug derived from its name, immutable and globally unique, so the
name and the address were coupled: a name could not change freely and a taken name got a silent
`-2`. A Workspace has no public page or subdomain, so the slug bought only a readable URL. Prior
art for marketing tools (Drip addresses an account by its id) agrees.

## Decisions

- **A Workspace has a name and an id, no slug.** The name is free text, not unique, changed at will
  by an Owner or Admin. The id is the Workspace's key, assigned at creation, immutable, and the
  only address: `/w/{id}`, `/workspaces/{id}/...`. Every other row is named by its key too: the APIs
  write a key as a decimal string, and nothing maps it to another form.
- **Any Workspace is created, renamed and deleted from the UI.** A Verified User creates as many as
  they like and becomes Owner: on `saas` in an Organization they own, on a `selfhosted` Instance in its one
  Organization. The first Workspace is made with the Organization after sign-up. It is named by the domain of
  the person's address, or "Acme workspace" without one, because recipients read the name on its confirmation
  and preference pages ([[0411-every-workspace-belongs-to-an-organization]]). It is otherwise an ordinary
  Workspace: no kind, no special rules.
- **Deletion is soft.** Only an Owner deletes, confirming by typing the name. For 30 days the
  Workspace is frozen (a Hold, as in ADR 0007) and hidden, and restorable; then a river job erases
  its data (heavy work is a job, never a migration, ADR 0033). The last Workspace may be deleted:
  a User with none is sent to create one. The row that stays holds none of the Workspace's text or
  settings: each column is cleared or set back to a new Workspace's value, but for the moments of what
  happened to it and what Staff set on it (the reason of a suspension is text, and goes).

## Considered Options

- **Keep an editable slug**: a readable URL, but it needs a format, a reserved-word list, collision
  rules and redirects for old links (Routable redirects for 60 days), all for an address nobody
  outside the Workspace sees; rejected.
- **Unique names instead of slugs**: brings the slug's problems back (first claimer owns "Acme");
  rejected, Users tell duplicates apart themselves.
- **A `personal` kind with a delete block**: protects against an empty account, but the empty state
  is cheap (the create screen) and the rule is one more thing to explain; rejected.
- **An opaque id** (a random string per Workspace, or every key sealed under a key of the
  Instance): hides how many rows an Instance holds and in what order they were made, but costs a
  column or a cipher, a mapping at every exit (webhooks, Audit entries, cursors, link tokens) and
  long URLs, while the generated clients take a key as it is; rejected.
- **Hard delete on confirmation** (Notion): simplest, but Contacts and consent facts are legally
  significant and a mis-click must not erase them; rejected.

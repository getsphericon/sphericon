---
build: [3561, 3564, 3565, 3566, 3567, 3568, 3569, 3570, 3571]
---

# Every Add has an address, and a search param never picks the screen

## Context

Most Add buttons of the console open a dialog held in component state, so nobody can link to "add a
data source" or "add a domain": from a message, the documentation or another screen. ADR 0305 gave
creation a route and excepted the short dialogs, and that exception covers most of them. Where a link
was needed anyway, a search param opened the dialog (`sending-providers?setup=sms`,
`contacts?importId=new`), a second scheme beside the sender's dialog, which already has a path
(`…/accounts/$accountId/senders/new`).

## Decision

**A dialog that an Add button opens has a path that ends in `/new`**, whatever it holds: a form, one
name, or a choice from a catalog. It stays a dialog over its list: a child route drawn in the list's
`<Outlet />`. The pages that create (`segments/new`, `rules/new`, `templates/new`) stay pages.

- A page of several collections names the collection before `new`: `api-keys/api-tokens/new` and
  `api-keys/personal-tokens/new`.
- `sending-providers/new` shows the Providers of every Channel, and `sending-providers/new/<channel>`
  those of one. The setup checklist links there instead of opening the catalog over the overview.
- Confirmations, previews, exports and renames have no address. Neither has an Add that opens no form
  to link to: a passkey, bound to the device and a fresh proof, and a Built-in provider's sender,
  created on the click. The catalog of Integrations is a tab, not a dialog: it is long and it is
  browsed (ADR 0422).

**A search param never decides which screen or which record is open.** It holds a filter, a search, an
order, a page or a period of the screen, or a one-time value from outside it (a mailed token, the
error of an OAuth return). The test: without the param, the same screen shows the same record.

- A tab with an address is a path: `settings/team`, `settings/team/invitations` and
  `settings/team/access`. Invite opens `team/invitations/new`, over the list the Invitation lands in.
- A CSV import starts in the dialog `contacts/imports/new` over the Contacts list, which picks the
  file; its mapping, preview and progress are the page `contacts/imports/$importId`. The `importId`
  param goes.

How such a dialog behaves:

- Closing goes to the list's path, not back in history, which a direct link does not have. Opening and
  closing keep the list's filters and page.
- Any way to close it asks first while a form in it has unsaved edits, Back, a link and a closed tab
  included.
- Creating replaces the history entry, so Back does not return to a sent form.
- Opened without the permission to create, it says so and who can give it. A redirect to the list would
  read as a broken link.
- A secret shown once is never in the URL. After a reload the dialog is an empty form.

## Considered

- **A search param (`?new=true`).** It needs no parent route, but the address of a task then has two
  schemes, and the param decides what is on screen.
- **A page for every creation.** One name does not fill a page, and Cloudscape (ADR 0091) keeps a
  dialog for a few simple fields. The missing part was the link, not the surface.
- **An address only for forms long enough.** Each new dialog would reopen the question; "an Add opens
  it" is decided by looking.
- **A lint rule.** Its list of exceptions costs more than it catches. The rule is in the UI standards.

## Consequences

A list with such a dialog has a parent route that draws it and its `<Outlet />`, and does not wrap the
sibling pages (`data-sources/website`).

A dialog of an existing record, such as an Event source input's, is a child route of its page too. An
id that is not of that page says so in the dialog, and closing gives the focus back to the record's
row.

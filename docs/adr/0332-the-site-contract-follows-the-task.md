---
status: accepted
build: [3414, 3417, 3418, 3419, 3420, 3421, 3422, 3423, 3424, 3425, 3426]
---

# The site contract follows the task

> Applies [[0331-each-surface-owns-its-transport-contract]]. Amends
> [[0203-a-console-form-edits-the-site-resource-as-it-is]] and
> [[0206-the-site-contract-takes-a-console-forms-values-as-they-are]] on the shape of a write,
> and [[0103-every-error-is-the-default-problem-response]] on the site error body.

A Topic rename currently accepts an empty body and ignores seven properties copied from the read.
A write returns empty arrays where the table expects the Topic's actual senders. Both problems
come from trying to use one representation for several tasks.

## Reads and writes

Define a DTO when a task needs a distinct shape. A read supplies the editable values in the
shape the form uses. A form submits those values directly. Create and update have independent
input models even when they start with the same fields. A site PUT replaces the editable values.
Read-only metadata stays out of the input. The server trims and validates the values.

Keep transitions separate from edits. A reversible transition without parameters uses a pair
of bodyless POST actions under [[0330-every-url-follows-resource-routing]]. Introduce an action
input only when the transition needs data. A write returns what its caller will use.

For [[0276-a-topic-is-an-optional-sending-source-over-several-senders]] this gives the following
contract under the Workspace's `/topics` collection.

| Task               | Request                                                   | Success                                                              |
| ------------------ | --------------------------------------------------------- | -------------------------------------------------------------------- |
| Browse             | GET the collection with page, search and archived filters | 200 with a page of rows including related Automations and Broadcasts |
| Create             | POST a create input with required `name`                  | 201 with `{ id }`                                                    |
| Rename             | PUT an update input with required `name` at `/{topicId}`  | 204                                                                  |
| Archive or restore | POST to `/{topicId}/archive` or `/{topicId}/unarchive`    | 204                                                                  |

The table uses the server default of 25 rows per page. A picker needs a lightweight choice
including the ID and name. Follow [[0305-the-console-reads-business-decisions-and-submits-one-operation]].
Apply eligibility and search before pagination. Resolve a saved ID independently, even when it
falls outside the first 100 matches. New senders can choose kept Topics. Recording an opt-out
also needs archived Topics, marked as archived. The server still checks whether a transition
is allowed and preserves opt-outs across archive and restore.

## Errors

Keep one default error response for the surface so ogen can return a success value and an
error. Use `application/json` on `/site`. HTTP carries the status. A form refusal uses TanStack
Form's validation result directly. The keys are field names, including paths such as
`entries[0].name`. A form-wide refusal uses `form` and an empty `fields` object.

```json
{ "fields": { "name": "A topic with this name already exists" } }
```

Use the HTTP status and the form's errors when they suffice. Add a site-owned `code` only
when the client needs to distinguish outcomes at the same status, for example two-factor
enrollment and email verification at 403. Add structured details when a task uses them.
Never branch on message text. The same site error rules cover rejected input, authentication,
rate limits and failures detected before a handler runs. Keep internal diagnostics out of
user messages. The console's successful Broadcast review also names refused fields as the form
does and includes a site-owned code when the console offers a recovery action. The external
API keeps its Problem Details and JSON Pointers.

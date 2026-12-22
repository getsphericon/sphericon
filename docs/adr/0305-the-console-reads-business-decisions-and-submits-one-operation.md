---
status: accepted
# prettier-ignore
build: [3122, 3125, 3126, 3127, 3128, 3129, 3130, 3131, 3132, 3133, 3134, 3135, 3136, 3138, 3146, 3147, 3148, 3149]
---

# The console reads business decisions and submits one operation

> **Amended by [[0348-every-add-has-an-address-and-a-search-param-never-picks-the-screen]]:**
> a dialog that an Add button opens has a path ending in `/new`, a short choice or name
> included, and a search param never decides which screen or record is open.

> **Amended by [[0307-a-providers-setup-is-standard-json-schema-drawn-by-rjsf-and-checked-by-a-validator]]:**
> its paragraph on installed Providers (the server exposing ordered, typed fields for the console to
> draw) no longer holds. The manifest's JSON Schema reaches the console, RJSF draws it, and the
> server checks the values with a standard 2020-12 validator.

A Broadcast editor looking for its selected Segment on the first page of choices can show
an empty audience even though the draft names a Segment. Filtering the first page of
Automations for an Enroll step can hide every eligible target. Both mistakes come from
using a page of suggestions to answer a different question.

## Give the console the decision it needs

The domain module that checks an operation also owns the business rules for offering it.
`/site` reports the decision on the read that needs it. For example, the Connection
dependency read can report `deleteBlockedBy` as managed, an order subscription, senders
or null. This keeps the check out of each row of the account list. A failed read leaves
the decision unknown. The write checks the rules again against current data.

The console reads the Member's Permissions (ADR 0061), translates the reason and handles
local interaction. A paused Automation with a live version and no draft can resume.
The server knows whether to offer publication, resumption or neither. The editor knows
whether the person has unsaved changes or a Save in progress.

Use an existing read when it answers the question. Otherwise give the resource a query
for eligible choices with just the fields the picker needs. Apply eligibility and search
before pagination. An Enroll step excludes its own Automation. An Enroll action in a Rule
has no such exclusion. Resolve the saved ID independently, so changing the search preserves
the selection. Explain an unavailable choice and let the person decide what to select.

## Give a task an address

Extend the Settings navigation of ADR 0297 to the console. Give viewing, creating and
editing a resource and each independent step of a longer task their own routes. Identify
the record in the path. Search parameters filter, order, page or otherwise change the
view within a task. A direct link must open the same task on the same record after a
reload. An unknown ID must never select another record. A repair linked from Needs
attention has an address even when the repair takes one field.

Keep a short choice, rename or confirmation in a dialog. The Provider picker (ADR 0299)
and the name and immutable choices that create a draft (ADR 0202) fit here. Creating
the draft opens its editor.

## Give a form one operation

When a form needs a different shape from a general resource, define its read values and
write in TypeSpec for `/site` (ADRs 0205 and 0206). The read supplies the editable values
in the shape the write accepts. Generate the types, validators, queries and mutations.
Use the validator for the operation being submitted. A blank secret can keep a stored
value on update, while creation requires it (ADR 0234). A field error names the field
as the form holds it.

Write ordinary controls explicitly. Start them from blank values or the server's initial
values. Running a validator alone leaves the form's values unchanged. A widget can own
its editing representation, such as the tree in the Condition builder.

For installed Providers the server already interprets the manifest. Expose ordered,
typed fields on `/site` with their labels, requirements, defaults, write-only flags
and choice dependencies. Distinguish suggestions from a closed list. The console picks
the controls and the server validates the settings. This removes a second manifest parser
in the browser and keeps the contract specific to Provider setup.

One submission calls one server operation. When a person supplies an account and its
first sender together, the server coordinates the writes and reports the outcome
(ADR 0306, #3141). When choosing a number requires a saved account, saving the account and
choosing the number are separate tasks. The second has an address the person can return to.

This gives the console more specific contracts to maintain. In return each page can
show the query, form and mutation directly. One request by itself guarantees neither
an atomic change nor a safe retry after a lost response.

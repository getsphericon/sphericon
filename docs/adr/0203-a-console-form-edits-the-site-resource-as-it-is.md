---
status: accepted
build: [2083, 2084, 2085, 2086, 2087, 2088, 2089, 2090, 2091, 2092, 2093, 2094, 2580]
---

# A console form edits the /site resource as it is

> **Amended by [[0332-the-site-contract-follows-the-task]].**
> Site writes take the editable values for the task and omit read-only fields.

> **Amended by [[0210-a-broadcasts-pages-and-contract-are-per-channel]]:** a Broadcast's form edits
> the resource of its Channel, read and saved through that Channel's endpoint.

> Amends [[0119-an-edit-names-the-revision-it-was-made-on]] and
> [[0197-a-response-carries-every-property-it-has-null-when-it-has-no-value]] for `/site`: an update
> there takes the whole resource, not a merge patch. `/api` keeps both ADRs as they are.
>
> **Amended by [[0205-a-console-form-is-a-tanstack-form-and-its-save-blocks]]:** an update takes no
> `revision`, and a form validates on change, not on blur. **Extended by
> [[0206-the-site-contract-takes-a-console-forms-values-as-they-are]]** to every console form.

> **Amended by [[0415-the-console-edits-a-contacts-custom-fields-as-changes]]:** a Contact's update
> carries only the Custom fields a Member changed, by key.

`/site` is the surface made for the console, yet every console form translates it. A resource is
read in one shape and edited in another, and the form writes a third:

- `resourceFormSchema` turns each `null` of a response into `''` for an input, and back: a blank
  string is left out on create and becomes `null` on update, which it guesses from whether the
  generated schema accepts `null` or `''`. A Broadcast's `segmentId` is `''` in its form because of
  it.
- A Broadcast's form flattens its `content` and rebuilds it by Channel on Save
  (`flatSchema`, `flatValues`, `toBody`, `contentOf`).
- An update is a merge patch (absent keeps, `null` clears), so the form decides what to leave out and
  what to clear.
- An error reaches a field only when its path is the form's: a create's refusal is a toast, an edit's
  needs a `refusalField` map, an operation's (Send, Schedule) is always a toast. What the server would
  refuse is checked again in the client beside the form (`audienceMissing`, `timeMissing`), as flags
  that paint a field the form does not know is invalid.

## Decisions

- **A resource the console edits is read and written in one model.** The `/site` response carries
  the editable fields in the shape the form edits, and the form's values are that response as it is:
  nested where the resource is nested (Mantine paths such as `content.subject`), with no flat copy.
- **An update replaces.** A `/site` update takes every editable field and the `revision` (ADR 0119):
  the form sends its values as they are. Nothing is left out to keep, and nothing is cleared by
  `null` that the form did not show as empty.
- **Empty is the value the input holds.** A text the resource has none of is `''` in `/site`, in a
  response and in a request alike; a reference not chosen is `null`, which a Select takes as no
  value. The server maps them to and from what it stores.
- **A create form starts from the contract.** Its values are the create model's defaults, which the
  contract declares and the generated schema yields; the console writes no blank object of its own.
- **One error path.** A field's error is the form's error at the field's path, from one of two
  sources:
  - the generated schema of the request, on blur and on submit;
  - a refusal of the server, whatever the operation (create, save, an action such as Send or
    Schedule), whose problem names the same path.

  A rule only the server can check (Send needs a Segment) is the server's: its 422 names the field,
  and the form places it. The client does not check it again. An action that opens a confirmation
  first asks the server through the read the confirmation shows (a Broadcast's review), so that read
  is refused with the field and the dialog does not open.

- **An operation's own input is a small form of its own** (Schedule's time, a test send's address),
  under the same rules: validated by its schema, refused at its path.
- **`/api` is unchanged.** It serves integrations, scripts and agents, and keeps the merge patch of
  ADR 0119 and the `null` of ADR 0197. The two surfaces stop sharing the models an update takes.

## Consequences

- `resourceFormSchema`, the per-resource `toValues` and `toBody`, `refusalField` and the `failure`
  prop go. A bare `useForm` form moves to the schema form, and a server refusal of any operation
  goes to `showFieldErrors`.
- Each resource moves in its own change: the contract (its `/site` model), its mappers and its form
  together. Broadcasts go first.
- A test of a form asserts the body as the form's values, not as a translation of them.

## Considered options

- **Keep the translation in the console.** It is the status quo: a layer per resource that guesses
  empty values, reshapes nested ones and maps errors back to fields, and that fails quietly when a
  path does not line up.
- **Keep the merge patch and compute the changed fields in the form.** It moves the guess, not the
  layer: the form still decides absent against `null` for every field.
- **Generate the translation from the contract.** It removes the hand-written code, not the second
  shape: the form's paths still differ from the server's, and so do its errors.

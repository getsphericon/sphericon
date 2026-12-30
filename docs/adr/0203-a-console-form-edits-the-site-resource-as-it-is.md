---
build: [2083, 2084, 2085, 2086, 2087, 2088, 2089, 2090, 2091, 2092, 2093, 2094, 2580]
---

# A console form edits the /site resource as it is

> Amends [[0119-an-edit-names-the-revision-it-was-made-on]] and
> [[0197-a-response-carries-every-property-it-has-null-when-it-has-no-value]] for `/site`: an update
> there takes the whole resource, not a merge patch. `/api` keeps both ADRs as they are.

`/site` is the surface made for the console, yet every console form translated it. A resource was read in one
shape and edited in another, and the form wrote a third:

- `resourceFormSchema` turned each `null` of a response into `''` for an input, and back: a blank string was
  left out on create and became `null` on update, which it guessed from whether the generated schema accepted
  `null` or `''`. A Broadcast's `segmentId` was `''` in its form because of it.
- A Broadcast's form flattened its `content` and rebuilt it by Channel on Save (`flatSchema`, `flatValues`,
  `toBody`, `contentOf`).
- An update was a merge patch (absent keeps, `null` clears), so the form decided what to leave out and what to
  clear.
- An error reached a field only when its path was the form's: a create's refusal was a toast, an edit's needed a
  `refusalField` map, an operation's (Send, Schedule) was always a toast. What the server would refuse was
  checked again in the client beside the form (`audienceMissing`, `timeMissing`), as flags that painted a field
  the form did not know was invalid.

## Decisions

- **A resource the console edits is read and written in one model.** The `/site` response carries the editable
  values in the shape the form edits, and the form submits those values as they are: nested where the resource
  is nested (paths such as `content.subject`), with no flat copy. A write takes the editable values for its task
  and omits the read-only fields ([[0332-the-site-contract-follows-the-task]]). A Broadcast's form edits the
  resource of its Channel, through that Channel's endpoint
  ([[0210-a-broadcasts-pages-and-contract-are-per-channel]]).
- **An update replaces.** A `/site` update takes every editable field and no `revision`: the last write wins
  ([[0205-a-console-form-is-a-tanstack-form-and-its-save-blocks]]). Nothing is left out to keep, and nothing is
  cleared by `null` that the form did not show as empty. One member is an exception: a Contact's update carries
  only the Custom fields a Member changed, by key, since a machine often writes them while the page is open
  ([[0415-the-console-edits-a-contacts-custom-fields-as-changes]]).
- **Empty is the value the input holds.** A text the resource has none of is `''` in `/site`, in a
  response and in a request alike; a reference not chosen is `null`, which a Select takes as no
  value. The server maps them to and from what it stores.
- **A create form starts from the contract.** Its values are the create model's defaults, which the
  contract declares and the generated schema yields; the console writes no blank object of its own.
- **One error path.** A field's error is the form's error at the field's path, from one of two
  sources:
  - the generated schema of the request, on submit and then on each change (ADR 0205);
  - a refusal of the server, whatever the operation (create, save, an action such as Send or Schedule), whose
    answer names the same path.

  A rule only the server can check (Send needs a Segment) is the server's: its answer names the field, and the
  form places it. The client does not check it again. An action that opens a confirmation first asks the server
  through the read the confirmation shows (a Broadcast's review), so that read is refused with the field and the
  dialog does not open.

- **An operation's own input is a small form of its own** (Schedule's time, a test send's address),
  under the same rules: validated by its schema, refused at its path.
- **`/api` is unchanged.** It serves integrations, scripts and agents, and keeps the merge patch of
  ADR 0119 and the `null` of ADR 0197. The two surfaces stop sharing the models an update takes.

## Considered options

- **Keep the translation in the console.** It is the status quo: a layer per resource that guesses
  empty values, reshapes nested ones and maps errors back to fields, and that fails quietly when a
  path does not line up.
- **Keep the merge patch and compute the changed fields in the form.** It moves the guess, not the
  layer: the form still decides absent against `null` for every field.
- **Generate the translation from the contract.** It removes the hand-written code, not the second
  shape: the form's paths still differ from the server's, and so do its errors.

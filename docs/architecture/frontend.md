# Frontend forms

[Architecture](../architecture.md) → Frontend forms

A console form is `@tanstack/react-form` through `src/forms` (ADR 0205): `useAppForm` binds the
Mantine inputs once (`createFormHook`), `SaveForm` submits the form and disables it while its write
is pending, and `showFieldErrors`, run by `useResourceMutation` for the form it is handed, puts a
refused write's messages under the fields they name. No
layer converts between the API and a form (ADR 0206): an edit form's values are the resource as
`/site` reads it, a create form starts from the create model's defaults, the form's schema is the
generated schema of the write, and the server trims text, fills its defaults and names a problem's
fields as the form does (`entries[1].name`). Only a widget keeps a shape of its own: the Condition
builder's tree, the Automation canvas's flow, a `NumberInput`'s blank as `null`. After a Save the
form is reset to the resource the server answered. How a page is written around them is in
[UI standards](../standards/ui.md) ("Forms and validation", "Editors").

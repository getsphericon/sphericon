# UI patterns

How a screen behaves: what it asks before a delete, when a form complains, what an empty list says.
The source is [Cloudscape](https://cloudscape.design/patterns), the only one (ADR 0091). We take its
rules and render them with Mantine; its components are not used. How a screen is styled is in
`CODING_STANDARDS.md` (no custom CSS, theming), where the code lives is in
[Frontend](../architecture/frontend.md).

When they disagree, the order is the library's default, then Cloudscape, then a rule of our own
(ADR 0091). The libraries are Mantine (with `@mantine/data-grid`), TanStack Form, TanStack Router
and TanStack Query. No code of ours is layered over them to meet Cloudscape: a screen never changes
a component's default behavior or look, and the app adds no behavior a library lacks. The rule then
keeps the library's default and says so.
A rule of our own that contradicts Cloudscape stands only with its reason beside it ("A departure
from Cloudscape, …"); one without a reason is removed.

Each rule names its Cloudscape page and the component that already follows it. **Target** marks a
rule the code does not follow yet: a new screen follows it, an existing one is brought in line by
the ticket the marker names. A screen that departs from a rule says so in its pull request.

## Page URLs

Give each distinct settings screen a static route and its own page component, named for its
sidebar entry (ADR 0297), such as `settings/sending-providers`, `settings/domains`,
`settings/sending-rules`, `settings/topics`, `settings/data-sources`, `settings/integrations` and
`settings/ai-agents`. The settings sidebar lists them under the headings Workspace, Sending and
Connect (ADR 0423): the general settings hold only the facts of the Workspace, and a new setting
names its page before it is built.
Use a path parameter when the same page displays different records, as in `contacts/$contactId`.
Use search parameters for filters and pagination within a page. A search parameter at its default
stays out of the URL: a page opened from a link or by hand keeps a bare URL, a URL that names the
default drops it, and a parameter in the URL is always something the person picked. When reviewing
a new destination, check that opening its URL directly renders the intended screen. Cover each
Settings repair URL with a router test that starts at that path.

## Accessibility

Each page has one visible main heading. Use Mantine `Title order={1}` with the theme’s default
size for the page name. A heading's level is its place in the page, never the size it should have:
`order={2}` for a section, `order={3}` for a part of one or a section of a dialog, whose title is the
second level, and no level is skipped, which `expectAccessible` checks. The size comes with the level
from the theme: a `Title` takes no `size` or `fw` of its own. A product name in a layout is a `Text`.

Every destination supplies a router title that names the page, its Workspace when applicable, and
the app. The first Tab reaches **Skip to main content**. Each page exposes a focusable main landmark
after its navigation. On a page change, focus its heading or main landmark without scrolling the
restored position. Keep focus in place on initial load and when only a filter or page number changes.
A closed dialog of a record with an address is the exception: the focus goes back to the record's row
(`returnFocus` of `RoutedDialog`), and to the heading where the row is gone.

Honor the system's reduced-motion preference in component and route transitions. Keep an action's
error toast available until dismissed. A success toast closes after the usual delay.

Every control has a name and every input a label, through Mantine props and markup, never custom
CSS. The colors are Mantine's defaults, untuned: its secondary text (dimmed, an input's description
and placeholder) falls under WCAG AA's 4.5:1 on white, and the check leaves contrast out. A link is
underlined, but in the path to a page, which holds only links: there it is on hover (`trailTheme`). A region that scrolls is reachable by keyboard: a block of code is a `CodeBlock`, which
takes the focus, and a table's rows take it in the data grid. The test of a page or a modal
calls `expectAccessible()` once it shows its data: axe-core checks it against the WCAG 2.x A and AA
rules it automates in the light scheme, but color contrast, and its link rule again in the dark one (rule 17,
`page-test-checks-accessibility` in `CODING_STANDARDS.md`).

## Description width

Explanatory paragraphs wrap at a maximum width of `72ch` and use the available width in a
narrower column. Apply Mantine `Text variant="description"` to a standalone explanation.
The theme applies the same limit to field descriptions. The surrounding section, its values,
tables and controls use the width their layout provides.

## Page header

[Header](https://cloudscape.design/components/header/),
[creation](https://cloudscape.design/patterns/resource-management/create/) and
[button dropdown](https://cloudscape.design/components/button-dropdown/).

- Every page opens with `PageHeader` (`src/components/PageHeader.tsx`), never a bare `Title`: its
  name at the theme's `order={1}` size at the left, and its controls at the right of the same
  row, at every width a row fits. What sits beside the name (an avatar, a status, a template's purpose) goes in its
  `leftSection` or `rightSection`, the controls in its children; then a gap of `md` before the
  toolbar or content. A section of a page that holds a collection of its own (API tokens, Sending
  domains) or carries a mark beside its name takes the same header at `order={2}`, with a gap of
  `sm`.
- A page about a concept of the product (its list, a resource's page, its edit and create pages) says
  in one line under the name what the concept is, with an example, at most 80 characters in every language, then links to
  the guide that says more, which opens in a new tab: `PageHeader`'s `description`, one of
  `src/components/pageConcepts.ts`, so every page about a concept says the same. It stays when the
  list has records, which the empty state does not. A page about one provider or one data source
  describes that service in its content instead. The line is Cloudscape's header
  description, and the link its fallback for a frontend without a help panel, which this one is
  ([help system](https://cloudscape.design/patterns/general/help-system/)). A section has none,
  except on API access: its API tokens and Personal tokens each say under their header whose a token
  is and when it ends (ADR 0423), as the two are easy to mistake for each other.
- A page that opens with a collection (a Channel's providers, Webhooks, Sending domains) puts that collection's Add
  in the page's own header (`SettingsFrame`'s `renderAdd`); the collection draws no section header
  under it, so a second title never sits right under the page's with the Add beside it instead of
  beside the page's name. The sections after it (Verified addresses) keep their `order={2}` headers.
  A page of sections of equal weight (API access's API tokens and Personal tokens) gives each its own `order={2}` header, with its Add when it has one.
- Several header controls beside one name are separate buttons with a gap of `xs`, as Cloudscape
  spaces a header's actions. A `Button.Group` joins only a button and the chevron that opens more of
  it (`AddSplitButton`; Edit and its `ResourceActionsChevron`).
- **A button has one of three looks**, after Cloudscape's primary, normal and link buttons, and the
  look says its rank, not its topic:
  - filled, Mantine's default: the one action the page or the modal is for ("at most one filled
    button", below);
  - `variant="default"`: every other action, in a header, a section, a card or an Alert;
  - `variant="subtle"`: a step aside that would crowd the text it stands in: what unfolds more in
    place (Advanced, Consent history), a table cell's action, a change beside the line it changes.
    Its size is Mantine's `sm`, or `compact-sm` where it stands in a line of text, a table's cell or
    over an editor. Another variant, size or a color on a button is an ast-grep finding
    (`button-has-one-of-three-looks`).
    The one exception is a page a recipient opens in the sender's Brand kit: its other actions are
    `variant="outline"` in the kit's text color (`PublicBrandButton`), as `variant="default"` follows the
    color scheme and not the kit.
- A header control is its label alone, with no icon: Cloudscape puts an icon beside a button's text
  only when the text is ambiguous. A standalone menu button shows its label followed by a chevron. A menu grouped with a visible
  primary action can use the chevron alone.
- A control's label says what its click does, in words a reader needs no context for: "Add
  contact", not "Add"; "Invite member" where the click sends an invitation, not "Add member".
- **A collection** has one header control, the one that adds to it: "Add <what>". It is the page's
  filled button, as Cloudscape makes a table's Create the primary one; a section's, and one in a
  table's toolbar, passes `variant="default"`. One way of
  adding is an `AddButtonLink` to its `/new` path, a modal over the list or a create page (ADR 0348;
  `AddButton` is for an Add with no form to link to, a passkey). Other ways besides
  it (from a file) make it an `AddSplitButton`: its main part adds one record like every other
  Add, and a chevron beside it opens the other ways ("Import CSV"), named "More ways to add
  contacts". Add never opens a menu itself, so its click does not change when a collection gains
  a way of adding. The empty state's button carries the same label ("Add automation"). What acts on the table (Refresh, an export, a delete of
  every row) is not in the header but at the table ("Lists and tables"). The Add of Integrations opens a
  tab, its catalog, and is not shown on that tab (ADR 0422).
- A resource that is authored after it exists (an Automation, a Broadcast) is created from a modal
  that asks only what it cannot be without, or cannot change later: its name, a Broadcast's
  Channel (a `Select` with none picked, since it cannot change later; the Channels that can send
  are grouped first, and one without a provider can still be picked, its editor setting one up,
  ADR 0298). Create makes the draft and opens its editor, where everything else is set, a
  Broadcast's audience included (ADR 0149); there is no create page that repeats the editor.
- A text about the whole page or form (what it is for, what can't be changed once it is created)
  is a description under the title (Cloudscape's form header), not an info alert: Cloudscape keeps
  the info alert from replacing regular content. A text about one field is that field's
  `description`. An alert is for a state the person has to know about now (an error, a missing
  prerequisite of the page or its main action), in the component's default variant, and above the
  page only for a state of the whole Workspace (ADR 0209); a note about one control is an `InlineHint` under
  it ("Disabled actions").
- **A page of one resource** has, at the right of its title: Publish, the filled action of its
  state, then Revert (while a draft is pending), then Edit (`EditLink`) and its menu as one split
  button. When the menu is the only header action, it is a `ResourceActionsMenu`, whose
  button shows the resource-specific label ("Message actions"). Beside Edit or Preview, it is a
  `ResourceActionsChevron`, a compact chevron with the resource-specific label in its tooltip and accessible name. When the
  title and controls need more than one line, the controls wrap below the title with their labels
  visible. `DraftControls` draws Publish and Revert and takes Edit and its menu as its children.
  The menu holds what is rare (an export of the resource's data, Archive and Restore), a stop
  that asks first (Deactivate of a Rule or an Automation: Publish makes it act again, and brings back no
  Enrollment of an Automation that Deactivate ended) and every
  destructive action
  (Delete, Erase, Cancel of a send), the destructive ones last behind a divider. A
  destructive action never stands in view as a button, even when it is the page's only action:
  the menu then holds it alone.
  Publish opens its review; Revert, Deactivate and the menu's destructive items ask first as
  "Deleting" says; only a move (Edit, View, the report) and a read (an export) act on the click.
- **The path to a page** is in the shell's header on every page: the overview
  first in a Workspace, then the pages this one is under, then the page itself, as in Cloudscape. The
  shell gives the first and `PageHeader` the last, from its title. A page under a list (a resource's
  page, its edit page and report, a create page, a page of Settings under another) passes the links
  between them, the list first (`PageHeader`'s `trail`), so the way back to the list is in view and the
  path says what the resource is; a list passes none. The path is small and its links are muted
  (`trailTheme`), so the title stays what is read first. A type with sub-kinds says the sub-kind among its facts (a Broadcast its Channel, a
  sign-up item its kind). An edit page's title is "Edit <name>", as Cloudscape's page edit has it.
- **The status of a resource** stands beside its name, in the header of every page of it, its edit
  page and report included: the same `StatusIndicator` as in its list's Status column, in
  `rightSection`, with its reason and its unpublished changes in the details (below, "Status and its
  details"). A resource without a status (a Contact, a Template) shows none, and a state that is
  shown only while it holds (an archived Segment, a deleted sign-up item) shows then. Cloudscape
  names no place for it on a resource's page; beside the name it is read with it.
- **The facts of a resource**, where the page does not make sense without them, are labelled pairs
  under the header, in a Mantine `DataList` as it comes: what a Rule fires on and does, a
  Broadcast's Channel, subject, time and audience, a Webhook's endpoint and events, a captured
  message's sender and recipient. This is Cloudscape's details summary. A pair repeats nothing the
  page shows below it: an Automation's live version is a tab of its report, and an edit page has no
  pairs, as its form holds them. When the resource last changed is in its list, not on its page.
- **An edit page**, and a create page, keep the header for navigation: the resource's own page at
  the right of its title (`ViewLink`) when the resource has one, and no action. Every action of the editor is in one row at the end of the
  page, under the form, where the person arrives once the form is read: what tries the content out
  (a test send, a Rule's try on an event) at the left; Cancel, Save and the operation that delivers
  the saved content (Schedule, Send now) at the right, the last one filled. A header control moves
  the person elsewhere; what changes or delivers the resource is done where its form ends.
- **A resource with a draft** (ADR 0065) keeps Publish and Revert in the header on its edit page
  too, where its own page has them: Publish, then Revert and `ViewLink` in the
  place of Edit, so Publish is in one place wherever the resource is open. Cancel and Save stay at
  the end of the form. Not from Cloudscape, which has no drafts: its Page edit puts the form's
  buttons under the form, and the editors that publish a draft (WordPress, Contentful, Webflow)
  keep Publish at the top right.
- A page has at most one filled button, the action of its state: Publish on a resource's page and
  on its edit page; at the end of an editor the operation that delivers the content, or Save when
  it has none; on a list page the collection's Add. Every other header control is `variant="default"`.
- No Back button in a page header: the path leads to the list, and the browser's Back returns. A full-screen editor that covers the navigation (the Automation builder)
  keeps its way out.
- A departure from Cloudscape, which shows a resource's actions as buttons up to four and Delete
  among them: a destructive action is always in the menu, and an export of one resource's data is
  too, so the header holds what is done often and nothing that can do harm by a slip.

## Icons

An icon is drawn by `Icon` (`src/components/Icon.tsx`): `<Icon icon={IconEye} />`. Its size, 16px, is
Cloudscape's normal one and comes from the theme, in a button, a menu, the navigation, a table and
beside text alike; it is hidden from a screen reader, so the text or the control beside it carries
the meaning. A `size` is given only to an icon inside a shape or alone on a page:

- 12 inside a `Badge` or a `sm` `ThemeIcon`;
- 20 for a symbol in a larger `ThemeIcon` (a Step on the canvas, the sign-in shield);
- 32 for the picture of a whole page (an error).

An empty state sizes its own icon.

## Deleting

[Delete patterns](https://cloudscape.design/patterns/resource-management/delete/). Pick the lowest
friction that fits all four of: how severe the deletion is, how many resources it touches, how
costly it is to recreate them, and whether something must be done first.

An action asks first when the opposite action does not undo what it did, wherever it stands (a page
header, a row's menu, a settings card): Delete, Erase, Revert (the draft is gone), Cancel of a send,
Disconnect of a sign-in provider, Deactivate of a Rule or an Automation (what arrives meanwhile is
not acted on later, and an Automation's Enrollments end), turning off a Workspace's second-factor
requirement (who signs in meanwhile keeps the session) and removing a Tag from everything a list's
filters match (adding it back also tags the Contacts that never had it). An action the opposite one
undoes acts at once, as Archive does (Restore), and so does a move or a read (an export).

- **One click, no confirmation:** only an item inside a form being edited (a field row, a header
  of a request), which leaves before Save and which Cancel brings back. Cloudscape keeps this tier
  for an element of the page being edited, never for a resource: a resource of its own (a captured
  message, a tag) takes at least the simple confirmation, however cheap it is to make again.
- **Simple confirmation:** one or several resources that are not quickly recreated but unlikely to
  break anything running. A modal that names the consequence (required, no default text); the toast
  after it reports the result. This is
  `useConfirmation` (`src/hooks/useConfirmation.tsx`) and, with the request, `useDeleteResource`.
- **Additional confirmation:** serious, irreversible or cascading: the person types the resource's
  name before the button enables. This is `DeleteWorkspaceControl` and `useConfirmation` with
  `typedName`, both rendering `TypedConfirmation`.

A confirmation opened from a record's row or its page names that record, so a slip onto the
neighboring row's menu is noticed
([delete with simple confirmation](https://cloudscape.design/patterns/resource-management/delete/delete-with-simple-confirmation/)):

- The title is the action's verb and the type of the record ("Delete template", "Revoke invitation").
- The text names the record in bold (`name`), then says what the action does and what to do first (a
  deactivation, a copy), in its own words. A record without a name of its own is named by what its row
  shows: an address, a domain, a message's subject or recipient. The additional confirmation shows the
  name in the field that asks to type it.
- The confirm button repeats the title's verb.

A confirmation about the Workspace or the page as a whole (the Join link, the control group) has no
record to name.

How a row is removed (physically or archived) is rule 9 of
`review-rules.md`, not a choice made here.

`useConfirmation` and `useDeleteResource` take the title and the consequence text as required input
(there is no default), the record's `name`, and `typedName` (the additional confirmation, the same `TypedConfirmation` component
`DeleteWorkspaceControl` renders). A credential or endpoint something live depends on (an API key,
a Webhook endpoint) takes the typed one. A confirmation's button is the ordinary primary button, as in Cloudscape's delete patterns; no action is colored red, a destructive one included.

## Forms and validation

[Validation](https://cloudscape.design/patterns/general/errors/validation/).

A frontend form is a TanStack form (ADR 0205): `useAppForm` with the bound Mantine fields of
`src/forms`, its schema the contract's write as generated, and its values that write's as they are
(ADR 0206). The validation timing is one for every form (ADR 0205), set in `useAppForm`, and the
page writes nothing for it.

- A form is quiet until its first submit: leaving a field shows no error, so no error can move a
  button under a press. Submit checks every field and shows all errors, including those in untouched
  fields; from then on each change checks the form, so correcting a field clears its error as it is
  typed. An Automation panel behaves the same.
- An error about one field, from the schema or from the server (a name already taken), shows under
  that field. An error with no field (a Permission) is an `ApiErrorAlert` above the submit button,
  or a toast. No "fix all errors" banner.
- A failed submit focuses nothing and scrolls nowhere: each error shows under its field. TanStack
  Form's default, kept over Cloudscape, which focuses the top-most error (ADR 0091).
- The submit button stays enabled: it is how the person finds what is missing. It is disabled only
  when a prerequisite is missing, in a confirmation modal, or while its Save is pending ("Editors").
- Put the format in the field's constraint text, not in the error, and not as a placeholder
  (Mantine `description`); the error says which requirement failed. The description sits under the
  input, above the error (the theme's `inputWrapperOrder`). A departure from Mantine and Cloudscape,
  which put it over the input: under it, fields side by side keep their inputs on one line whether
  they have a description or not, and a label stays next to its input.
- A label stands over its input by the gap Mantine puts between the input and its description, half
  of `xs` (the theme's `InputWrapper`). A departure from Mantine, which leaves none, so the label
  touches the input's border: [Cloudscape's form field](https://cloudscape.design/components/form-field/)
  has a gap there too. No screen sets its own.
- Fields side by side are a `Group align="flex-start"` (or a `SimpleGrid`), never `flex-end`: the
  labels line up, and an error or description under one field moves no other. A button that acts
  on one input or removes it (Send beside an address, Remove at the end of a row) goes in that
  input's `inputContainer`, an `ActionIcon` there `size="input-sm"`: it stays on the input's line,
  under its label and over its error, with no margin added by hand.
- An item of a list made of several fields (a Rule's Action) is a `Fieldset` whose legend numbers
  it ("Action 2", the number a refusal of it names) and holds its Remove. A list's description
  stands under its label, over the items (`inputWrapperOrder` on its `Input.Wrapper`).
- **Removing a row keeps the focus in the list**, whether its rows are keyed by place (a Rule's
  Actions, HTTP headers, the refusal values of an import's column) or by a key of their own (an
  Automation's exit events). The focus goes to the Remove of the row now in the removed one's place,
  or of the row now last when the last one went, or to Add when no Remove can take it: no row is
  left, or the only one left cannot be removed. A single optional item, such as the goal event, gives
  it to its Add (`useRowRemoval` in `src/forms`). The reason for this code over the library (ADR 0091)
  is [WCAG 2.4.3, Focus Order](https://www.w3.org/WAI/WCAG22/Understanding/focus-order.html): the
  focus would fall to the page's body, and a keyboard user would start again from the top. After Add
  the focus stays on Add, the browser's default, kept over Cloudscape, which
  [moves it to the new row's first field](https://cloudscape.design/foundation/core-principles/accessibility/focus-management-principles/):
  nothing is lost there.
- **Such a list at its limit keeps Add in view**, disabled with its reason in a tooltip ("Disabled
  actions"): "You have reached the limit of 5 headers", with the list's own number and noun
  (`AddRowButton` in `src/forms`). The number is the contract's `maxItems` (`maxItemsOf`); a list
  whose contract sets none has no limit to show.
- A label, description or error over a control that is not a Mantine input (a Condition builder, a
  list of rows, a `SegmentedControl`, a `Chip.Group`, an editor) is an `Input.Wrapper` with
  `withBlockChildren`: Mantine then spaces the control from its description and error as it spaces an
  input, and no margin is added by hand.
- Messages: "Name is required." / "Enter a valid email address." / "Name is too long."

How it is written (the Contact's create modal and edit page, `src/pages/contacts/resource.tsx`):

- **The form.** `useAppForm` with the schema as its `onDynamic` validator, and a field as
  `<form.AppField name="email">{(field) => <field.TextField label=… />}</form.AppField>`. A part of
  the form that two pages share takes the form through `withForm`. A component reads the form's
  values through `useSelector` or `form.Subscribe`, never `form.state`, which does not re-render it.
- **The submit.** The form is rendered in `SaveForm` (`src/forms`), whose submit is `submitForm`: the
  form's `handleSubmit`, after a sync validation that takes the last refusal off the fields (a list
  refused as a whole changes only through its rows, and would otherwise never be sent again). The
  write is made by the form's async submit validator, never by `onSubmit` (ADR 0205):
  `onSubmitAsync: async ({ value, formApi }): Promise<Refused> => refusedBy(formApi, save(value))`,
  where `save` is the mutation's `mutateAsync`. The form shows field and form-wide errors.
  Actions outside forms use one error notification.
- **The browser checks nothing.** `SaveForm` is `noValidate`: an input's `required` or
  `type="email"` stays for a screen reader and the keyboard a phone shows, and the form's schema
  decides. A blank value that would cost an attempt (a password, a second-factor code) is refused
  by the contract or the server before any throttle counts it, never only by the page. The page
  checks a value itself only when the server reads it after a step it cannot undo (a Passkey's
  name, read once the authenticator has made the key), with that reason next to the check.
- **A password input tells the browser's password manager what it holds**: `autoComplete` is
  `current-password` or `new-password`, and `PasswordField` does not compile without it. The User's
  own password, asked for again, is a `CurrentPasswordField`. A form that asks for or sets a
  password and shows no username field has an `AccountUsername` right before its first password when
  it knows the address: without it Safari only offers the saved password, or takes the text field
  above for the username. A secret that is no one's password (an HTTP header, a signing secret) is
  `new-password`, so that the person's own is never filled in it.
- **An email address's syntax is the server's.** The generated schema of an `EmailAddress` is zod's
  loose `unicodeEmail` (`orval-browser.ts`): it catches a typo such as a missing `@` and takes an
  internationalized domain. The server's rule (ADR 0244) refuses the rest under the field.
- **Every write of a form is its submit.** A form with more than one (a Broadcast's Save, the review
  of its Send and the Send itself) names the action in the submit's meta, `submit(form, { action })`
  of `useSubmitActions`, which also holds it for the validator, since TanStack Form gives the
  validator no meta.
- **A refusal** is what the async submit validator returns (`refusedBy`): field errors that the
  library holds and clears, and no code writes or clears field meta. Each message shows under the
  field the form renders at the path the server wrote (`entries[1].name`), or else under the nearest
  one above it (`params.user` on `params`, `sendingWindows[0].days` on `sendingWindows`), at once,
  until the field's next change (a list's, the next submit); only a message with no field on screen
  at or above its path is the toast. A part of a
  form taken through `withForm` names `onSubmitAsync: submitRefusals` in its validators, for the type.
- **A field does not bind its blur.** Nothing is checked then (ADR 0205), and TanStack Form takes a
  refusal off a field at its blur, before the person has changed anything.
- **Every field the form renders shows its error**, or a refusal of it is lost: no toast, no
  message. A Mantine input takes it as `error`; a field no input draws (a list's rows, an editor
  that writes two fields) renders `<field.ErrorText />` under what edits it, and a control of a
  page's own is bound as `ConditionField` and `ScopePickerField` are (`useBoundField`). A field whose
  one editor draws the parts of its value itself (the Condition builder) reads the errors of every
  part, the schema's and a refusal's alike, as `{ path, message }` with `useRefusals`, and shows each
  at the part it names.

## Choosing a control

[Selection](https://cloudscape.design/patterns/general/selection/).

| The choice                                                          | The control                         |
| ------------------------------------------------------------------- | ----------------------------------- |
| One of 2 to 7 fixed options                                         | `RadioGroupField` (a `Radio.Group`) |
| One of 8 or more, or of a list that grows with the Workspace's data | `SelectField` (a `Select`)          |
| On or off, applied by the form's Save                               | `CheckboxField` (a `Checkbox`)      |
| On or off, applied on the click or after a confirmation             | `Switch`                            |
| Which view is shown, or which shape the form takes                  | `SegmentedControl`                  |
| The period a report is read over                                    | `ReportPeriodInput`                 |

- The options of a radio group are all in view, so the person compares them without opening
  anything: the role of an Invitation (`InvitationsSection`), the type of a Custom field
  (`CustomFieldEditModal`), an Automation's Entry policy (`EntryControls`).
- A departure from Cloudscape, which counts the options only: a short choice in a row of fields side
  by side or in a repeated row stays a `Select`, since a radio group is taller than the row and does
  not fit it (a Rule Action's type, a Frequency cap's Channel). A filter over a list is in such a row.
- A switch says that the change is already made, so a form that ends with Save has none: link
  tracking of an SMS (`SmsContentEditor`) is a checkbox, and "Send marketing email only to
  verified addresses" (`VerifiedAddressSection`), which is written without a Save, is a switch. The one exception is the
  Condition builder's "Negate group", the switch its library draws (ADR 0091).
- A `SegmentedControl` changes what is on screen: the figures of a report by step or by version
  (`AutomationReport`), or the fields that follow it, as "Now" and "At a time" of a Broadcast's Send
  (`BroadcastEditor`).

## Disabled actions

When someone can enable an action, explain the next step beside the control. An action whose
prerequisite the person can meet on the same page stays enabled and shows what is missing: in
`src/pages/broadcasts/resource.tsx`, Send now of a draft with no Segment chosen is refused by its
review, whose error marks the checklist row of the audience, and Schedule with no time marks the
Send row. An operation on the stored content (Publish, Revert, Send now, Schedule) is disabled
while the form holds an edit, and the form's Save is the next step ("Editors").
An action with nothing to act on yet stays in view and says when it is available: Publish with no
changes looks disabled and its tooltip reads "Available when there are changes to publish"
(`DraftActions`, `data-disabled` rather than `disabled`, so the tooltip shows on hover and focus).
[Disabled and read-only states](https://cloudscape.design/patterns/general/disabled-and-read-only-states/).

A control that a click cannot refuse, a `Switch` or a `Checkbox` that would only flip back, is
disabled until its prerequisite is met, and the reason sits under it as an `InlineHint`: the
missing step, named by the control's `aria-describedby` (a Mantine text input sets that attribute
from its own description and error only), shown only while the control is off
(the split test of `BroadcastEditor`). A prerequisite on the same page comes before the control that needs it.
The reason is not the control's `description`, which says what the control is: Mantine's `Switch`
label holds its description, which then joins the control's name. The reason never lives only in a
tooltip of the disabled control, which takes no focus.

How loud the reason is follows what it blocks:

| What it blocks                                    | The reason                                     |
| ------------------------------------------------- | ---------------------------------------------- |
| A dense control: a button, a menu item, a segment | A tooltip, on `data-disabled` (`DraftActions`) |
| One field or setting                              | An `InlineHint` under it                       |
| A whole page or its main action                   | An `Alert` at its top (`PostalAddressNotice`)  |

## Scheduling

When scheduling a Broadcast for a single moment, the date and time are read on the Workspace's clock
(ADR 0206), and the field names its time zone in its description; the confirmation repeats the date,
time and zone. A local time reached in each Recipient's zone (ADR 0157) is a send that starts and
ends over a span: the confirmation shows both, in the User's zone, as the server reads them.
[Timestamps](https://cloudscape.design/patterns/general/timestamps/).

## Timestamps

[Timestamps](https://cloudscape.design/patterns/general/timestamps/). Which zone a time is shown in
is ADR 0068: the User's, or the browser's while they chose none.

- **Relative** ("5 minutes ago", `RelativeTime`) where the person reads how long ago something
  happened or how soon it will: a feed, the runs of a sync, when a resource in a list was last
  updated. It is Cloudscape's recommendation for most cases, so a new list takes it. Its tooltip
  gives the exact time.
- **Exact** (`formatDateTime`) where the person needs the date and time themselves: to quote it or
  to compare it with another record or a provider's log (the Audit log, consent history, a
  Webhook's attempts).
- **An exact time that a person acts on names its zone** (`formatZonedDateTime`), as its IANA name
  after the time ("Europe/Paris"), as in the Broadcast editor and a User's mail. A new screen does
  so for a moment still to come and for one a send is judged by. This is followed by the tooltip of
  a relative time, the due span and sent time on a Broadcast's report, what an Enrollment is waiting
  until and when a rotated Webhook secret stops working.
- A departure from Cloudscape, which puts the UTC offset on every timestamp: ADR 0068 names a zone
  by its IANA name, and other times are read in one's own zone, where a zone on each would be noise.
  So an exact time in a table's column names none: every row would repeat it.

## Lists and tables

[Table view](https://cloudscape.design/patterns/resource-management/view/table-view/) and
[global actions](https://cloudscape.design/patterns/general/actions/global-actions/).

- A list of resources is a `PagedTable` (Mantine's `@mantine/data-grid`) on a route with a `page`
  search param. Columns run left to right by importance; a header does not change when a filter applies.
- A list that is the whole page is its page header (`pageHeader`): the collection's name is the
  title, with the add control at its right ("Page header"). The row under it, the table's toolbar,
  holds search and filters at the left and the table's actions at the right: it is
  the grid's own toolbar. The grid's footer shows the range and total, and its pagination. The
  total stays there, the grid's default, and not next to the title in parentheses, where
  Cloudscape puts it ([Table](https://cloudscape.design/components/table/?tabId=usage), item
  counter): `DataGrid.RowCount` renders only inside the grid (ADR 0091).
- The one list the contract pages by cursor, the `/ui-staff` job list (River returns jobs only by
  cursor), is a `CursorTable`, which has no pagination: Load more beneath
  the rows loads the next page below them, spins while it loads, and shows a failed page's alert
  above the button, which tries it again. The rows already shown stay.
- Every row of a list opens something, by a click anywhere on it but on a control. Every grid
  declares what (`rowClick` of `DataTable`, `PagedTable` and `CursorTable`, which they require):
  `link` for a row with a page of its own (a resource, its report, a Contact it is about), whose
  name in the first column is a `RowLink` to the same target, so the row is reachable by keyboard
  and opens in a new tab, and so does a row whose modal has an address (a sender, an Event source
  input); `open` for a row shown in a modal without one (its edit form, a Sending
  domain's DNS records), never a destructive action, whose name is a `RowButton` that opens the same; `expand`
  for a row whose details open under it, by a click on the row or the grid's chevron. The click is
  the grid's own `onRowClick`, and a clickable row highlights on hover (`highlightOnHover`)
  and shows the pointer, as Mantine's row-click demos set it (the `DataGrid` of `src/theme.tsx`). A click
  on a control in a row (a link, a filter, a menu) does its own thing and never opens the row, nor
  does a click that ends a selection of the row's text; a click on a linked row with Ctrl, Cmd or
  Shift opens it in a new tab, as the same click on its `RowLink` does. The name reads as the
  row's text, not as a link (Anchor's `c="inherit"`, `underline="never"`): the whole row is the
  target, and a blue underlined name would mark one cell as it. A row whose target is gone (a Suppression without a
  Contact) shows its name as plain text and opens nothing, as does a row that has no details. A row
  with nothing to open (a member, a token, a line of a deliverability report) declares `'none'`,
  and a table that is not a list (key-value pairs, figures, an import preview) is a Mantine
  `Table`, which no click opens. A departure from Cloudscape, whose table opens a resource only by
  the link in its first column: the whole row is the larger target a list is read by, as in Gmail,
  Linear or Stripe, while the link keeps the keyboard and the new tab. A list selects rows only
  where it has an action on the selection (a bulk action at the table): then each row gets the
  grid's checkbox, which selects, and a click elsewhere on the row still opens it. Numbers are
  right-aligned.
- A collection's header holds its add control, which covers creation and import ("Page header");
  a row's actions are in its `RowActionsMenu`, the last column, right-aligned. Order: view, edit,
  other, delete, create. A row offers the same state actions as the resource's page (Publish where
  that page enables it). No action is colored red, as in Cloudscape, which has no danger variant: a destructive one is
  last, behind a divider, and asks first.
- Every item of a menu of actions (a row's, a resource page's, an `AddSplitButton`'s) has its icon at the
  left of its label, and an action has the same icon wherever it appears: View an eye, Edit a
  pencil, an export a download, Delete and Erase a trash can, Archive and Restore an archive box,
  Publish an upload, Deactivate a pause, Revoke a ban sign, Cancel a cross. A menu that inserts a
  value (merge tags, variables) is a list of values, not actions, and has none.
- The archived rows (and the lifted Suppressions) are a filter of the list, not a place of their
  own: a `DataGrid.ToggleFilter` chip of a hidden column (`archived`, `lifted`) after the other
  chips, which lists them instead of the kept ones. The route's param is `toggleFilterParam`, absent
  or true. Clear filters clears it with the rest, and an empty result is zero results like any
  filter's. A rare look does not take the first place of the toolbar.
- Filters search the whole collection, not the loaded page. A text filter for a known value; a
  single-value filter per property for a few properties; a property filter (a query builder) when
  there are many.
- A list's state is its grid's, and the grid's state is the route's search and the API's query, under
  the same names and in the same shape: the text search is the grid's `DataGrid.GlobalFilter`, the
  `search` param; a filter is a `DataGrid.SelectFilter` chip of a column, picking any of several
  values (the grid's default), the param of the column's id, a list. For a filter on a displayed property, the API
  returns that property on each row. A server filter on related data absent from the row may use
  a hidden column with `accessorFn: () => undefined` solely to register the filter. The toolbar must
  show the active selection and let the user clear it, as for Topics left on Contacts, Broadcasts
  and Automations on Activity, and the identifier on Live events.
  `PagedTable`'s `search` binds the grid to the
  route; a page declares its columns and its chips and maps nothing. Changes start on page one. The
  search comes first at the left edge of the toolbar, then the chips. The search has one width in
  every table, set in the theme (`src/theme.tsx`), and every filter is a chip, a date or a period
  too (`GridSinceFilter`, `GridPeriodFilter`), so the toolbar of a list with no filter set is one row. A filter
  that matches nothing is zero results, not an empty list ("Empty states"). A small catalogue the
  server returns whole (Custom fields) is searched by the grid itself, its text in the route.
- A list shows only the Channels a Contact has a Destination on, and filters them all with one chip:
  a Channel, or any, and the states on it, as Contacts does (`src/pages/contacts/list.tsx`). Neither
  a row nor the toolbar grows with the Channels of the app. The Channel alone narrows nothing, so the
  route holds it once a state is picked.
- A sortable column sorts the whole collection on the server. A column picked anew starts in its
  own direction (a name A to Z, a date the newest first); a second click turns it round. The
  default order is the absent search param, so the plain URL is the list as it first shows.
- Paging clears the selection; so do sorting, a filter, the text search and a change of columns.
- Selection: a header checkbox selects the rows of the page only, and an action applies to those
  rows. With the whole page ticked, the bar may offer to select everything the list's filters match
  ("Select all N"), which an action takes as the filter; an action that cannot looks disabled and
  says so. A change of that many runs in the background: the action says how many it reaches before
  it starts, and its toast says that it goes on. The export of a list with a selection is an action of its bar, not of the toolbar. The actions are in Mantine's `ActionBar` at the bottom of the screen, which stands while a
  row is selected: the number selected, the actions, and a close button that clears the selection.
  A destructive action stands last among them, in view: the bar shows only once rows are picked, and the
  action asks to type how many. A departure from Cloudscape, whose bulk actions are in the table's header: the bar is in view
  wherever the page is scrolled to, and the toolbar keeps its filters.
  An action that succeeded unticks the rows it was sent for, a refused one keeps them. `PagedTable` holds the selection
  (`selection`), and `contacts/list.tsx` with `ContactSelectionBar` is the reference. A bulk
  delete confirms with the number of resources (rule above).
- Errors of an action are a toast (`useNotify`); an error loading the list is the `ApiErrorAlert`
  `PagedTable` shows above the table.
- A chip shows its value and clears it; the grid's `DataGrid.ClearFilters`, after the chips and
  shown while one is set, clears them all and leaves the text search, which its field clears. On a
  narrow screen the grid's toolbar wraps its items onto more rows; none is cut off.
- A feed (Activity, the Audit log, the live events, a Contact's and the workspace's recent activity)
  may filter by what is not a column's value. Its filters are chips of the same toolbar all the same:
  `SelectChip`, `PeriodChip` or `DayChip`, `FilterTextInput` for a text, and a removable pill of
  `ActiveTableFilters` for a filter a link sets.
- An analytics report has no filter reset: its window is its one filter and shows its own value.
  Only a report that is a table (Events, Deliverability, Clicks by link) has Refresh; a chart is
  read, not managed (`ReportBoundary`).
- A table's actions are labelled buttons at the right of its toolbar (`TableToolbarAction`,
  `src/components/TableRefresh.tsx`), a plain Mantine `Button`, never a menu
  ([Global actions](https://cloudscape.design/patterns/general/actions/global-actions/): "Add
  actions as buttons"; Button: icons beside the text only when it is ambiguous; the grid's own
  `DataGrid.ExportButton` is a labelled button too): what acts on the rows (Export CSV, Delete all,
  a destructive one behind its confirmation), then Refresh last, the one icon, an
  `ActionIcon` with its name as tooltip and accessible name (Cloudscape's refresh is an icon
  button as well). A filter reset is shown only while a filter is set. `DataTable` and `PagedTable` draw the one toolbar: search and filters at the left, a slot for the page's own switches (`switches`: Live, machine events), then `tableActions` and Refresh at the right. Pass the list’s `refreshQueryKey` for Refresh, which by default brings the grid's text search; `search` turns the search on or off apart from Refresh. A grid can supply a filter for its records in place of text search (`toolbarFilter`). A grid never builds its own toolbar. Every server-backed grid has Refresh, including embedded
  settings lists and frontend grids; it reloads the displayed query with its current filters and
  page. Creation and import belong to the add control of the page header. A visually hidden polite
  live region announces the last successful refresh. Keep freshness visible on screens where a
  decision depends on it. Rows stay visible during refresh.

`contacts/list.tsx` is the reference list (its header, toolbar, filters and rows), and
`automations/list.tsx` the reference for sorting and the Archived chip: a new list, or one brought in
line, follows them.

## Status and its details

[Status indicator](https://cloudscape.design/components/status-indicator/),
[popover](https://cloudscape.design/components/popover/) and
[tooltip](https://cloudscape.design/components/tooltip/).

- A resource shows one status, a word or two that names its current state ("Failing", "Disabled"),
  never color alone. When two could apply, the one the person must act on first wins.
- Why it is in that state (the reason, since when, the last error) opens in a popover on the
  status, not in a dimmed line under it. The popover is supplementary: the status alone is enough to
  act on. Its text is short, at most about 150 characters, with no links or buttons; a longer
  explanation or an action belongs on the page.
- A tooltip only names an icon, shows truncated text or explains a term. It holds no status
  details and nothing to act on.
- A dimmed line that is not about a status stays: a secondary value (an email under a name, a
  count under a figure) or an instruction.

This is `StatusIndicator` (`src/components/StatusIndicator.tsx`), Cloudscape's own shape: an icon and
the words, underlined with dashes when they open `details`, by click, tap or keyboard. Only the icon
takes the color of the type: Cloudscape colors the words too, but Mantine's colors are too light to
read as text in the light scheme. Its type says what the state means, not how it should look:

- `success`: it works or finished well (Active, Sent, Verified, Enabled).
- `info`: it works, and there is something to know or do (Unpublished changes).
- `warning`: it works badly, or the person has to act (Can't send, On hold, Needs attention).
- `error`: it failed or was refused (Failing, Failed, Suspended).
- `notStarted`: it was never started (Draft, Not connected).
- `pending`: it waits for something outside it (Scheduled, a DNS record to verify).
- `inProgress`: it is running now (Sending, Checking).
- `stopped`: someone turned it off or ended it (Inactive, Paused, Archived, Revoked).

A `Badge` is a label or a category, never a status, as Cloudscape has it: a tag, a type, a permission,
Beta, Built-in, a suppression's reason. A label or a count whose explanation opens in a popover is
`DetailsBadge` (`src/components/DetailsBadge.tsx`), marked with an info icon.

A resource with a draft (ADR 0065) is Draft until it is first published, then Active or Inactive,
and an Active Automation whose send would be held is Can't send, with the reason in its details
(`automations.holdDetails`, one sentence each: the shared `holdReasons` copy is the Broadcast's, with
the action to take, and runs past the popover's length limit above);
unpublished changes above a live version are a detail of that status, not a second one
(`AutomationStatus`, `RuleStatus`, `FormStatus`).

## Charts

[Data visualization](https://cloudscape.design/patterns/general/data-vis/) and its
[colors](https://cloudscape.design/foundation/visual-foundation/data-vis-colors/).

- A line for how figures change over time (`LineChart`). Bars for the amount of each day or category
  (`BarChart`). Stacked bars or areas only for parts of a whole, where the series add up to a total
  that means something (the Contacts created in a day, by source): figures that are not parts of one
  total (sent and clicked, views and closes) are never stacked or drawn as areas, as the fills hide
  each other.
- The value axis starts at zero, which is the default of Mantine's charts: none moves it.
- At most 8 series in a chart. Fewer when they answer different questions: an On-site form's report
  has one chart of what visitors did and one of what came of it.
- Color is never the only way to tell series apart: a chart of two series or more has `withLegend`,
  whose entries highlight their series on hover, and keeps the tooltip, which names each value. Two
  series whose colors read alike get different colors.
- Every chart has an accessible name that says what it draws: it is a `ChartFigure`
  (`src/components/ChartFigure.tsx`), a `figure` with an `aria-label`. A page test finds the chart by
  that name.

The charts are Mantine's (`@mantine/charts`), with their defaults.

## Empty states

[Empty states](https://cloudscape.design/patterns/general/empty-states/).

- **Empty** (no resource exists, or all were deleted) and **zero results** (a filter matches none)
  are two states. Zero results never invites the person to create something: a list passes
  its table (`DataTable`, `PagedTable`) as its empty state, and the table shows zero results itself, the one
  state of both, while its search or a filter is on ("No matching records", and "Clear filter" takes both out of the route).
- A heading that names the state ("No contacts", "No matches"), bold, no end punctuation. A
  description only when it says why it is empty or what to do, below a heading, punctuated as
  "Writing" says, never repeating the heading or the button. What the resource is goes under the
  page's name ("Page header"), never here alone: the empty state is gone with the first record.
- One action, a default-variant button: for empty, the accessible name of the list's add control
  ("Add automation"); for zero results, "Clear filter".
- In Mantine: `EmptyState` (`@mantine/core`) with its `title` and `description`, and the action as
  a `Button variant="default"` inside `EmptyState.Actions`.
- A list with nothing in it (its total is 0, from either state) shows the empty state inside the
  table, under its header, as Cloudscape does: the grid's `emptyState`, with the toolbar above it.
  An analytics report that is empty as a whole shows it centered in the page's free height; an
  empty chart beside other figures keeps the chart's height, its empty state in the middle.
- In code, for a report: `CenteredEmptyState` (`src/components/`). `DashboardShell` stretches the main area to
  the viewport as a column; the page's root `Stack` takes `flex={1}`, and so does every wrapper
  between it and the empty state, or the state stays at the top.
- An error is not an empty state: Cloudscape's empty-states page says to use an alert or a toast.
  (Its table-view page puts a fetch error in an alert inside the table's empty area; `PagedTable`
  puts the same `ApiErrorAlert` above the table. That is a departure, kept because the table keeps
  its place while a refresh fails.)
- An empty value in a cell or a key-value row is a hyphen, not a blank and not `0`. A list of many
  fields that are mostly empty (a Contact's) shows the filled ones and folds the rest behind a subtle
  button that counts them ("5 empty fields").

`PagedTable` takes the anatomy as `collection` (the title of the collection) and `empty`
(`title`, an optional `description`, and the `action` button), and hands it to the grid as its
`emptyState`. A table that is not a `PagedTable` hands its `DataTable` the same.

## Loading

[Loading and refreshing](https://cloudscape.design/patterns/general/loading-and-refreshing/).

- First load of a table is a skeleton with the columns' layout, not a spinner. A spinner is for
  loading more rows or a row's children.
- A query under `QueryBoundary` shows the skeleton, the error and the retry; a refresh keeps the
  current data on screen.
- Another view, page, filter or period keeps the screen as it is, rows or empty state, until the
  next has loaded, then shows it whole: the router's and React's default. The screen never mixes
  two: no rows or empty state of one view under the empty state or figures of another.
- Loading text has no article and no end punctuation ("Loading contacts").

## Errors

[Error messages](https://cloudscape.design/patterns/general/errors/error-messages/).

- Every message says what happened, why when it is known, and what to do. No raw machine text as
  the message. `ApiErrorAlert` shows a title and the API's own message; a development server's
  fault shows under it in `ProblemDebugPanel`, which a production Instance never sends.
- Where it shows: under the field (a field's own), an `ApiErrorAlert` near what failed (a form or
  a section), a toast (the outcome of an action), `AppErrorPage` or a section's boundary (a failure
  of the whole page or of one panel).
- Do not promise what we do not do ("our team was notified" only when something reports it), and do
  not blame the person.

## Unsaved changes

[Communicating unsaved changes](https://cloudscape.design/patterns/general/unsaved-changes/). A
form a person can leave half-typed renders `<form.AppForm><form.LeaveGuard …/></form.AppForm>`
(`LeaveDialog` bound to the form): it covers a link, Back and a closed tab
and names what would be lost. No "don't ask again". It asks while the form is not at its defaults
(`!isDefaultValue`, which `LeaveGuard` reads; `isDirty` stays once a field changed, even typed back)
and no Save is pending: a pending Save carries the changes, and once it succeeds the form is reset
to them.

A modal asks the same question before Cancel, the close button, Escape or a click outside drops its
edits, a form of one field included, and closes at once when nothing changed. It is
Mantine's close guard (`useModalCloseGuard`), which `CloseGuard` (`src/components/CloseGuard.tsx`)
sets: `SaveForm` renders it, so a form in any `Modal` has it, and an input outside a form renders it
itself. A Cancel is `useModalCloseGuard()`, as `FormActions`' is, so that it asks what the close
button asks. A write closes the modal by setting `opened`, which asks nothing. A form in a modal
with a path renders `LeaveGuard` too, for Back and a link, and closes to its list with
`ignoreBlocker`. A form whose answer shows in the same modal (a lookup, a test send, a preview)
saves nothing and says so (`<SaveForm savesNothing>`). A form with another write beside its Save
names the Save (`saving`). Modals stack in one `Modal.Stack` (`src/App.tsx`): the top one alone
takes Escape and the focus.

## Editors

A page that edits a saved resource writes its query, its form, its mutations and its buttons in the
open, with no engine (ADR 0205; the Contact's edit page, `src/pages/contacts/resource.tsx`, the
Rule's with Publish and Revert, `src/pages/rules/resource.tsx`):

- **The query is the form's start.** The page reads the resource with `useSuspenseQuery` under a
  `QueryBoundary`, keyed by the resource's id so that another resource's edit is a form of its own,
  and hands the read to `useAppForm` as its `defaultValues`, as it is. A create starts from the
  create model's defaults; in a modal, its body mounts with the modal, so every opening starts
  blank.
- **A Save blocks.** While the write is pending, `SaveForm`'s fieldset disables every input and
  button inside it. Once it succeeds, the page resets the form to the resource the server answered
  (`form.reset` in the mutation's `onDone`), which makes it clean for `LeaveDialog` and shows what
  the server normalized. The query holds the same answer by then (the QueryClient reads every query
  again before `onDone`, `src/queryClient.ts`): no copy in state, no cache set by hand.
- **An operation is a mutation** (Publish, Revert, Send now, Schedule) with a button of its own,
  disabled while the form is not at its defaults or a write of the page is pending: it acts on the
  stored content, so an edit is saved first. An operation that answers the resource (Revert) resets
  the form to it, as a Save does.
- **The last write wins.** `/ui` ignores the revision a Save carries (ADR 0205), so the form
  sends its values as they are, read revision included: an edit saved by someone else meanwhile is
  overwritten. A list action that writes one field of a row (turning a Webhook on or off) is an edit
  the same way. An operation over what the person was shown (Publish, Send now, Schedule) names the
  revision its review was read on, read just before the confirmation opens (ADR 0205); a refusal
  is a toast, and the QueryClient reads the page again. Revert takes no body. The one Save `/ui`
  compares the revision of is the rename of an Organization, refused like any other write.

A message on email is written in BlockNote with its own controls (ADR 0218): `/` adds a block, the
block handle moves a block and its `+` adds one beside it, the handle's menu acts on the block, the
toolbar over the selected text formats it and inserts links, and `{{` inserts a variable, whose fallback a popover on it sets (ADR 0391). The app
adds beside it only what the editor lacks (a template to start from, the message's style, Preview
and Expand editor), in one row over the sheet, and the preview text as a field of its own; it draws no toolbar
of its own over the editor's.

## Settings

[Page edit](https://cloudscape.design/patterns/resource-management/edit/page-edit/), editing a single
container.

A Workspace's settings page shows its settings and edits them one at a time. No page carries
several Save buttons, and nothing on it is a disabled field.

- A section lists its settings in a Mantine `DataList` as it comes: the label as the term, the value
  as the definition, a value not set a hyphen. A value that is a list (Sending rules' caps and windows)
  is lines of text.
- Beside the value, a pencil (a `subtle` gray `ActionIcon` as high as the value's first line, 20px,
  so it is centered on it) opens the setting's form in a modal, whatever the setting: a line of text
  (the name), a choice from a list, several fields. Its accessible name says the setting ("Edit time zone"), and
  only who may change the setting sees it: anyone else reads the value.
- A setting is what a person changes at once: one field (the name, the time zone), or the fields
  that make one value (a postal address, its country and its lines). Its form holds only those; its
  write sends the read with them changed (ADR 0206), so the other settings go back as they were.
- The modal is titled for the setting; its body mounts with it and starts from the read
  ("Editors"). It ends with Cancel and Save, Save filled. A Save that succeeds closes it with a
  toast and focus goes back to the pencil; a refusal shows under its field and keeps it open.
  Closing it with an unsaved edit asks first ("Unsaved changes").
- What acts on the click or after a confirmation (a switch, a reset, the Engagement tracking
  default, a Danger zone's delete) stays a control of its section and opens no form.
- A task the page offers that is no setting (a Privacy request's lookup, with its result and the
  Export and Erase it leads to) is a button of its section that opens the task in a modal, never a
  form on the page. The modal holds the task's form and its result, and both go when it closes.

A departure from Cloudscape, which edits a container's several properties in one modal: a settings
page is a list of settings that do not depend on one another, so each is edited alone and its
modal holds nothing the person did not mean to change.

## Checklists

An editor whose content is delivered (a Broadcast) shows its settings above the content as a
checklist: a Mantine `Accordion` with one row per setting (Name, To, From, Subject, Send), one row
open at a time. A closed row shows the setting's value as its summary, or what is missing in dimmed
text, and its state as a `light` `ThemeIcon`: a check when it is set, a warning when it is set but
weak (a From without a verified domain), empty when nothing is set. Only an error is `filled` and
red, and the row shows the error in place of its summary, by the rule of a bound field (once a
field shows an error): a checklist that is filled in does not draw the eye from
the content, and a field in a closed row is out of sight. A closed row is hidden, not unmounted
(`keepMounted`), so its fields take the server's refusals; a refused submit opens no row.

## Writing

Every string in the app, a message, a button, a hint:

- Sentence case; proper nouns keep their capitals. No exclamation points.
- A string of one sentence has no end period: a description, a hint, a toast, an alert, an error.
  A string of two or more sentences ends each with one. Headings, buttons and labels have no end
  punctuation. A string shown in one paragraph with another sentence keeps its period.
- Present tense, active voice, an action verb on a button ("Add contact", not "Contact creation").
- No "please", "thank you", ellipses, ampersands, "e.g.", "i.e." or "etc.".
- "Select" or "choose", not "click". "Previous" and "following", not "above" and "below".
- A new string lands in all three languages, English, Russian and Spanish (`src/AGENTS.md`), in the words of
  [`translation.md`](translation.md).

## Not covered

Cloudscape has no pattern for Condition and Automation builders or for the Broadcast flow, and the
AWS-specific parts of it (service dashboards, density, card view, saved filter sets) are not used.
What is settled for those goes here when it is.

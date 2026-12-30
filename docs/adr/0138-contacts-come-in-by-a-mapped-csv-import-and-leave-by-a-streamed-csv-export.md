---
build: [1839, 1840, 1841, 1842, 1843, 1844, 1845, 1846, 1847, 1848, 1849]
---

# Contacts come in by a mapped CSV import and leave by a streamed CSV export

A Workspace moving from another platform brings a CSV of its Contacts, and one leaving takes one away. The API's
batch upsert, the Contact intake, takes up to 1000 rows a call, which is a door for the customer's code and not for
a Member with a file. The app exports one Contact (ADR 0021), streamed with no file kept; its file storage holds
only the Images of a Workspace's image library (ADR 0078).

## Decision

### Import

- **A CSV import in the app is a background job over the Contact intake, run by a Member holding the
  Permission `contacts:import`** (owner and admin by default): an import writes thousands of
  Contacts and records opt-outs that cannot be undone. The file is uploaded and kept in the database
  with its job, then mapped, then previewed, then run: the rows go through the Contact intake in
  order, batch after batch, with progress.
- **The file is UTF-8** (a BOM allowed), its delimiter (comma, semicolon or tab) is detected, it has a header row,
  and an Instance setting bounds its size (50 MiB by default, at most 200 columns). A file that is not UTF-8, or has
  a row of more cells than the column bound, is refused at upload.
- **What it keeps of personal data is short-lived.** The file is deleted when the job ends; the
  refused rows' report is kept with the job until it is downloaded or seven days pass, whichever comes
  first; an upload abandoned before it runs is deleted after a day. An Erasure does not search them;
  the expiry bounds them, and a row still to run may create the Contact again, as any Import may (ADR
  0021).
- **Each column is mapped**: to an alias key, a core attribute, an existing Custom field, a new Custom field whose
  type the Member chooses (a Member's review, so creating one is allowed, unlike the declared-by-use of ingest; it
  needs `custom_fields:manage`), a column of Tags split on commas, a refusal, consent or time column (below), or
  nothing. The Member may also give one Tag to every row, proposed as "Imported" with the date.
- **An import does not run until every column is mapped or set to be skipped**, so a column that says who opted out is
  never left out unseen, and the app knows no other platform's format
  ([[0288-moving-from-another-platform-is-not-the-apps-and-a-csv-import-waits-for-every-column]]).
- **The preview is answered at once**: the first 20 rows as they would be written, ADR 0117's address check
  on those, and over the whole file the rows, the rows with no key, the opt-outs and Suppressions it
  would record, the new Custom fields and the distinct Tags. Whether a row is new to the Workspace is
  not counted: it needs a lookup per row.
- **Each text is read in the format the Member chooses** when mapping, never guessed silently: a date column's
  format, proposed from the sample and required where it is ambiguous; the file's decimal separator; the common
  spellings of a boolean; and a default country for a phone whose row names none.
- **A bad value is dropped, not the row**: a value its field's type cannot read is not stored and is
  reported, and the rest of the row is written, as Identify does (ADR 0072). A row with no alias key
  is refused. A key repeated in the file follows row order: attributes from the last row, keys only
  filled.
- **A blank cell changes nothing**: no import clears a value, which is an edit. Existing Contacts are
  updated by default (keys filled, values given written); a box "only add new Contacts" leaves an
  existing one as it is but for its refusals, which narrow and are always recorded. An import adds Tags and never
  removes one.
- **A row whose keys name two Contacts** is written to the one the keys' rank picks and reported with a warning,
  until ADR 0128 makes it a Duplicate candidate whose door is the import.
- **One import runs per Workspace at a time**; a second is refused while it runs. The job keeps its
  place after each batch of 1000 rows and, after a restart, runs at most that batch again, which the
  intake allows: keys are only filled, Tags only added, refusals recorded once. A Member holding
  `contacts:import` may cancel it: it stops after its batch, what is written stays, the file goes and
  the report is kept.
- **The job acts as the Member who ran it**, named on its Events and its Audit entry; `contacts:import`
  is checked again before each batch, and a Member who lost it, or left, stops the job as a cancel
  does. `custom_fields:manage` and `suppressions:manage` are checked when it is run. The whole job is one
  `contact.import` Audit entry, with its counts, its mapping and the choice of the box below.
- **A Contact the import creates is marked as created by an import**, so years of Contacts brought from another
  platform do not read as new people.

### Consent

- **Whether an imported Contact can be mailed is the Workspace's existing rule.** Marketing email goes only to a
  Verified address while the Workspace asks for one, and a mapped column or the Member's answer for the file says
  whether the addresses are verified ([[0428-marketing-email-goes-only-to-a-verified-address]]). On SMS a
  Confirmation is always required.
- **An import records a Confirmation only through a consent column**, with the provenance `imported`: the Member
  lists the cell values that mean consent, and its wording, source and brand are given once for the import or mapped
  from columns.
- **Refusals from the old platform come in, mapped with care.** A refusal column names its Channel, so its
  Destination is the row's email or phone, and the Member lists the cell values that mean it ("unsubscribed",
  "true"); any other value records nothing. An unsubscribed value records an Unsubscribe, of `broadcasts` or of
  `everything` as the mapping chooses, marked `via: imported`; a bounced or complained value records a Suppression
  of the `manual` reason, which needs `suppressions:manage` and keeps the import as its provenance
  ([[0302-public-events-describe-changes-and-their-outcomes]]). Anyone may narrow consent (ADR 0016, ADR 0121), and
  without this a move from another platform would mail the people who had left it.
- **An imported Unsubscribe cannot be undone**: only the person lifts one (ADR 0121). The preview
  says so beside the count it would record; an imported Suppression can be lifted as any Suppression
  can.
- **An imported refusal acts as any refusal does**: an Unsubscribe of `everything` withdraws the
  Confirmation, an Enrollment's next send is skipped, and only an opt-out of that Automation ends its
  Enrollment (ADR 0081). What the import holds back is its Events as triggers.
- **Engagement tracking consent** (ADR 0120) is a column of its own, `granted` and `denied` by the values the Member
  lists.
- **A refusal and a consent column may each be paired with a time column.** The facts are ordered by the time they state
  (ADR 0154); a time missing, unreadable or in the future is dropped and the fact stamped now.

### What an import starts

- **A CSV import starts nothing by default.** Its Events are history, as a Backfill's are
  ([[0044-history-arrives-as-a-backfill-and-a-live-event-never-claims-to-be-old]]): they enroll no one, fire no Rule,
  record no `contact.score_reached`, end no Enrollment as an exit or goal Event, satisfy no Wait for
  event and reach no Webhook endpoint: importing fifty thousand old Contacts must neither send them a
  welcome series nor flood the customer's endpoints.
- **One history mark on the envelope every Event carries** says so and names the import's job. The consumers read it
  through one predicate, and a static check refuses reading the stored flag elsewhere.
- **A box "treat them as new sign-ups", off by default, lets the Member choose otherwise**: the Events still name
  the job but are not history. No Permission gates Publish today, so the box is gated by `contacts:import` and by
  the choice itself, which is kept on the job, in every install, and on its Audit entry where the Audit log exists.

### The API's batch upsert

- **It is live unless the call says `backfill: true`**, which marks its Events as history (ADR 0044): the customer's own
  code decides for itself.
- **It takes what an import does**: Tags (added by name, created on first use), email consent, recorded as an
  `imported` Confirmation (ADR 0013), and the time a consent fact states. Recording consent lifts no refusal (ADR
  0121); one recorded through a Connection without `mcp:send` carries ADR 0132's mark, as the Contact it is written
  with does.
- **It refuses a Custom field value of the wrong type**, naming the field, as it refuses any other bad value of an
  item: code can correct its item, a Member cannot correct fifty thousand rows, which is why the CSV import drops
  instead.
- **A call is one `contact.import` Audit entry.**

### Export

- **A CSV export of Contacts is a streamed download in the app**, as one Contact's is (ADR 0021): a Segment's
  Contacts, the ones selected in the Contacts list, or all of them, with the columns the Member chooses, read
  through a cursor and written as it is read, with no job and no file kept. It needs `contacts:export` and is
  audited (ADR 0022). It is not on the external API or MCP: a Connection's `contacts:export` reaches the one-Contact
  export only, and a copy for a warehouse is a Warehouse feed (ADR 0417).
- **A one-time link starts the download**, bound to the session and good for a minute, so the browser streams the
  file to disk. The refused rows' report downloads the same way. A file is UTF-8 with a BOM and comma-delimited.
- **Its columns include each Channel's state**: may receive, needs confirmation, opted out (its scopes and time) or
  suppressed (its reason), with the Confirmation's provenance and time, beside the alias keys, core attributes,
  Custom fields and Tags. A Workspace that leaves takes its refusals with it, so its next platform does not mail the
  people who left; that is what keeps the data the Workspace's own. The state is one set-based read beside Send
  eligibility, which the consent history (ADR 0141) reads too, so the two never disagree.
- **The export's headers are the import's mapping targets.** An import maps a header it knows by
  itself, so a Workspace's export brings its Contacts, Tags, fields and refusals into another one, its
  Confirmations as `imported`. An opt-out of a single source, which means nothing in another
  Workspace, comes back as nothing; `everything` and `broadcasts` come back as they were.
- **A cell is written so a spreadsheet cannot run it.** A value beginning with `=`, `+`, `-`, `@`, a
  tab or a carriage return is written with a leading apostrophe; most of these values are untrusted
  (ADR 0132). So is each of those characters after a semicolon, a tab or a line end inside a value: a
  spreadsheet whose list separator is a semicolon begins a cell there. The same rule holds for every CSV the app
  writes: one writer does it, and a static check refuses writing CSV anywhere else.

## Considered options

- **Parsing the file in the browser and posting batches.** A large file ties the import to an open
  tab; a job finishes on its own.
- **Refusing a row for one bad value.** One malformed birthday would lose a whole Contact.
- **Imported Contacts starting Automations, as the API's do.** The common import is a list of people
  who signed up long ago.
- **Leaving opt-outs out of the export.** The next platform would mail everyone again.
- **An export job with a file to fetch later.** The app would keep a file of personal data; a stream is how its other
  exports work.
- **Mapping any non-empty value of a status column to an opt-out.** A column that mixes states would
  opt a whole list out for good.

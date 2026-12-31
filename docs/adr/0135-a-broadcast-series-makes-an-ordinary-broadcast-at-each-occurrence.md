---
build: [4444]
terms: [Broadcast series, series issue]
---

# A Broadcast series makes an ordinary Broadcast at each occurrence

A Broadcast is a one-off send: authored, scheduled once and sent once. A digest built from a blog's feed is a
send that repeats on a schedule, and today it is a new Broadcast authored by hand each week. An Automation is
the wrong home for it: it would enroll the whole audience at every occurrence (ADR 0126).

A Broadcast pins its Segment's version when it is scheduled
([[0316-a-segment-keeps-a-version-of-its-condition-for-each-edit-and-every-use-pins-one]]) and freezes its
Recipients when it sends. An Automation, a Rule and an On-site form are Versioned definitions, changed only by
Publish, and Publish is send-class (ADR 0065).

## Decision

### A series is a Versioned definition

- **A Broadcast series holds a Channel, an audience, Message content, an Integration, a schedule and a feed.** The
  audience is a Segment; all Contacts is one with no conditions
  ([[0149-a-broadcasts-audience-is-chosen-explicitly-and-counted-before-it-is-armed]]). A series is a Versioned
  definition: an edit writes a draft, Publish makes it live and is send-class (`broadcasts:send`, and `mcp:send`
  over MCP, ADR 0016), Revert drops the draft, Deactivate stops its occurrences and Archive retires it once
  nothing of it is sending. An issue in flight when it is deactivated finishes, as a Broadcast does.
- **Publish is refused while the series' From is on no verified Sending domain**, its own From or else its
  Integration's ([[0233-a-send-starts-only-from-a-verified-sending-domain]]).
- **Publish pins the Segment's version in the live version**, as Schedule does for a Broadcast, and each issue
  inherits the pin. A later edit of the Segment changes no series until it is published again, so a
  `segments:write` edit, which an agent holds by default, cannot change who an unattended send reaches (ADR
  0132). The editor says when the Segment has a newer version.
- **At each occurrence it makes an ordinary Broadcast, an issue, and sends it.** The issue copies the version's
  content as its one Variant, so it is never a Split test
  ([[0152-a-broadcast-tests-its-variants-on-a-share-and-sends-the-winner-to-the-rest]]), renders its feed items
  once and keeps them, so a Recipient deferred by its Sending window (ADR 0134) gets the same issue. From then
  on it is a Broadcast like any other: its Recipients, Send eligibility, Cancel, report and figures. It cannot be
  edited, since the series is what is edited.
- **The schedule is weekly or monthly**: chosen weekdays at a time (all seven make it daily), or a day of the month
  at a time, where a day the month lacks is its last day. It is read in the Workspace time zone, with the calendar
  rules of ADR 0126 for a time skipped or repeated by daylight saving. Occurrences run only forward from the moment
  the series became active.
- **An occurrence that cannot send now is skipped and counted, never queued or sent later**: while the previous
  issue is still sending (two issues back to back are worse than one missed); while a Hold stops the Workspace or
  the series' Integration, so an issue made under a Hold does not go out stale when it lifts; and when the app
  was down and comes to it more than an hour late. An issue whose rendered content breaks its Channel's length
  limit (SMS, Telegram) is skipped too, since every message of it would fail. So is one that finds, reading its
  rows under their lock, a row it needs already discarded
  ([[0140-a-write-that-arms-live-use-refuses-a-row-already-discarded]]).

### A series sends as `broadcasts`, or under its Topic

- **What stops a Broadcast stops an issue**: an opt-out of `everything`, of `broadcasts` or of the series' Topic
  ([[0276-a-topic-is-an-optional-sending-source-over-several-senders]]). Its unsubscribe link carries the Topic when
  there is one, else `broadcasts`. A Workspace that wants
  readers to leave the digest alone gives the series a Topic. So every `broadcasts` opt-out applies to a new
  series, and a series cannot be used to reach people who left the Workspace's Broadcasts.

### Content from a feed

- **A series names one feed**: RSS, Atom or JSON Feed, at an https URL. At each occurrence the feed is read through
  the SSRF-hardened client Webhooks use, with a timeout and a size limit.
- **An item is new when the series has not seen it**, by its id (the item's `guid` or `id`, else its link). An issue
  takes the newest new items up to the count the series sets, and every new item, the ones over that count included,
  is marked seen when the issue is made. A skipped occurrence marks nothing, so its items go into the next issue.
- **The first Publish that names a feed marks every item it holds then as seen**, so the first issue carries what
  appears after it, not years of archive. A later Publish with the same feed marks nothing: fixing a typo does not
  drop the items that wait for the next issue.
- **No new item skips the occurrence**, and so does a feed that cannot be read or parsed, which is also an item of
  Needs attention: an old issue is never sent again for want of a new one.
- **What a feed holds is data, never template.** Its text is inserted as values the template prints, never parsed
  for merge tags, escaped, and its HTML is reduced to a safe subset (ADR 0132).
- **Its links and images are sent as the feed has them.** Whoever controls the feed controls what the next issue
  links to, and no person looks at an issue before it goes. The editor says so beside the feed's address. An issue
  makes no host known (ADR 0132), since no person confirmed that send.

### Reports

- **Each issue has the report of a Broadcast.** The series lists its issues by date with their figures, and the
  occurrences it skipped with the reason: an issue still sending, a Hold, no new item, a feed that could not be read,
  an outage.

## Consequences

- A series' Segment and Integration are in Definition use, as an Automation's are, and an active series is Live
  use of its Integration and of its From's Sending domain
  ([[0140-a-write-that-arms-live-use-refuses-a-row-already-discarded]]).
- A feed that was taken over can put a stranger's link into an issue. The customer guards the feed as they guard
  their site.

## Considered options

- **An Automation with a schedule.** It enrolls every Contact at each occurrence, with the state of
  Enrollments for a send that has none.
- **A series without a feed**, sending the same content each time. A repeated letter is rare, and a Broadcast or an
  Automation on a date covers it.
- **Making a draft Broadcast at each occurrence for a person to finish.** It is a reminder, not a series; a
  Workspace can keep an editorial calendar elsewhere.
- **A Sending source of its own for each series**, inside `broadcasts`, with a line on the Preference page. A Topic
  already lets a person leave one subject, and a second scope beside it would be one more rule in every opt-out.
- **Approving the hosts a feed links to at Publish**, and dropping links to any other. It protects against a feed
  that was taken over, but each new domain a blog links to would vanish from the digest until someone publishes
  again.
- **Cancelling one occurrence ahead.** Deactivating the series does it.
- **Sending an occurrence late after an outage.** The next one carries its items.
- **Reading the Segment live at each occurrence.** A Segment edit, open to an agent by default, would
  change an unattended send's audience with no Publish.
- **Sending the last items again when the feed has none new.** Readers get the same issue twice.
- **A schedule in each recipient's time zone.** A hand-made Broadcast may have one
  ([[0157-a-broadcast-may-be-scheduled-for-a-local-time-in-each-recipients-zone]]); an issue is armed for a
  moment until a local time is asked for here.

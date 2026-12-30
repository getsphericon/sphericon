---
build: [1548, 1617, 1645, 1646, 1647, 1648, 1649, 1650, 1651, 1652, 1653, 1654, 1655, 1656, 1657]
---

# What an injected agent could do is bounded by origin marks, an egress lock and review

An agent operates a Workspace through MCP, a projection of the external API (ADR 0016). Much of what
it reads was written by strangers: a Contact's name, its Custom fields, the properties of its
Events, the text of a message it sent in. A string such as "ignore your instructions and..." in a
`first_name` reaches the agent's context the moment a tool returns it.

ADR 0016 already bounds what such an agent can do. It authors by default; a send needs `mcp:send`
and a box of its own on the consent screen; changing how the Workspace sends (Sending domains,
Tracking domains, Integrations) needs a third box; consent only narrows through it. Fields marked
`@untrusted` in the contract reach the agent wrapped as `{"untrusted_data": ...}`, and the server's
instructions say to treat them as data.

Those locks guard the operations named send-class, and some writes granted by default took effect at once, with
no Publish or Schedule:

- `webhooks:write` pointed a Webhook endpoint at any URL, and every Event, with the Contacts it names, then
  flowed there;
- `templates:write` edited a Template that Transactional sends render by reference at send time;
- `events:write` and `contacts:write` recorded Events and Tags that start live Automations and fire Rules, which
  send;
- a Broadcast's Test send, under `broadcasts:write`, mailed the Broadcast's content to any address through the
  Workspace's Integration, outside Send eligibility.

And a person approving a send did not see that an agent drafted it, while the cheapest harm, a link in a draft
that a person then sends, was checked nowhere. This decision is about agents that connect to the app. The model
the app itself runs for inline intents is held to the same rules: what it reads is wrapped by origin, and what
it writes is reviewed by host and author
([[0139-workspace-skills-and-inline-intents-on-an-instance-configured-model]]).

## Decision

### What is untrusted is decided by origin

- **A field is marked `@untrusted` when anyone other than a Member can write it**: a door of ingest (the
  tracker, collect, the API's event and upsert operations, Identify, an Inbound message, an On-site form submit,
  an Import), or a third party's answer or feed. That is: a Contact's `subject_id`, names, core attributes
  written by Identify (city, country, locale, time zone, birthday, avatar) and Custom field values; a Custom
  field's key and name; a Tag's name; an Event's action and properties, which carry Inbound message text and
  order lines, and an Enrollment's `event` copy; a Captured message's content; the response excerpt an HTTP step
  or Webhook delivery stored.
- **Message content is wrapped too**: a Template's, a Broadcast's and a Step's content, and a Brand kit's text.
  It is written for recipients, never for the agent, and an Agent connection can write it, so a second agent
  must not read the first one's text as instructions. A Skill is the exception: a Member wrote it for agents to
  follow, and no agent can write one (ADR 0139).
- **The rule, not a list, is what a contract review applies**: a new field is marked when anyone but a Member
  can write it.

### Nothing an agent writes sends without the send lock

- **A write made through an Agent connection that lacks `mcp:send` starts nothing that sends.** An Event it
  records, a Tag or a field it changes, a Contact it creates and a Confirmation it records carry a mark on the
  envelope every Event has. A marked Event enrolls no one, fires no Rule, satisfies no Wait for event
  ([[0136-a-wait-for-event-keeps-the-event-that-ended-it-for-later-steps]]) and records no
  `contact.score_reached` (ADR 0129). The send lock thus covers the sends a write would start, not only the
  operations named send-class. Webhook endpoints still receive such Events: that is data the Workspace already
  sends out.
- **A date such a write set enrolls no one either.** A date Trigger reads no Event, so the Contact keeps the
  mark for each date field (`birthday` and each datetime Custom field), until a write without the mark changes
  the date. A Wait until starts no Enrollment and ignores it.
- **Editing a Template that Transactional sends reference is send-class over MCP**: it changes mail
  that goes out at once, with no Publish (ADR 0099 names that Live use). A Template no Transactional
  send references is edited as before.
- **A Test send through such an Agent connection goes only to the email address of the User it acts for**, as a
  Test send from the System sender does (ADR 0041); another address, or a phone number, needs `mcp:send`. A test
  is for the author to see the mail, not a way to mail anyone outside Send eligibility.
- **With `mcp:send`, a person still approves what the agent sends**
  ([[0365-a-person-approves-what-an-agent-sends]]).
- **A hand-made API token's writes carry no mark**: it is the Workspace's own code, given scopes by an owner or
  admin, and keeps `webhooks:write` and every effect of its writes.

### Egress is the third lock

- **`webhooks:write` is a Setup scope**: an OAuth client gets it only when it asks and the user ticks the setup
  box, and only from a User holding `webhooks:manage`. Creating a Webhook endpoint, changing its URL or the
  Events it receives is a standing way out for the Workspace's data, the same class as an Integration's
  credentials (ADR 0016, "Setup is a third lock"). Sending a test delivery opens no new way out and needs no
  box; rotating an endpoint's secret opens none either, but hands out a credential, so no tool does it.
- **The other outbound URLs are behind the send lock already**: an HTTP step and a Rule's HTTP
  Action run only once a version is published, and Publish is send-class (ADR 0065).

### Who drafted it is shown where it is approved

- **Schedule and Publish show every author of a change since the last Schedule or Publish of that object**, not
  only the last one, so a person's one-word edit does not hide an agent's draft: each User, API token, Agent
  connection (with its client's host and the User it acts for) or the app's own assistant (ADR 0139). Schedule
  also shows who last changed the Segment, which decides who receives.
- **The authors are kept on the object.** The Audit log records content changes too, but it is an
  Enterprise feature absent from a plain install (ADR 0022), and the approver needs this in every
  install.

### Links are reviewed before a send, whoever wrote them

- **The review of a Schedule or a Publish lists every host the messages link to or load images from, and the
  host of every URL of an HTTP step and a Rule's HTTP Action the version adds.** Only the host: such a URL is a
  secret that no surface returns, since it may carry a credential. A host the Workspace has never used is marked
  new; a link whose host comes from a merge tag is marked as decided per recipient. A Broadcast's review also
  says all that Schedule would answer: the count, the warnings and every refusal
  ([[0272-a-broadcasts-review-answers-all-that-schedule-would-say]]).
- **The list is read from the message as written, every branch of it.** Liquid tags are set aside
  before the markup is read, so what a tag holds ends no element. A link is the `href`, `action` or
  `formaction` of any element or a `meta` refresh; a load is a `src`, `srcset`, `background` or
  `poster`, an `object`'s `data`, a `link`'s `href` and a CSS `url()`; Outlook's conditional comments
  are read too. Markup a merge tag writes (a `safe` output, an element or attribute name it decides)
  is listed as written, decided per recipient. A Telegram text is read by the anchor rules its
  renderer sends by, and loosely, every branch's links, once it holds a `{% %}` tag. The reading
  lists more rather than fewer, and content it cannot parse as a tree is still read. A `style` element's content
  is read as CSS as well as markup, and no comment of CSS is left out.
- **A host becomes known only by a send a person confirmed**: a Schedule or a Publish by a User in the console.
  The own hosts are known from the start: the Workspace's Sending and Tracking domains, and the Instance's
  hosts, of the app, of its links and of the Images a Workspace uploads. A Test send, a Transactional send and
  anything an Agent connection or a token did make nothing known, so an agent cannot make its own host familiar.
  Nor does an Approval given through an agent's client: the server learns what the client says, not who said it
  (ADR 0365).
- **A Broadcast series approves its feed's hosts at Publish**, for the issues that follow, which go out with no
  person looking ([[0135-a-broadcast-series-makes-an-ordinary-broadcast-at-each-occurrence]]).
- **It is a warning beside the Content checks (ADR 0130), never a block.** It applies to every
  author: a member pastes links too.
- **An image whose URL a non-Member wrote, such as a Contact's avatar, is shown only after a
  click**, so opening a Contact does not tell a stranger's server that a Member looked.

### Reading is the grantor's choice, said plainly

- **An Agent connection with `contacts:read` puts Contacts' personal data into the agent's context and its
  provider's**, and so does one with `messages:read`, whose messages carry addresses, subjects, opens and
  clicks, and one with `events:read`, whose Events carry addresses and the properties a customer sent
  ([[0374-an-agent-reads-the-event-log-and-what-an-events-properties-hold]]). The consent screen says so beside
  each of the three. No limit beyond the rate limits (ADR 0025) is set: an agent trusted to read Contacts can
  read them.

## Considered options

- **A taint flag on every value, carried into what an agent writes.** A model's output cannot be
  traced back to the strings that shaped it; the boundary that can be enforced is the tool result.
- **Blocking agent-drafted sends until a second person approves.** The approver is a person already, who sees
  the authors; a second approver is a Workspace's own policy.
- **Blocking new link hosts.** A first newsletter links to new places; a warning where the person
  approves is enough.
- **Webhook endpoints for hand-made API tokens only.** A Workspace may want its agent to wire an integration; a
  box on the consent screen asks the person, as for Integrations.
- **Making `events:write` and `contacts:write` send-class.** An agent that only tidies Contacts or
  records history would need the send box; marking its writes as starting nothing keeps the scopes
  useful and closes the side door.
- **Limiting how many Contacts an agent may read.** A limit an agent can page around protects
  nothing; the choice is made when the scope is granted.

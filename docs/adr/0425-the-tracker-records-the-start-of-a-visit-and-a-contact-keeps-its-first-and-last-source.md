---
build: [4389, 4390, 4391, 4392, 4393, 4532]
---

# The tracker records the start of a visit, and a Contact keeps its first and last source

## Context

A marketer asks which ad, search or link brought a customer. The app cannot say. The standard snippet starts the tracker
and sends no `page.view`: a site has to call it. UTM parameters are read only by the display rules of on-site forms. And
"Contact source" already means something else: how the record came to exist.

## Decisions

### The visit

- **The tracker sends `visit.started` by itself**, a System event, under the same Tracker consent as any other. A site
  configures nothing. Pages stay the site's to report: one Event for each page would multiply the Events table for an
  answer that needs only the entry.
- **A visit starts** when the browser had no activity for 30 minutes, when the page is entered from another site, or when
  its address carries a campaign other than the visit's.
- **It carries the entry page's origin and path, the referrer's origin and path, the `utm_*` parameters and the click IDs**
  (`gclid`, `gbraid`, `wbraid`, `msclkid`, `fbclid`, `ttclid`). The rest of a query is dropped, since it may hold a token
  or an address.
- **A site writes the paths of its own addresses**, which may hold a token or a name, with a function it gives `init`.
  Every address of the site the tracker keeps or sends goes through it, before it is stored. It changes the path only: the
  origin, the campaign and another site's referrer are what the source is found from. When it fails the path is `/`, and
  the visit still counts.
- **An Event source's `page` counts as a visit** by the same rules, read on the server from its URL and referrer.

Building it settled the following:

- **The visit comes through `/collect/events` like any Event**, and is the one System action taken there. The server
  keeps only the parts above, whoever sent it, and records no visit that the Visitor's last one goes on with, so two tabs
  opened at once count once. A forged one does no more than any Event of the public key: it is history, a count in
  Conditions and a webhook, and starts no Rule or Automation.
- **An entry from the visit's own referrer goes on with the visit.** In an Event source's pages a reload, a second tab and a
  single-page app, whose referrer stays the entry's, cannot be told from a second click on the same page of the other
  site.
- **Consent given later sends the entry as it was.** Until then the entry is only in the page's memory. After a refusal
  the page counts from the new consent on.
- **For an Event source, activity is a page or any Event of its Visitor.** An Event that names the Contact alone may come
  from the customer's server and says nothing of a browser.
- **What a person does keeps a visit on and brings none back.** An Event after a pause of 30 minutes, from a tab left
  open, says nothing of the visit before the pause, and the next page starts another.
- **In the tracker a reload and a step back or forward are no entry** once the browser has counted a visit or was reset:
  they repeat the address and the referrer of an entry made before, so after a pause they start a visit with neither,
  while before the first visit, as when a consent tool reloads the page, the entry counts in full.
- **A move inside a single-page app is no entry** either, and after a pause starts a visit with no campaign and no other
  site's referrer.
- **A page loaded ahead counts once it is shown.**
- **`reset()` ends the visit.** The next page starts one of the new Visitor by its own entry, so the campaign that brought
  the person who signed out is not credited with the next one.
- **Live events keep a visit as it is stored**, not as it was sent, also one that is refused.
- **The forms count their own visit**, by the 30 minutes alone. A return from a payment or a sign-in page is an entry here,
  and there it must not make a new person a returning one or open a form closed until the next visit.

### The source

- **The server names the kind of a source**, so a better rule applies to the past as well: `paid_search`, `paid_social`,
  `paid_other`, `organic_search`, `organic_social`, `email`, `message` (a Broadcast or an Automation of this Workspace),
  `ai_assistant`, `referral`, `direct`. UTM decides first, then a click ID, then the referrer. `gclid`, `gbraid`,
  `wbraid`, `msclkid` and `ttclid` prove an ad; `fbclid` does not, for Meta adds it to unpaid links too: alone it says
  `organic_social`.
- **A `utm_source` with no `utm_medium` does not say whether it was paid for**, so beside the click ID of an ad it is that
  ad. A UTM of no word we know leaves the answer to the click ID and the referrer, and with neither it is a `referral`.
- **A visit is a message's by the click recorded just before it**: a click of the same Contact, on a link of a Broadcast or
  an Automation, at most 5 minutes before the visit and with no other visit between them, whose link leads to the same
  site and carries every campaign parameter the visit has. The server records the click before it sends the person on, and
  only when the person's Engagement tracking consent allows it, so the match needs nothing from the site, works for Event
  sources as well, and is not made for a person who refused. A click is a person's here as in every report: one that
  looks like a machine's brings nobody. A click through iCloud Private Relay counts as a machine's
  ([[0160-a-tracked-links-identity-token-binds-only-an-anonymous-visitor]]), so the visit it opens is `email` when its
  address or its referrer says so, and `direct` otherwise.
- **A referrer that is a search engine, a social network or an assistant rules a click out unless the visit enters on the
  page the link leads to or carries the link's own campaign**, so a click made while the person is on the site does not
  claim an arrival from a search on another page after it, and a webmail that opens links through its company's search
  site takes no visit from the message. A webmail's referrer, and that of a messenger
  the Workspace sends to, may be a message's.
- **The search engines, social networks and AI assistants are known by Matomo's published lists**, kept in the repository
  as they are.
- **`direct` is a visit with none of these. No visit and no lead seen is `unknown`**: an import, the API, a refused
  consent.
- **A payment or a sign-in page is no source.** Left out by themselves are a built-in list, the domain of the
  page entered with its subdomains, and the sites the Workspace lists for its Link identity tokens
  ([[0160-a-tracked-links-identity-token-binds-only-an-anonymous-visitor]]). The Workspace lists any other, such as its
  shop.de beside its shop.com. The website of a Brand kit is not taken: it may be a page on a social network. Such an
  entry continues the visit before it, whatever campaign its address carries, and a Contact with no other entry has the
  source `unknown`. A change of the hosts in the two lists finds the sources of every Contact again, and ends the search
  a change before it began.
- **A lead from an ad platform's form is a source too**: it names its campaign with no visit. Its kind is the ad of the platform
  it names (`paid_social` for Facebook and Instagram), `paid_other` while the integration does not say where the ad was
  shown, and the unpaid kind when the platform says that no ad led to the form.
- **The campaign's ID is `utm_id`**, its readable name `utm_campaign`. The console gives a suffix to copy for Google Ads,
  Meta Ads, Microsoft Advertising and TikTok Ads.

### On the Contact

- **A Contact has a first and a last source.** The first is its earliest visit seen, a direct one included. The last is its
  latest that is not direct; direct only when there is nothing else.
- **They are derived from the Events and rebuilt from them.** Identify stitches earlier visits, and the sources are found
  again. They are kept beside the Contact, so a list, a Condition and the export read them without its history, and
  each time they may have changed a job finds both from the Events, never from the ones kept: the order in which Events, an
  Identify, a Merge, a deletion of clicks after a refusal of tracking and an Erasure of a former address arrive changes nothing. No caller sets them. A visit comes from the public collect key, so a source is a claim: it decides no access and
  no money.
- **A Merge finds them again from the Events of both Contacts**
  ([[0128-two-contacts-of-one-person-are-merged-by-a-deliberate-act]]): the first of whoever came first and the last of
  whoever came last, whichever of the two is kept. The kept ones of the Contact that goes are deleted with it, and the
  preview shows the Events that move, not the sources they will give.
- **Both are read** on the profile, in Conditions, in the external API, in the export and in the Warehouse feed.
- **A Condition reads an unknown Source, and a part a Source does not give, as a missing value**
  ([[0247-a-custom-field-test-is-two-valued-and-typed-by-the-field]]): every comparison fails, "is not" included, and
  "is not set" and a negated group hold. `direct` is a kind like the others.
- A Condition judged once for one Contact (a Rule's, a Branch's, a Wait for event's) finds that Contact's Sources
  first when it reads one, since the job of the Event that asks and the job of the Sources run in no order
  ([[0235-a-rule-or-trigger-of-an-order-event-runs-after-the-order-is-recorded]] refused the same race for Orders).

### The name

- **Contact source becomes Created via** (`created_via`) in the glossary, the contracts and the console, and **Source**
  means where a person came from. The contracts change in place. The column keeps its name, `source`: during an upgrade
  and after a rollback two releases read it, and a rule of consent depends on it.

## Considered options

- **Path patterns in place of a site's function**, which cannot say every site's rule.
- **Leaving a page out**, which loses the campaign that brought the person.
- **Send every `page.view` by default**, as analytics tools do. Rejected for its volume; the entry answers the question.
- **Keep one source, the first.** It says who brought the person and not what brought the purchase.
- **Call the unknown direct**, as most products do. It hides how many people refused tracking or were imported.
- **Name the kind in the browser.** A wrong rule would stay in the data for good.

- **Mark the link instead of matching the click**: the redirect would add the Broadcast to the address. It would tell the
  site and every third party on it which message brought the person, become one more permanent parameter
  ([[0036-paths-embedded-in-sent-mail-and-customer-sites-outlive-a-major]]), pass to whoever the link is forwarded to, and need the list of the Workspace's sites
  that [[0160-a-tracked-links-identity-token-binds-only-an-anonymous-visitor]] needs.

## Consequences

- Sources come from `visit.started` and from the leads of ad platforms. The upgrade finds none for the Contacts there
  already ([[0200-until-1-0-a-migration-keeps-no-data-of-earlier-releases]]): one gets its sources, the earlier Events
  included, with its next visit, Identify, lead or Merge, or with a change of the hosts left out. A `page.view` gives none.
- A person who moves between the site's subdomains may get a visit too many, which changes no source.
- A click changes no source when it starts no visit (the person is on the site already) or when its link reaches the site
  through another site's redirect. A click by a mail scanner starts no visit of the person, and a forwarded link's visit is of somebody else.
- A visit of a Transactional message is an `email` or what its address says: it is of no Broadcast or Automation.
- A person who refuses tracking has the source `unknown`, and nothing tries to guess it.
- Multi-touch models can be added later over the same Events
  ([[0215-facts-are-kept-and-a-visitor-nobody-identified-is-forgotten]]).

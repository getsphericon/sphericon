---
status: accepted
build: [4389, 4390, 4391, 4392, 4393]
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
  `ai_assistant`, `referral`, `direct`. UTM decides first, then a click ID, then the referrer. `gclid` and `msclkid` prove
  an ad; `fbclid` does not, for Meta adds it to unpaid links too.
- **`direct` is a visit with none of these. No visit seen is `unknown`**: an import, the API, a refused consent.
- **A payment or a sign-in page is no source.** The Workspace lists the referrers to leave out, beside a built-in list, and
  the site's own domains are never one. Such an entry continues the visit before it.
- **A lead from an ad platform's form is a source too**: it names its campaign with no visit.
- **The campaign's ID is `utm_id`**, its readable name `utm_campaign`. The console gives a suffix to copy for Google Ads,
  Meta Ads, Microsoft Advertising and TikTok Ads.

### On the Contact

- **A Contact has a first and a last source.** The first is its earliest visit seen, a direct one included. The last is its
  latest that is not direct; direct only when there is nothing else.
- **They are derived from the Events and rebuilt from them.** Identify stitches earlier visits, and the sources are found
  again. No caller sets them. A visit comes from the public collect key, so a source is a claim: it decides no access and
  no money.
- **Both are read** on the profile, in Conditions, in the external API, in the export and in the Warehouse feed.

### The name

- **Contact source becomes Created via** (`created_via`) in the glossary, the contracts and the console, and **Source**
  means where a person came from. The contracts change in place. The column keeps its name, `source`: during an upgrade
  and after a rollback two releases read it, and a rule of consent depends on it.

## Considered options

- **Send every `page.view` by default**, as analytics tools do. Rejected for its volume; the entry answers the question.
- **Keep one source, the first.** It says who brought the person and not what brought the purchase.
- **Call the unknown direct**, as most products do. It hides how many people refused tracking or were imported.
- **Name the kind in the browser.** A wrong rule would stay in the data for good.

## Consequences

- Sources are known from the release on; earlier only for a site that sent `page.view` with its URL itself.
- A person who moves between the site's subdomains may get a visit too many; #4391 leaves out the site's own domains.
- A person who refuses tracking has the source `unknown`, and nothing tries to guess it.
- Multi-touch models can be added later over the same Events ([[0215-facts-are-never-deleted-by-age]]).

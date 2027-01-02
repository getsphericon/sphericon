---
build: done
---

# A Visitor goes on between the Workspace's sites in the fragment of a link

> Builds on [[0093-the-tracker-waits-for-storage-consent-when-asked]],
> [[0160-a-tracked-links-identity-token-binds-only-an-anonymous-visitor]] (the list of sites),
> [[0359-the-visitor-cookie-is-the-sites-not-the-hosts]] and
> [[0425-the-tracker-records-the-start-of-a-visit-and-a-contact-keeps-its-first-and-last-source]].

## Context

A company may have its site on one domain and its app on another. The browser shares neither a cookie nor
`localStorage` between them, so the app starts a new Visitor, and a Contact who signs up there has the
company's own site as the Source instead of the campaign that brought them. Listing the site as an Excluded
referrer takes the wrong Source away and does not bring the right one.

## Decisions

- **The link carries the Visitor id and the moment of the click in its fragment**, which reaches neither a
  server's log nor a referrer. The tracker of the second site takes it out of the address before it reads the
  address for anything else, whatever the consent, and leaves the rest of the fragment.
- **It is good for 2 minutes**, from the click to the opening of the page. Both are read from the clock of one
  browser, so no server takes part. An older one, one from the future and a malformed one start a new Visitor.
- **The sites are one list of the Workspace, "Your sites", which its Link identity tokens read too**
  ([[0160-a-tracked-links-identity-token-binds-only-an-anonymous-visitor]]). It is a setting of its own on the Website
  page, listed and kept whether the tokens are on or off. The same sites are never a Source, so the entry on the second
  site changes none. The link must be `https` and name a listed host exactly. The configuration the tracker loads
  names them, so the list is public.
- **The second site takes a Visitor only when a listed site is on its own domain.** Anyone can write a link with an
  id in it, and a Workspace that lists no sites has nothing to hand over.
- **Each site asks for its own consent.** Without it on the first site the link stays as it is. On the second the id
  waits in the page's memory for a grant, and a refusal or `reset()` drops it. The consent is not handed over.
- **A browser that has a Visitor on the second site keeps it.** A new campaign of the first site is then not the last
  Source of that person.
- **A Visitor that belongs to a Contact is handed over too.** It is the same browser, and the tracker is not told whom an
  Identify bound.
- **The tracker writes the address as the link is followed**, after the page's own handlers, and then puts the link's own
  back: a page left open hands over a fresh moment, a copied link carries nothing, and the site's code sees no id in its
  links. `withVisitor(address)` is for a button that navigates from code, and for a link whose handler stops the event or
  prevents the navigation. "Open in new tab" of the link's menu is left alone, since the same menu copies the link.

## Considered options

- **The query of the link**, as Google Analytics does. It reaches the server's log and every referrer after it, and
  stays in the address when a page has no tracker.
- **An id signed by the server**, which nobody could make up. Each click would wait for an answer, or the page would hold
  a token that is stale when it was left open. It would prove only that some browser had asked for it: whoever wants a
  link that carries their own Visitor can ask as well.
- **Replacing the Visitor of the second site.** The Events of the one that goes would stay with nobody, and a link would
  move a known person's browsing to another Contact.
- **Forms that submit to another domain** (left for later).

## Consequences

- Whoever opens the address within 2 minutes, before the page has cleaned it, shares the Visitor, and is taken for
  its Contact if it has one. A link made on purpose can do the same to a browser with no Visitor on that domain: what
  that person does then is the Visitor's, and a claimed Identify binds it if it is anonymous. Such a browser sees the
  forms shown to the Contact and none of its data, which takes a proven Identify
  ([[0171-an-identify-through-the-collect-key-is-a-claim-until-the-customers-server-proves-it]]).
- The page sees the whole fragment until the tracker starts. The tracker then sends the browser to the link's own
  fragment again, so that it scrolls there and a router that reads the fragment hears of it.
- A page without the tracker keeps the id in its address.
- While the tracker refreshes its configuration, about once a minute, it has no permission it can rely on
  ([[0296-the-browser-refreshes-tracker-consent-and-on-site-forms-together]]), so a link followed in that moment
  hands nothing over. So does one on a page whose configuration cannot be loaded.
- **Safari may keep the cookie of the second site for 24 hours only.** WebKit
  [says](https://webkit.org/tracking-prevention/) that it caps a cookie a script makes on a page reached by a decorated
  link at 24 hours. Whether it takes this link for such a one was **not checked in Safari**. If it does, a
  person who comes back to the second site by themselves a day later is a new Visitor there, until an Identify or
  another link from the first site.

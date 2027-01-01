# @sphericon/analytics

The browser tracker of Sphericon. It gives each browser a visitor id, sends page views and the
events you track to your instance's `/collect` API, and binds the visitor to a contact when you
identify them.

It comes in two forms:

- **`t.js`**, the script your instance serves. Paste the snippet from the workspace's
  **Settings → Data sources → Website**; nothing to install.
- **A module** you import into your own front end, built with a bundler (Vite, webpack, Next.js and
  the like).

The package is not published to npm yet. Use `t.js`, or install the module straight from GitHub with
pnpm (npm cannot install a package from a directory of a Git repository):

```sh
pnpm add "github:getsphericon/sphericon#path:packages/analytics"
```

Installed from GitHub it is TypeScript source, which your bundler compiles. A server that renders your
pages has to compile it too: `transpilePackages: ['@sphericon/analytics']` in Next.js,
`ssr: { noExternal: ['@sphericon/analytics'] }` in Vite. The package on npm will be JavaScript.

The [tracking guide](https://getsphericon.com/docs/guide/tracking) explains identify, identity
tokens, link identity tokens and the `/collect` API in full.

## The script

The snippet on **Settings → Data sources → Website** already carries your collect key and the
host to send to. It starts a command queue on `window._spq`, so commands work before `t.js` has
loaded:

```js
window._spq = window._spq || []

// Record something the visitor did
_spq.push(['track', 'viewed_pricing', { plan: 'team' }])

// Tell Sphericon who the visitor is
_spq.push(['identify', { email: 'ada@example.com', subjectId: 'user_42' }])

// The person signed out: start a new visitor
_spq.push(['reset'])
```

The **Website** page supplies one snippet with the Workspace's collect key and tracking endpoint.
The script loads from the Instance's Form host (`SPHERICON_FORM_URL`, or `SPHERICON_APP_URL`
when unset). Tracking requests go to the Workspace's serving Tracking domain, or to the Instance's
tracking origin (`SPHERICON_TRACKER_URL`, or `SPHERICON_APP_URL` when unset).

If the customer site uses a Content Security Policy, allow the Form origin in `script-src` and
both the Form and Tracking origins in `connect-src`. Authorize the inline installation stub with the site's nonce
or hash. The SDK loads as long as the browser can reach the Form origin. Tracking delivery also
requires access to the tracking origin.

A plain tag can supply the same settings through its attributes:

```html
<script
  async
  src="https://forms.example.com/t.js"
  data-collect-key="YOUR_COLLECT_KEY"
  data-collect-url="https://t.example.com"
></script>
```

`window.sphericon.withVisitor(address)` writes an address for
[another site of yours](#two-domains-of-one-company).

To report consent before the script loads, queue the site's decision with
`window._spq = window._spq || []; _spq.push(['setTrackerConsent', 'granted'])` or use `'denied'`. Once loaded,
`window.sphericon.getTrackerConsent()` reads the effective choice and
`window.sphericon.onTrackerConsentChange(callback)` subscribes to changes. The
subscription returns an unsubscribe function. You can continue to queue decisions
or call `window.sphericon.setTrackerConsent(state)` directly.

### Showing a form from site code

For a form configured with the manual trigger, dispatch the following event after the SDK
loads the form rules. The form must still pass its audience, page and schedule rules.

```js
window.dispatchEvent(new CustomEvent('sphericon:show-form', { detail: 'FORM_ID' }))
```

To inspect a live form on any page that loads the SDK, open the page with
`?sph_form=FORM_ID`. This preview bypasses display and audience rules. It does
not submit answers or record a form event.

## The module

```ts
import { identify, initTracking, reset, track, trackPageView } from '@sphericon/analytics'

initTracking({
  collectKey: 'YOUR_COLLECT_KEY',
  baseUrl: 'https://sphericon.example.com',
})

trackPageView({
  path: location.pathname,
  url: location.href,
  title: document.title,
  referrer: document.referrer,
  locale: navigator.language,
})

track('add_to_cart', { course: 'typescript', price: 49 })

await identify({ email: 'ada@example.com', subjectId: 'user_42', traits: { firstName: 'Ada' } })
```

| Function                                                            | What it does                                                                                                                    |
| ------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------- |
| `initTracking({ collectKey, baseUrl })`                             | Starts the tracker once; later calls do nothing. `baseUrl` is the instance's origin or its Tracking domain, without `/collect`. |
| `track(action, properties?)`                                        | Queues an event. Events are sent in batches shortly after and when the page is hidden.                                          |
| `trackPageView({ path, url, title, referrer, locale })`             | Tracks a `page.view` event. Call it on load and on every client-side navigation.                                                |
| `identify({ email?, phone?, subjectId?, identityToken?, traits? })` | Binds the visitor to a contact. With an `identityToken` signed by your server it is proven, without one it is a claim.          |
| `reset()`                                                           | Call on sign-out: forgets the identity token and starts a new visitor id.                                                       |
| `withVisitor(address)`                                              | The address with the visitor in it, for a button that opens [another site of yours](#two-domains-of-one-company) from code.     |
| `telegramStartLink()`                                               | A Telegram start link for the current visitor, or `null` when the workspace has no default Telegram bot.                        |

An order event such as `Order Completed` sent from the browser is an ordinary event: it can start an
automation, but orders and revenue are read only from what your server reports.

To change the address of a person whose `subjectId` the token signs, sign the new `email` (or `phone`)
in the `identityToken`: the contact takes it and its opt-outs follow it. Without a token an identify
never replaces an address.

Every function, its parameters and the fields of its types are in the
[browser SDK reference](https://getsphericon.com/docs/sdk/analytics/), generated from this
package's doc comments.

Browser calls made before `initTracking` can use the same `_spq` queue as the script.

### Server-side rendering

The SDK is safe to import during server-side rendering: on the server every call does nothing. Start
it in the browser, from an effect or a client entry.

## Two domains of one company

A browser shares no cookie between `acme.example` and `acme-app.example`. List both under **Your sites** in
**Settings → Data sources → Website**, and load the tracker with the same collect key on both: a person who
follows a link from one to the other stays the same visitor, so the campaign that brought them to the first
is their source when they sign up on the second. The list works whether link identity tokens are on or off, and
anyone can read it, since the tracker loads it in the page.

Links need no change. As one is followed, also into a new tab, the tracker adds the visitor id and the
moment to its fragment (`#sph_vid_…`), and the tracker of the other site takes them out of the address at
once and leaves the rest of the fragment. For a button that navigates from code, write the address as
the person leaves:

```js
location.assign(window.sphericon.withVisitor('https://acme-app.example/signup'))
```

- Only an `https` link to a listed host gets it. Each host is matched exactly, so list `www.acme-app.example` on its
  own. Subdomains of one site share the visitor already.
- It is good for 2 minutes from the click. After that the address carries nothing, and a new visitor starts.
  Whoever opens the address sooner, before the page has cleaned it, is taken for the same visitor.
- Each site asks for its own [consent](#tracker-consent). Without it on the first site the link is unchanged. On
  the second the visitor waits in the page until consent is given there, and a refusal or leaving the page
  drops it. Either way the second site starts a new visitor, and the campaign of the first is not its source.
- A browser that has a visitor on the second site keeps it.
- A link whose click handler calls `preventDefault()` or `stopPropagation()`, "Open in new tab" of the link's menu, and a
  form that submits to the other site hand nothing over. For the first, use `withVisitor`.

## Masking a path

A path may hold a secret or a name: an invitation link, a password reset link, a customer's ID. Give the
tracker a `maskPath` function in the configuration of `init`, and it writes the path of your addresses
before anything is stored or sent.

```ts
initTracking({
  collectKey: 'YOUR_COLLECT_KEY',
  baseUrl: 'https://sphericon.example.com',
  maskPath: (url) => url.pathname.replace(/^\/invitations\/[^/]+/, '/invitations/:token'),
})
```

With the script, the same function goes into the `init` command. Queue it before `t.js` runs: in the
snippet it belongs in the `init` that is there, and with a plain tag that has attributes, in a command
of its own above the tag.

```js
window._spq = window._spq || []
_spq.push(['init', { maskPath: (url) => url.pathname.replace(/^\/reset\/.*/, '/reset') }])
```

- It is called for an address of your own site, its subdomains included: the address and the referrer of
  a visit, the page and the entry referrer of a form's observations and responses, and `url`, `path` and
  `referrer` of `trackPageView`. It is given the address to write as a `URL`, which in a single-page app
  is not always the current page's. In a browser that refuses every cookie the tracker cannot tell where
  your site ends, so it is also called for every host that shares the last two labels of your page's.
- It changes the path only. The origin, the campaign parameters, the click IDs and another site's referrer
  stay as they are, since the [source](https://getsphericon.com/docs/guide/tracking) of a contact is found
  from them.
- When it throws, or returns no path that starts with `/`, the path is `/`, the visit is still recorded and
  the error goes to `reportError`. A path with a query or a fragment counts as none.
- A page cannot be left out: write it as `/`, or do not load the tracker there.
- A form's display rules read the page's real address. A rule about the entry referrer reads the kept one,
  so for a page of your own site it sees the masked path.
- It does **not** cover the properties of `track`, the page title, or other scripts of the page, which
  still read the real address. Events stored before it was set are not rewritten, nor is the referrer a
  visit already under way has kept.

## Tracker consent

Report the choice from your consent manager on every page. To wait for a decision, queue
`window._spq = window._spq || []; _spq.push(['setTrackerConsent', 'pending'])` before the script initializes. Module users can
call `setTrackerConsent('pending')` before `initTracking`.

- `granted` permits tracking, Identify and Telegram linking.
- `pending` pauses the tracker and preserves the Visitor cookie and durable queue.
- `denied` clears the Visitor cookie, queued Events and identity tokens on the browser. A later
  grant starts a fresh Visitor and server history is preserved.

Track and Identify calls made before a grant, or after a refusal, are discarded.

The tracker refreshes the workspace's consent setting about once a minute while the page is visible.
Calls made under a grant while it waits for the answer, or in a hidden tab, are held in page
memory, at most 100 with the oldest Events dropped first. They are sent, each Event with the time of
its call, once the refreshed setting still permits tracking. A withdrawal drops them, and so does
leaving the page. A form submitted meanwhile waits up to 5 seconds for the answer, and is sent without the
Visitor if none permits it.
`getTrackerConsent()` reads `pending` after a refresh that failed, until one succeeds.

Read the current permission with `getTrackerConsent()` and subscribe to changes with
`onTrackerConsentChange(callback)`. Call the returned function to unsubscribe.

## What it stores and sends after consent

- A first-party `sph_vid_<collect key>` cookie with the Visitor id, kept for a year.
- Events it could not send yet in `localStorage` (`sph_q_<collect key>`), at most 100, the oldest dropped first.
  They are retried with backoff, honouring `Retry-After`, and sent on the next page load.
- Each event carries a `clientEventId`, so a retried batch counts once.
- Each batch carries the time it was sent, which corrects a browser clock that is wrong, and the name
  and version of this library.
- The start of each visit, a `visit.started` event the tracker sends by itself. A visit starts after 30 minutes without
  activity, on an entry from another site, and on an address with another campaign; further pages of it send nothing.
  It carries the origin and path of the entry page and of the referrer, the `utm_*` parameters and the click IDs
  (`gclid`, `gbraid`, `wbraid`, `msclkid`, `fbclid`, `ttclid`). The rest of the query and the fragment are dropped in the
  browser, and a path of your site is written by [`maskPath`](#masking-a-path) if you give one. When consent comes later on the page, the entry is sent as it was. Once a visit
  was counted, a reload and a step back or forward are no entry. A page the browser loads ahead counts once it is shown,
  and `reset()` ends the visit.
- The current visit in `localStorage` (`sph_visit_<collect key>`): its latest activity, and the campaign and the referrer
  above. A refusal removes it, and `reset()` leaves only a mark that a visit ended.
- `identify` is retried for up to half a minute while the instance cannot take it.
- `identify` also sends the browser's time zone and language, which fill a contact that has none.

## Working on the package

The collect client under `src/generated/` is generated from `openapi/collect.openapi.json` by
`mise run generate`, and so is `api.typedoc.json`, the reference the documentation site renders,
from the doc comments of `src/index.ts`; never edit them by hand. `pnpm build:tracker` at the repository root builds
`dist/t.js`, the script the instance serves.

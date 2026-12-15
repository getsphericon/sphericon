# @sphericon/analytics

The browser tracker of Sphericon. It gives each browser a visitor id, sends page views and the
events you track to your instance's `/collect` API, and binds the visitor to a contact when you
identify them.

It comes in two forms:

- **`t.js`**, the script your instance serves. Paste the snippet from the workspace's
  **Settings → Tracking**; nothing to install.
- **A module** you import into your own front end, built with a bundler (Vite, webpack, Next.js and
  the like).

The package is not published to npm yet. Use `t.js`, or install the module straight from GitHub with
pnpm (npm cannot install a package from a directory of a Git repository):

```sh
pnpm add "github:getsphericon/sphericon#path:packages/analytics"
```

The [tracking guide](https://getsphericon.com/docs/guide/tracking) explains identify, identity
tokens, link identity tokens and the `/collect` API in full.

## The script

The snippet on **Settings → Tracking** already carries your collect key and the host to send to. It
starts a command queue on `window._omq`, so commands work before `t.js` has loaded:

```js
window._omq = window._omq || []

// Record something the visitor did
_omq.push(['track', 'viewed_pricing', { plan: 'team' }])

// Tell Sphericon who the visitor is
_omq.push(['identify', { email: 'ada@example.com', subjectId: 'user_42' }])

// The person signed out: start a new visitor
_omq.push(['reset'])
```

A plain tag works too, configured by its attributes:

```html
<script
  async
  src="https://sphericon.example.com/t.js"
  data-collect-key="YOUR_COLLECT_KEY"
  data-collect-url="https://sphericon.example.com"
></script>
```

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
| `telegramStartLink()`                                               | A Telegram start link for the current visitor, or `null` when the workspace has no default Telegram bot.                        |

To change the address of a person whose `subjectId` the token signs, sign the new `email` (or `phone`)
in the `identityToken`: the contact takes it and its opt-outs follow it. Without a token an identify
never replaces an address.

Every function, its parameters and the fields of its types are in the
[browser SDK reference](https://getsphericon.com/docs/sdk/analytics/), generated from this
package's doc comments.

Every function is safe to import during server-side rendering: on the server it does nothing.
Calls made before `initTracking` wait in the same `_omq` queue the script uses.

## What it stores and sends

- A first-party `om_vid` cookie with the visitor id, kept for a year.
- Events it could not send yet in `localStorage` (`om_q`), at most 100, the oldest dropped first.
  They are retried with backoff, honouring `Retry-After`, and sent on the next page load.
- Each event carries a `clientEventId`, so a retried batch counts once.
- `identify` also sends the browser's time zone and language, which fill a contact that has none.

## Working on the package

The collect client under `src/generated/` is generated from `openapi/collect.openapi.json` by
`mise run generate`, and so is `api.typedoc.json`, the reference the documentation site renders,
from the doc comments of `src/index.ts`; never edit them by hand. `pnpm build:tracker` at the repository root builds
`dist/t.js`, the script the instance serves.

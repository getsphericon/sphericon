# @sphericon/node

A typed client of Sphericon's external API (`/api`) for your server: upsert contacts, record
events, send transactional email and everything else the API offers. Every function is generated
from the OpenAPI document of the API, so its names and types follow the contract.

The package is not published to npm yet; install it straight from GitHub with pnpm (npm cannot
install a package from a directory of a Git repository):

```sh
pnpm add "github:getsphericon/sphericon#path:packages/node"
```

Put `<commit>&path:packages/node` after the `#` to pin a commit. The package ships TypeScript
source, so run it through a bundler or a runtime that runs TypeScript from dependencies (tsx, Bun,
Deno). Node's own type stripping skips files under `node_modules`.

## Set it up

Create an API token in the workspace's **Settings → Developers** with the scopes your server needs,
such as `contacts:write` and `events:write`. Keep it on the server. Then give it to the client once,
at startup:

```ts
import { configure } from '@sphericon/node'

configure({ token: process.env.SPHERICON_TOKEN! })
```

The client calls `https://api.sphericon.app`. **If you host Sphericon yourself, give it your
instance's HTTPS API URL**: `/api` on the app's address, or the root of the API's own host if it has
one. Without it your requests, with the data in them, go to `api.sphericon.app`:

```ts
configure({
  token: process.env.SPHERICON_TOKEN!,
  baseUrl: 'https://crm.example.com/api',
})
```

`configure` also makes every call send `Sphericon-Version`, the API version this package was
generated against, so an instance that upgrades does not change what your server is answered.

## Call the API

Each operation of the API is one function named after it: `contactsBatchUpsert`, `eventsCreate`,
`emailsSend`, `segmentsList` and so on. A call returns `{ data, status, headers }`. For an HTTP
refusal, `data` contains RFC 9457 Problem Details. The response headers include `Sphericon-Version`
and, when the server asks for a retry, `Retry-After`.

```ts
import { contactsBatchUpsert, contactsList, eventsCreate } from '@sphericon/node'

await contactsBatchUpsert({
  contacts: [{ email: 'ada@example.com', subjectId: 'user_42', firstName: 'Ada' }],
})

await eventsCreate({
  events: [
    {
      action: 'Order Completed',
      subjectId: 'user_42',
      properties: { order_id: '1001', total: 27.5, currency: 'USD' },
    },
  ],
})

const { data, status, headers } = await contactsList({ page: 2, pageSize: 50 })
if (status !== 200) {
  console.error(data.detail, headers.get('Retry-After'))
}
```

The request and response types of every operation are exported too, such as `UpsertContactsInput`
and `eventsCreateResponseSuccess`.

## Reference

- [Node SDK reference](https://getsphericon.com/docs/sdk/node/reference/): every function and
  type of this package, generated from its doc comments.
- [API guide](https://getsphericon.com/docs/guide/api): tokens and scopes, ids, pagination,
  batches, errors.
- [API reference](https://getsphericon.com/docs/api/): every operation, its parameters and its
  answers. The function of an operation is named after its `operationId`.
- [Tracking guide](https://getsphericon.com/docs/guide/tracking): server-side events, backfill, orders
  and revenue.

## Working on the package

`src/generated/` is generated from `openapi/external.openapi.json` by `mise run generate`; never
edit it by hand. `src/transport.ts` supplies the configured URL, token and API version.

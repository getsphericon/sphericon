---
status: accepted
build: [4334, 4335, 4336, 4337]
---

# Every outside service that does not send is an Integration, in one section with one page for its account

Amends [[0297-settings-group-provider-uses-by-task]] (the settings menu and what Data sources holds),
[[0259-a-docs-link-a-release-carries-answers-for-good]] (where the guide of a Provider is registered) and
[[0348-every-add-has-an-address-and-a-search-param-never-picks-the-screen]] (the addresses under `data-sources/platforms`
and `ad-platforms`). Builds on [[0319-the-app-has-no-code-for-a-particular-provider]],
[[0335-one-catalog-for-all-external-providers]] and
[[0402-an-ad-audience-holds-the-people-of-a-segment-version]].

## Context

No platform is written into the app, but the kind "Ad platform" was. It came with a settings entry, a list, a catalog
and a page of a Connection of its own, which do what those of a store do. The app asked "a Data source or an Ad
platform?" to decide whether an account can be connected, how it is checked and where a link to it leads. A Warehouse
feed ([[0417-a-warehouse-feed-writes-a-workspaces-data-into-the-customers-own-database]]) would have been a third kind:
a database that only takes data is neither.

The split by direction also cuts one account in two. An ad service that supplies leads and takes audiences was
connected in two places and had two pages.

Of 13 marketing tools that sync ad audiences, ten connect the ad account in the same section as their other services.
None has a section for ads and warehouses alone. Most set up sending apart, as we do.

## Decisions

### The section

- **Settings has one section, Integrations, for every outside service that does not send**: stores, CRMs, ad platforms,
  customer data platforms, databases. Ad platforms goes as an entry. Sending providers stays as it is.
- **Data sources keeps what is the customer's own**: the website, the mobile app, their backend, the HTTP API, forms and
  CSV import. Its catalog ends with a link to Integrations, for whoever looks for a store there.
- **The list has a row for each service in use**, with how many Connections it has, its state and what it does here
  (imports, events, ad audiences, a warehouse feed). A row of a service with one Connection opens that Connection.
- **The catalog is grouped by the Category in the manifest and has a search.** What a service does is a label on it and
  never a group, so a service that works in both directions is found once.
- **The catalog is the second tab of the section**, `settings/integrations/catalog`, beside the services in use, and no
  dialog: it is long, it is browsed, and a choice leaves for the page of the service. The header's
  Add on the first tab opens it. Who may not manage Integrations has no such tab.
- **A customer data platform is here too**, though it is connected by Keys and has no Connection. A service that is only
  a guide to the HTTP API is in the catalog and not in the list, since it has no state to show.

### The page of a Connection

- **A Connection that does not send has one page**, whatever it is for: its account, its check, its pause and deletion,
  then a block for each Capability in use. A new Capability adds a block and no page.
- **An Ad audience is still managed on its Segment.** The page of the Connection shows the audiences with their state,
  each linked to its Segment. The statement of ADR 0402 is about the people of the Segment, so it is made there.
- **The addresses** are `settings/integrations`, `settings/integrations/$providerId` and
  `settings/integrations/$providerId/connections/$connectionId`. The last is a page and no longer a dialog. The old
  addresses go with no redirect ([[0330-every-url-follows-resource-routing]]).
- Permissions do not change.

### No kinds in the code

- **One rule says whether an account can be connected and checked**: its Provider authorizes by OAuth or has an account
  schema, and does not send. One that sends and also gives data or takes Ad audiences is connected and checked for those
  too. The rule is read from the manifest in one place. A flag in the manifest would repeat what is there and could
  contradict it.
- **The guide of a Provider is taken from its manifest** when it is a page under `getsphericon.com/docs/integrations/`.
  Another address is not shown. `links.json` lists no Provider. It had to, and a Provider missing from it lost its guide
  in the console without a word, against ADR 0319. The integrations module checks that each guide answers. The site keeps
  these pages for good, as it keeps every Docs link.

### Words

- **Integration is the outside service, and Sender is what the app sends through.** Until now an Integration was the
  sender, though the settings already call it a sender, and the site lists stores and ad platforms as integrations.
- **The console and the glossary change now, the contracts and the code later (#4333).** Until then `/api` says `integration` for a
  Sender. Renaming it changes every SDK and gains nothing for this section.

## Considered options

- **One entry for what takes data: ad platforms and warehouses.** The smallest change, but a service that works in both
  directions stays in two lists, and no marketing tool we looked at does it.
- **One section for everything, sending included.** An account that sends has senders, domains and setup steps, which a
  store has not, and it is set up at another moment.
- **Call the section Connections.** Nothing would need renaming, but a customer data platform has no Connection, and
  people look for "Integrations".
- **Leave Ad platforms and give warehouses an entry of their own.** Each new thing the app can do with an account would
  bring an entry, a list, a page and another branch in the code.

---
status: accepted
build: [3414, 3421, 3422, 3423, 3424, 3425, 3426]
---

# Orval generates the console client

> Applies [[0091-ui-patterns-follow-cloudscape-rendered-in-mantine]] to API clients and
> [[0331-each-surface-owns-its-transport-contract]] to their generation.

The console needs the same operation in a route loader, a page and a browser test. Maintaining
a separate factory for each consumer duplicates parameters and creates opportunities for cache
keys to diverge. Changing a generator is costly because these imports reach every screen.
Choose Orval 8 for its generated Fetch calls, TanStack Query options and hooks, Zod schemas and
MSW handlers. Use their documented interfaces directly.

## Generation

TypeSpec still produces OpenAPI. Generate each surface independently from its document.
Use Orval's `tags-split` layout for React Query and MSW, with models shared within that surface
and reusable Zod schemas. Give Orval the project package metadata and tsconfig so that it
targets the installed Query version and emits imports NodeNext can resolve. Use the generator's
exact optional settings for Zod and mock data. Check generated code with the project's strict
TypeScript settings. No `@ts-nocheck`, edits to generated code or scripts rewriting the output.

Prefer the built-in Fetch client with `forceSuccessResponse` enabled and
`includeHttpResponseReturnType` disabled. Ordinary successes yield the data. A failed HTTP
response raises an error with `status` and the parsed body in `info`. A download that needs a
filename can retain its headers. Treat a network error or an unreadable response as a failure
even when it has no parsed body. Avoid a second SDK or an adapter reproducing an older client.

The generated Zod schema validates the form. TypeScript checks calls and the server validates
all requests. Generating a second validation pass in the transport would repeat the form's work
and still leave the server responsible for every other caller.

## Tests

Use generated MSW handlers and response factories. Supply deterministic values for every
property the scenario depends on. A test that needs a refusal, a custom status or headers can
use an ordinary MSW handler with the generated URL. Scope handlers to their surface so a Staff
request cannot be satisfied by a site fixture. Check the generated client and handlers together
under the project's actual compiler and browser test setup.

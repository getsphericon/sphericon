---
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

### Which interface an operation needs

Site and Staff mark a POST that changes no state with `@effect("read")`. The same decorator
implementation emits `x-effect` for the external API, whose own enum and MCP checks stay there.
Orval's `isQuery` generates queries for GETs and for the POST reads that screens observe as
data. The rest stay imperative. Keep that choice, infinite scrolling and Suspense in the
console. A page number alone says nothing about how a person moves between pages.

The output transformer sets `retry: false` on POST queries. Sharing an in-flight request by
key gives no guarantee that the server can execute it twice. A Connection check stores the
Provider's answers. Keep its explicit query override and the screen's refresh policy.
For a JSON download, a declared `Content-Disposition` tells the generator to keep the headers.

## Tests

Use generated MSW handlers and response factories. Supply deterministic values for every
property the scenario depends on. A test that needs a refusal, a custom status or headers can
use an ordinary MSW handler with the generated URL. Scope handlers to their surface so a Staff
request cannot be satisfied by a site fixture. Check the generated client and handlers together
under the project's actual compiler and browser test setup.

Check both messages of a mocked exchange after MSW serializes the response. Use OpenAPI
to select the media types and required browser-visible headers for the actual status,
including redirects and 304. Validate JSON with Orval's generated schemas and check file
contents in the tests that understand their format. A test can exempt one deliberately malformed
response. Keep checking its request. The browser reports violations at teardown so handling
an error in the UI cannot hide them.

Run `mise run check:console-contract` in CI with the generated code. A Site integration test
passes real responses from the Go server to the generated Fetch client and Zod in Node.
Topic writes cover a creation, a name conflict and an empty update. A page of Segments
exercises the nested Condition variants. A streamed Contact export must retain its
filename and decode as a complete document. Keep these checks out of the production client.

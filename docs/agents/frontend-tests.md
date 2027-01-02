# Writing a frontend test

What a test may assert is set by the review rules ([10 to 12 and 14](../../REVIEW.md#tests))
and "Tests select the entities they expect" in [CODING_STANDARDS.md](../../CODING_STANDARDS.md). This
page is how to meet them in Vitest, in the order the choices come up.

The reference is [`send.test.tsx`](../../src/pages/broadcasts/email/send.test.tsx): copy its shape.

## 1. Decide whether the test is needed

Write a test where this code can be wrong while the types, the contract and the shared mechanisms stay
silent. Take the first row that fits:

| What the change has                                                                                   | The test                                                                             |
| ----------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------ |
| Looks: layout, color, icons, wording, which figure stands where                                       | None. Change it and look at it                                                       |
| A shared mechanism: refusals at fields, the leave guard, pending, paging, confirmation, cache refresh | One test on the mechanism, none on the pages that use it                             |
| An action that cannot be undone: a send, a deletion, an erasure, an opt-out                           | One UI test per action: nothing before the confirmation, then exactly what was shown |
| A decision of this screen alone: a condition builder, a canvas, an import, a sign-in step             | A logic test for the rule, one UI test for the path                                  |
| A plain create, rename, archive, filter or read                                                       | None                                                                                 |

- That a page opens, is accessible and asks for nothing its person may not read is held for every route
  at once by `src/everyPage.test.tsx`, with generated data and empty lists: a page needs no such test.
- A refusal is tested on a page only when the page handles it in its own way. The server can refuse for
  any number of reasons, and `src/forms/forms.test.tsx` holds how a form shows one.
- A path that only the real server and mail can prove is a journey, and there are few: `journeys/AGENTS.md` says when.
- A bug fix gets a test when its cause fits a row that has one. A wrong label does not.
- Before you delete a page's test as a repeat, find the mechanism's own test and name it. When there is
  none, write it first.

## 2. Logic test or UI test

Name the decision the test protects, then find where the code makes it.

| The decision                                                             | The test                                                         |
| ------------------------------------------------------------------------ | ---------------------------------------------------------------- |
| A value computed from values: a rule, a schema, a format, a request body | `*.test.ts` on the function, one `test.each` row per combination |
| The same, but written inside a component                                 | Move it to a function in a `.ts` file, then test it there        |
| The same, but in a hook                                                  | `*.test.ts` with `renderHook` from `vitest-browser-react`        |
| A critical path of a person through a page: fill, confirm, save, recover | `*.test.tsx` that renders the page                               |

A page whose logic has its own test needs one UI test per path, not one per combination: the UI test
shows that the page uses the logic, and the logic test holds the cases.

A `*.test.ts` file runs in Node. One that needs the DOM, the MSW worker or `src/i18n.ts` (every
`renderHook` does) is listed in `BROWSER_LOGIC` in `vite.config.ts`.

## 3. Mount and answer

- A page: `renderWithRouter(<Page />, routeMount(Route, params))`, which mirrors the route's ancestry;
  `withSearch` adds a search. Where the page sent the person is `router.state.location`: its `pathname` is compared with
  `routePath(OtherRoute, params)`: no address is joined by hand (`no-url-joined-in-ts-tests`).
- A component that reads no route: `renderWithProviders(ui)`. Guards and layouts with the pages in
  them: `renderApp(path)` with `appShell()`.
- The API: `worker.use(...)` with the generated `get*MockHandler`. A request with no handler fails the
  test. What every test of the file reads and none is about goes in `beforeEach`; the answers a test is
  about stay in the test.
- Records: the generated factories, `get<Schema>Mock({ ... })` from
  `src/generated/{site,staff}-orval/factories/index.faker.ts`. Name only the fields the result depends on,
  and never assert a value the test did not name. The seed is fixed (`src/test/seed.ts`), so every run
  fills in the same values; a test must still pass with another seed. A generated record has nothing wrong
  with it: a hold, a suspension or a refusal is there only when the test names it (`quietProperties` in
  `orval-browser.ts`). A factory knows the shape and not the sense: when fields must agree (a sent
  Broadcast and its date), name them together. A record whose fields agree the same way in many tests (a
  Rule and its publication decision, a Provider and its Channels) has a builder over the factory in
  `src/test/payloads.ts`, which names only those fields.
- Everything in a test is in English ("Tests are in English" in
  [CODING_STANDARDS.md](../../CODING_STANDARDS.md)).

For Site and Staff, the worker checks path and query parameters, request and response media
types and bodies, and the status and required response headers declared in OpenAPI. Orval's
Zod schemas check JSON. A refusal uses the error schema of its surface. This includes
handwritten handlers. The test fails even if the page handles the error.

Supply realistic IDs and complete response records. A download needs its declared
`Content-Disposition`. A logo answers with a PNG on 200 or no body on 304, with `ETag` and
`Cache-Control` in either case. Use the generated URL with an MSW handler when the generated
handler omits a required header. The worker leaves file bytes to the upload and download
tests and `Set-Cookie` to the server tests, since the browser hides it from JavaScript.

When testing a broken server response, wrap just that response in `malformedResponse` from
`src/test/mockContract.ts`. The request is still checked. Use a normal refusal for an API error.

The fakes that a test would otherwise write by hand:

| The test needs                                       | Helper in `src/test/`                   |
| ---------------------------------------------------- | --------------------------------------- |
| The bodies the page sent                             | `recording(bodies, answer)`             |
| An answer by a request's parameter, or one per retry | `answerOf(map, key)`, `inTurn(...)`     |
| A refusal by the Site, or by Staff                   | `siteRefusal(...)`, `staffProblem(...)` |
| To act while a request is pending                    | `requestGate()`                         |
| A record whose revision moves with each write        | `revisioned(record)`                    |
| The page to read its data again                      | `readAgain()`                           |

## 4. Find the element

Use the role and the accessible name, scoped to its region (`dialog.getByRole(...)`). When a name is
also a part of another one, add `exact: true`. `.first()` and `.nth()` are for a test whose subject is
the order. When no role or label reaches the element, extend the locators as `getBySetting` does
(`src/test/settings.ts`): the result still retries, and a `querySelector` does not.

## 5. Wait for the result

| What is checked                                                   | Assertion                                     |
| ----------------------------------------------------------------- | --------------------------------------------- |
| What the page shows                                               | `await expect.element(locator).toBeVisible()` |
| A value that changes after an action: a location, recorded bodies | `await expect.poll(() => value).toEqual(...)` |
| A value that is already final: a function's result                | `expect(value).toEqual(...)`                  |

Read the value inside the `expect.poll` callback, so that each attempt sees the current one. A plain
`expect` right after a click reads the page before it has reacted. For behavior driven by a timer, use
fake timers and check both sides of the deadline.

## 6. Check an absence

`not.toBeInTheDocument()` passes on the first attempt that finds nothing, so right after a render it
may pass while the page is still loading: whether it catches the element depends on how fast the
answer comes. Before it, wait for the moment the element would have been there:

- The page shows its data: first assert something that arrives with the same answer.
- The page has nothing to show for it (a read that fails, a late answer that must change nothing):
  `await idle()` (`src/test/queryClients.ts`), which resolves once no read or change is running.

```tsx
const { screen } = await renderWithRouter(<TeamPage />, MOUNT)

await expect.element(screen.getByRole('cell', { name: 'Pat' })).toBeVisible()
await expect.element(screen.getByRole('button', { name: 'Invite' })).not.toBeInTheDocument()
```

`getByRole` skips a hidden element, so its absence does not show that the element was removed. If the
difference matters to the person, assert the one that is meant.

## 7. Before you hand it over

1. **See it fail.** Break the decision in the code, run the test, and check that it fails on the
   assertion that names the behavior. Then restore the code. Change the looks too (a color, the markup): the
   test must still pass.
2. **Run the file**: `pnpm exec vitest run --project logic <path>`, or `--project ui <path>`. For a
   test with timers, pending requests or an absence, add `--repeats 9`.
3. **Read each assertion as the person using the page**: what would they lose if it failed? An
   assertion with no answer goes ([presentation assertions](presentation-assertions.md)).

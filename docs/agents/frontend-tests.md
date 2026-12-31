# Writing a frontend test

What a test may assert is set by the review rules ([10 to 12 and 14](../standards/review-rules.md#tests))
and "Tests select the entities they expect" in [CODING_STANDARDS.md](../../CODING_STANDARDS.md). This
page is how to meet them in Vitest, in the order the choices come up.

## 1. Logic test or UI test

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

## 2. Mount and answer

- A page: `renderWithRouter(<Page />, routeMount(Route, params))`, which mirrors the route's ancestry;
  `withSearch` adds a search. Where the page sent the person is `router.state.location`.
- A component that reads no route: `renderWithProviders(ui)`. Guards and layouts with the pages in
  them: `renderApp(path)` with `appShell()`.
- The API: `worker.use(...)` with the generated `get*MockHandler`, and records from
  `src/test/payloads.ts`. A request with no handler fails the test.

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

## 3. Find the element

Use the role and the accessible name, scoped to its region (`dialog.getByRole(...)`). When a name is
also a part of another one, add `exact: true`. `.first()` and `.nth()` are for a test whose subject is
the order. When no role or label reaches the element, extend the locators as `getBySetting` does
(`src/test/settings.ts`): the result still retries, and a `querySelector` does not.

## 4. Wait for the result

| What is checked                                                   | Assertion                                     |
| ----------------------------------------------------------------- | --------------------------------------------- |
| What the page shows                                               | `await expect.element(locator).toBeVisible()` |
| A value that changes after an action: a location, recorded bodies | `await expect.poll(() => value).toEqual(...)` |
| A value that is already final: a function's result                | `expect(value).toEqual(...)`                  |

Read the value inside the `expect.poll` callback, so that each attempt sees the current one. A plain
`expect` right after a click reads the page before it has reacted. For behavior driven by a timer, use
fake timers and check both sides of the deadline.

## 5. Check an absence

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

## 6. Before you hand it over

1. **See it fail.** Break the decision in the code, run the test, and check that it fails on the
   assertion that names the behavior. Then restore the code.
2. **Run the file**: `pnpm exec vitest run --project logic <path>`, or `--project ui <path>`. For a
   test with timers, pending requests or an absence, add `--repeats 9`.
3. **Read each assertion as the person using the page**: what would they lose if it failed? An
   assertion with no answer goes ([presentation assertions](presentation-assertions.md)).

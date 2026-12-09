# Removing UI assertions from the frontend suite

[Review rule 12](../standards/review-rules.md#tests) applies immediately to new tests and to
assertions added to existing tests. Migrate the existing suite in batches that can land independently.

1. **Inventory by assertion.** At commit `b7fa71f57`, `git ls-files 'src/*.test.tsx'` lists 170
   candidates, including 127 under `src/pages` and 23 under `src/components`. Refresh the list
   before starting. Inspect the `*.test.ts` files in `BROWSER_LOGIC` and shared test helpers too.
   For each scenario, identify the application decision it protects, the module that owns it and
   any existing test that already covers the same inputs and outcome. A file can contain both
   presentation checks and decisions worth keeping.
2. **Start with Workspace settings.** In `ScopePicker.test.tsx`, delete the assertion about the
   empty-state label. Preserve the case where filtering hides a selected permission and selecting
   another group retains both permissions. Exercise the selection operation directly and assert
   the resulting scopes. Where a decision lives inside a component, extract it for the component
   and the test to call. A scenario that only describes presentation can be deleted outright.
3. **Migrate the remaining features.** Take one feature directory per change. In editors, forms
   and automation pages, cover validation, serialized payloads and transitions at the module
   that computes them. For decisions enforced by the server, identify the API or domain test
   that covers the outcome, adding a case there only if it is missing. Then remove the rendered
   scenarios. Finish with shared components, layouts, hooks and the test harness. Run the
   affected logic tests in each batch and check the merged coverage report in CI. Before any
   coverage-floor change, identify which application decisions would lose coverage.
4. **Retire the UI harness.** Once its callers are gone, remove the mount helpers, the
   `page-test-checks-accessibility` rule and its fixtures, and the axe test helper together.
   Retain the static accessibility checks and review screens against the
   [UI standard](../standards/ui.md#accessibility). Trim the Vitest projects, mise tasks and
   CI jobs to the remaining suites. Keep a browser runner for logic that uses real browser APIs,
   such as retrying analytics events from browser storage. Remove dependencies only after their
   final consumer is gone.

The migration is complete when every remaining frontend assertion checks an application decision,
no test drives or inspects a rendered screen, and CI runs all remaining logic tests and their
coverage check. Verify test imports and shared helpers as well as file names.

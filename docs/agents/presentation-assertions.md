# Removing presentation assertions

[Review rule 12](../standards/review-rules.md#tests) applies to each assertion. Ask what would
break for the user if the expectation failed. A redesign can change the cursor, typography, or
arrangement of a screen while preserving everything the user can do. Those choices belong in the
[UI standard](../standards/ui.md) and design review.

1. **Start with two confirmed cases.** In [the theme tests](../../src/theme.test.tsx), the three
   scenarios assert font sizes and cursor styles. Remove them and the file. In
   [the confirmation tests](../../src/hooks/useConfirmation.test.tsx), remove the two scenarios
   that read the button's inline style to check its color. Keep the scenarios for cancellation
   and typed confirmation. Each protects a decision about whether the action can go ahead.
2. **Review the remaining assertions by feature.** Search frontend tests and their helpers for
   style and class matchers, computed styles, DOM or screenshot snapshots, and assertions about
   icons, element order or static copy. Read mixed scenarios one expectation at a time. A locator
   that finds Save by name can drive a valid save test. Likewise, a template editor test that
   checks the saved document dropped an unsupported color protects a data conversion.
3. **Remove in small batches.** Delete presentation expectations from mixed tests and delete a
   whole test only when those expectations were its entire purpose. If a presentation detail was
   a proxy for a real decision, assert its observable outcome instead. Run the affected Vitest
   files and keep the existing accessibility checks in page and dialog tests.

The review is complete when each retained assertion describes a functional outcome or an
accessibility requirement, and the affected suites pass.

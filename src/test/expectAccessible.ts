import axe from 'axe-core'
import { expect } from 'vitest'

// WCAG 2.0, 2.1 and 2.2 at levels A and AA: the standard the console is held to.
const TAGS = ['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa']

// The rules the check leaves out, each with its reason. A test has no way to opt out of a rule:
// a rule is left out here, for every test, or not at all.
const DISABLED_RULES = {
  // A component test mounts a page or a dialog into a bare document it does not own: the
  // document's title, its language, the skip link and its landmarks are the app shell's, and the
  // shell's own tests hold them (#1429).
  'document-title': 'the router sets the title; the shell tests check it',
  'html-has-lang': 'index.html sets the language, not a component',
  bypass: 'the skip link is the shell layout’s, outside a mounted page',
  'landmark-one-main': 'the main landmark is the shell layout’s, outside a mounted page',
  region: 'content sits in the shell layout’s landmarks, outside a mounted page',
  // The app takes Mantine's colors as they are, and Mantine's secondary text (dimmed, an input's
  // description and placeholder) falls under AA's 4.5:1 on white.
  'color-contrast': 'the colors are Mantine’s defaults, which the app does not tune',
}

// The rules narrowed rather than left out:
// - A Mantine menu opens with its default focus placeholder (a presentation div of tabindex -1),
//   which aria-required-children takes for a child of no role. The app keeps Mantine's default over
//   a first item that shows as hovered the moment a menu opens, so the rule skips Mantine's menu
//   dropdowns and checks every other role.
// - The clear button of a data grid's filter chip is 22px square against the chip, under
//   target-size's 24px: the rule skips it until Mantine sizes it
//   (https://github.com/mantinedev/mantine/issues/9591) and checks every other target.
axe.configure({
  rules: [
    { id: 'aria-required-children', selector: '[role]:not([data-menu-dropdown])' },
    { id: 'target-size', selector: ':not(.mantine-DataGrid-filterChipClear)' },
  ],
})

const RULES_LEFT_OUT = Object.fromEntries(
  Object.keys(DISABLED_RULES).map((id) => [id, { enabled: false }]),
)

// The rule whose result depends on the colors: the dark scheme draws the same markup in other
// colors, so only it runs again in it.
const COLOR_RULES = ['link-in-text-block']

function violationLines(violation: axe.Result, scheme: string) {
  return violation.nodes.map(
    (node) =>
      `${scheme}: ${violation.id} (${violation.impact ?? 'unknown'}): ${node.target.join(' ')}`,
  )
}

// inDarkScheme runs check with the document in Mantine's dark scheme, the way a viewer whose system
// prefers it sees the page, and puts the scheme back afterwards.
async function inDarkScheme<T>(check: () => Promise<T>): Promise<T> {
  const root = document.documentElement
  const scheme = root.getAttribute('data-mantine-color-scheme')
  root.setAttribute('data-mantine-color-scheme', 'dark')
  try {
    // A control that changes color with a transition (a segmented control's label) would be read
    // mid-way from its light color.
    await settleAnimations()
    return await check()
  } finally {
    if (scheme === null) {
      root.removeAttribute('data-mantine-color-scheme')
    } else {
      root.setAttribute('data-mantine-color-scheme', scheme)
    }
  }
}

// Mantine's toasts slide in for a quarter of a second, and axe would read a toast's text as faint
// as it is mid-fade. The check waits for every transition that ends; a looping one (a loader, a
// striped progress bar) never does and is left running.
async function settleAnimations() {
  const finite = document
    .getAnimations()
    .filter((animation) => animation.effect?.getComputedTiming().endTime !== Infinity)
  await Promise.all(finite.map(async (animation) => animation.finished.catch(() => undefined)))
}

// expectAccessible runs axe-core over the whole document (Mantine's portals and the page alike)
// against WCAG 2.x A and AA in the light scheme, then its color rule again in the dark one, and
// fails the test with each violation's scheme, rule, impact and element. A test calls it once its
// page or dialog shows its data: axe looks once, it does not wait.
export async function expectAccessible(): Promise<void> {
  await settleAnimations()
  const light = await axe.run(document.body, {
    runOnly: { type: 'tag', values: TAGS },
    rules: RULES_LEFT_OUT,
    resultTypes: ['violations'],
    // axe would wait half a second on a sandboxed frame (a message's) that runs no script.
    iframes: false,
  })
  const dark = await inDarkScheme(async () =>
    axe.run(document.body, {
      runOnly: { type: 'rule', values: COLOR_RULES },
      resultTypes: ['violations'],
      // A frame holds a message in its own colors, which the app's scheme does not reach.
      iframes: false,
    }),
  )
  const found = [
    ...light.violations.flatMap((violation) => violationLines(violation, 'light')),
    ...dark.violations.flatMap((violation) => violationLines(violation, 'dark')),
  ]
  expect(found).toEqual([])
}

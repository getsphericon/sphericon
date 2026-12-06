import {
  Anchor,
  ColorInput,
  colorsTuple,
  createTheme,
  darken,
  defaultVariantColorsResolver,
  DEFAULT_THEME,
  Drawer,
  EmptyState,
  InputClearButton,
  lighten,
  Modal,
  Notification,
  TableScrollContainer,
  Title,
} from '@mantine/core'
import type { CSSVariablesResolver, MantineTheme } from '@mantine/core'
import { IconInbox } from '@tabler/icons-react'

import { editorVariables } from './editorCssVariables.ts'
import { i18n } from './i18n.ts'
import { queryBuilderVariables } from './queryBuilderCssVariables.ts'

// Gray 6 is the color of Mantine's secondary text (dimmed text, a toast's message under its title),
// and at 3.3:1 on white it falls short of WCAG AA's 4.5:1. Darkened by a quarter it holds on white
// and on the light grays 0 to 2 that a striped row or a hover lays under it.
const gray = colorsTuple(
  DEFAULT_THEME.colors.gray.map((shade, index) => (index === 6 ? darken(shade, 0.25) : shade)),
)

// Dark 2 is the same secondary text in the dark scheme, and at 3.5:1 on a card's or a toast's dark 6
// it falls short as well. Lightened by 30% it holds on dark 5 to 7, the backgrounds it sits on.
const dark = colorsTuple(
  DEFAULT_THEME.colors.dark.map((shade, index) => (index === 2 ? lighten(shade, 0.3) : shade)),
)

const closeButtonName = { 'aria-label': i18n.t(($) => $.actions.close) }

// The app's Mantine theme. It starts as Mantine's defaults and grows one decision at a time:
// a color, a component default, a size. Both main.tsx and the test providers mount it, so a
// component renders the same in the app and in a test.
export const theme = createTheme({
  cursorType: 'pointer',
  colors: { gray, dark },
  // A filled control (a primary button, a link) is shade 8: white text on Mantine's default shade
  // 6 falls short of WCAG AA contrast (3.6:1 on blue), shade 8 meets it (5:1).
  primaryShade: { light: 8, dark: 8 },
  // A filled control of another color (a teal button, a yellow badge) takes black text where white
  // falls short of 4.5:1: past this luminance white does, below it (red and blue at shade 8) it
  // holds.
  autoContrast: true,
  luminanceThreshold: 0.19,
  respectReducedMotion: true,
  // `quiet`: a control that should not take the eye (a page header's Add, Edit and Actions). No
  // fill, the text color and the light border of an input, with the hover of a subtle gray button
  // (a remover's); each value is the color scheme's own, so it reads the same in light and dark.
  // Not the default hover: it is the gray of a panel (the Condition builder's), on which a hover
  // would not show, and on white too faint to see.
  variantColorResolver: (input) =>
    input.variant === 'quiet'
      ? {
          background: 'transparent',
          hover: defaultVariantColorsResolver({ ...input, variant: 'subtle', color: 'gray' }).hover,
          color: 'var(--mantine-color-text)',
          border: '1px solid var(--mantine-color-default-border)',
        }
      : defaultVariantColorsResolver(input),
  headings: {
    // Scale between 20rem and 70rem viewports, up to Mantine's desktop sizes.
    sizes: {
      h1: { fontSize: 'clamp(1.625rem, 1.425rem + 1vw, 2.125rem)' },
      h2: { fontSize: 'clamp(1.375rem, 1.275rem + 0.5vw, 1.625rem)' },
      h3: { fontSize: 'clamp(1.25rem, 1.2rem + 0.25vw, 1.375rem)' },
      h4: { fontSize: 'clamp(1.0625rem, 1.0375rem + 0.125vw, 1.125rem)' },
    },
  },
  components: {
    // A link without a size of its own takes the size of the text it stands in (a table cell, an
    // Alert, a sentence); Mantine's Anchor otherwise sets the md size wherever it is.
    // A link is underlined: its color alone does not set it apart from the text around it in the
    // dark scheme (WCAG 1.4.1).
    Anchor: Anchor.extend({
      defaultProps: { underline: 'always' },
      vars: (_theme, props) => ({ root: props.size === undefined ? { '--text-fz': '1em' } : {} }),
    }),
    // A close button shows only an icon, so a modal's, a drawer's and a toast's carry its name.
    // A modal's and a drawer's take the md size, so the button keeps the 24px target WCAG 2.2 asks.
    Drawer: Drawer.extend({
      defaultProps: { closeButtonProps: { ...closeButtonName, size: 'md' } },
    }),
    Modal: Modal.extend({ defaultProps: { closeButtonProps: { ...closeButtonName, size: 'md' } } }),
    Notification: Notification.extend({ defaultProps: { closeButtonProps: closeButtonName } }),
    // An input's clear button and a color input's eye dropper show only an icon.
    InputClearButton: InputClearButton.extend({
      defaultProps: { 'aria-label': i18n.t(($) => $.actions.clear) },
    }),
    ColorInput: ColorInput.extend({
      defaultProps: {
        eyeDropperButtonProps: { 'aria-label': i18n.t(($) => $.accessibility.eyeDropper) },
      },
    }),
    // A title breaks anywhere when it has to: a name without spaces (an email address, a URL) wraps
    // under itself instead of running out of its row and over the controls beside it.
    Title: Title.extend({ styles: { root: { overflowWrap: 'anywhere' } } }),
    // A table wider than the page scrolls sideways; a keyboard reaches the scroll through its focus.
    TableScrollContainer: TableScrollContainer.extend({
      defaultProps: { scrollAreaProps: { viewportProps: { tabIndex: 0 } } },
    }),
    // An empty list or report shows an icon in a neutral circle above its title, so it reads as a
    // placeholder and not as a stray line of text. A caller passes its own `icon` when one fits.
    // The icon is decoration: a screen reader reads the title alone.
    EmptyState: EmptyState.extend({
      defaultProps: {
        icon: <IconInbox />,
        withIndicatorBackground: true,
        py: 'xl',
        attributes: { indicator: { 'aria-hidden': true } },
      },
    }),
  },
})

// Mantine's light scheme draws a placeholder in gray 5 and an error in red 6, both under WCAG AA's
// 4.5:1 on white. They take the darker shades of the same palettes (gray 6 is darkened above); a
// link takes shade 9 of the primary color, which also holds on that color's light background.
const contrastVariables = {
  '--mantine-color-placeholder': 'var(--mantine-color-gray-6)',
  '--mantine-color-error': 'var(--mantine-color-red-9)',
  '--mantine-color-anchor': 'var(--mantine-primary-color-9)',
}

// The text of a colored element is shade 8 of its color in Mantine (`c="teal"`, an outline) or shade
// 9 (a light badge or alert, on shade 1 or 2), which falls short of 4.5:1 for most palettes (yellow
// reaches 2.5:1). Shade 9 darkened by 35% holds on white and on shades 1 and 2 for every palette.
// Gray and dark are already dark enough.
function readableColorVariables(mantineTheme: MantineTheme) {
  return Object.fromEntries(
    Object.entries(mantineTheme.colors)
      .filter(([color]) => color !== 'gray' && color !== 'dark')
      .flatMap(([color, shades]) => {
        const readable = darken(shades[9], 0.35)
        return [
          [`--mantine-color-${color}-text`, readable],
          [`--mantine-color-${color}-light-color`, readable],
          [`--mantine-color-${color}-outline`, readable],
        ]
      }),
  )
}

// Mantine's dark scheme draws a placeholder in dark 3 and an error in red 8, both under WCAG AA's
// 4.5:1 on an input's dark 6. They take dark 2 (lightened above) and red 4; a link takes shade 2 of
// the primary color, which also holds on a colored light background (a yellow alert).
const darkContrastVariables = {
  '--mantine-color-placeholder': 'var(--mantine-color-dark-2)',
  '--mantine-color-error': 'var(--mantine-color-red-4)',
  '--mantine-color-anchor': 'var(--mantine-primary-color-2)',
}

// The CSS variables the app sets over Mantine's: both App.tsx and the test providers mount it with
// the theme.
export const cssVariablesResolver: CSSVariablesResolver = (mantineTheme) => ({
  variables: {},
  light: {
    ...editorVariables,
    ...queryBuilderVariables,
    ...contrastVariables,
    ...readableColorVariables(mantineTheme),
  },
  dark: { ...editorVariables, ...queryBuilderVariables, ...darkContrastVariables },
})

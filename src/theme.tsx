import { Anchor, createTheme, defaultVariantColorsResolver, EmptyState } from '@mantine/core'
import { IconInbox } from '@tabler/icons-react'

// The app's Mantine theme. It starts as Mantine's defaults and grows one decision at a time:
// a color, a component default, a size. Both main.tsx and the test providers mount it, so a
// component renders the same in the app and in a test.
export const theme = createTheme({
  cursorType: 'pointer',
  respectReducedMotion: true,
  // `quiet`: a control that should not take the eye (a page header's Add, Edit and Actions). No
  // fill, the text color and the light border of an input, with the default hover; each value is
  // the color scheme's own, so it reads the same in light and dark.
  variantColorResolver: (input) =>
    input.variant === 'quiet'
      ? {
          background: 'transparent',
          hover: 'var(--mantine-color-default-hover)',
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
    Anchor: Anchor.extend({
      vars: (_theme, props) => ({ root: props.size === undefined ? { '--text-fz': '1em' } : {} }),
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

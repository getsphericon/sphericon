import { CodeHighlight } from '@mantine/code-highlight'
import {
  Accordion,
  Anchor,
  createTheme,
  Drawer,
  EmptyState,
  InputClearButton,
  InputDescription,
  InputWrapper,
  List,
  Modal,
  NavLink,
  Notification,
  TableScrollContainer,
  Text,
  Title,
} from '@mantine/core'
import type { CSSVariablesResolver } from '@mantine/core'
import { DataGrid } from '@mantine/data-grid'
import { IconInbox } from '@tabler/icons-react'

import { Icon } from './components/Icon.tsx'
import { i18n } from './i18n.ts'
import { queryBuilderVariables } from './queryBuilderCssVariables.ts'

const descriptionWidth = '72ch'
const closeButtonName = { 'aria-label': i18n.t(($) => $.actions.close) }

// The app's Mantine theme. It starts as Mantine's defaults and grows one decision at a time:
// a color, a component default, a size. A look is set here and nowhere else: a screen passes a
// component's own props, and `styles` on one is a lint error (oxlint.config.ts). Both main.tsx and the test providers mount it, so a
// component renders the same in the app and in a test.
export const theme = createTheme({
  // Mantine animates its transitions even when the person asked the system to reduce motion; with
  // this it turns them off for them (WCAG 2.3.3, Animation from Interactions).
  respectReducedMotion: true,
  // A Modal and a Drawer opened from it (an email step's dialog and its Style panel) are one stack:
  // Escape closes the top one only.
  overlayStack: true,
  headings: {
    // Mantine's heading sizes are fixed, so on a narrow screen a page title stays as large as on a
    // desktop and takes several lines. Headings shrink with the viewport as Bootstrap's responsive
    // font sizes (RFS) do: between 20rem and 70rem viewports, up to Mantine's own sizes, set
    // through theme.headings, the documented place to size them.
    sizes: {
      h1: { fontSize: 'clamp(1.625rem, 1.425rem + 1vw, 2.125rem)' },
      h2: { fontSize: 'clamp(1.375rem, 1.275rem + 0.5vw, 1.625rem)' },
      h3: { fontSize: 'clamp(1.25rem, 1.2rem + 0.25vw, 1.375rem)' },
      h4: { fontSize: 'clamp(1.0625rem, 1.0375rem + 0.125vw, 1.125rem)' },
    },
  },
  components: {
    // The rows of a contained Accordion are the settings of a Broadcast, which stand above its
    // content: lower than Mantine's, they leave the content the screen.
    Accordion: Accordion.extend({
      styles: (_theme, props) =>
        props.variant === 'contained' ? { label: { paddingBlock: 6 } } : {},
    }),
    // A block of code to paste elsewhere carries its own copy button, which shows only an icon:
    // its name and the tooltip after a click are the app's words. A long line scrolls the block
    // sideways, and a keyboard reaches that scroll through its focus (WCAG 2.1.1); CodeHighlight
    // takes no props for its ScrollArea, so they go through the Styles API's attributes.
    // `variant="wrap"` wraps the code instead, for a value without spaces or a text to copy.
    CodeHighlight: CodeHighlight.extend({
      defaultProps: {
        copyLabel: i18n.t(($) => $.settings.copy),
        copiedLabel: i18n.t(($) => $.settings.copied),
        attributes: { scrollarea: { viewportProps: { tabIndex: 0 } } },
      },
      styles: (_theme, props) =>
        props.variant === 'wrap'
          ? { code: { whiteSpace: 'pre-wrap', overflowWrap: 'anywhere' } }
          : {},
    }),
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
    // An item breaks anywhere when it has to: a finding quotes a URL or a tag without spaces.
    List: List.extend({ styles: { itemLabel: { overflowWrap: 'anywhere' } } }),
    // Every NavLink is an entry of a sidebar: the current one is marked by Mantine's rail, and the
    // pages of a group hang on its guideline, so a long navigation reads as its tree.
    NavLink: NavLink.extend({ defaultProps: { variant: 'rail', withGuideline: true } }),
    Notification: Notification.extend({ defaultProps: { closeButtonProps: closeButtonName } }),
    // Our own component (src/components/Icon.tsx): Cloudscape's normal size, for every icon.
    Icon: { defaultProps: { size: 16 } },
    // An input's clear button shows only an icon.
    InputClearButton: InputClearButton.extend({
      defaultProps: { 'aria-label': i18n.t(($) => $.actions.clear) },
    }),
    // A field's description sits under its input, not between the label and the input as Mantine
    // puts it: fields side by side in a row, one with a description and one without, keep their
    // inputs on one line. The error stays under the description, in Mantine's order.
    InputWrapper: InputWrapper.extend({
      defaultProps: { inputWrapperOrder: ['label', 'input', 'description', 'error'] },
    }),
    // Long descriptions wrap at a readable line length on wide screens.
    InputDescription: InputDescription.extend({ defaultProps: { maw: descriptionWidth } }),
    // Text that stands out among the text around it (a name, the label of a group) is `strong`: the
    // theme's medium weight, the one of a button and of a field's label.
    Text: Text.extend({
      styles: ({ fontWeights }, { variant }) => {
        if (variant === 'strong') {
          return { root: { fontWeight: fontWeights.medium } }
        }
        return variant === 'description' ? { root: { maxWidth: descriptionWidth } } : {}
      },
    }),
    // A title breaks anywhere when it has to: a name without spaces (an email address, a URL) wraps
    // under itself instead of running out of its row and over the controls beside it.
    Title: Title.extend({ styles: { root: { overflowWrap: 'anywhere' } } }),
    // A table wider than the page scrolls sideways; a keyboard reaches the scroll through its focus.
    TableScrollContainer: TableScrollContainer.extend({
      defaultProps: { scrollAreaProps: { viewportProps: { tabIndex: 0 } } },
    }),
    // Size grid columns to their contents. Fixed layout gives spare width to the last column,
    // even when an earlier column clips a contact address or a resource name.
    // The grid's text is the app's sm (14px), so a cell's plain text, its Text and its status are one
    // size: the grid's own (13px) is one no other text has.
    // Its controls take the size the grid pairs with that text (its md), which makes the toolbar's
    // search and buttons as high as its filter chips, never lower than 26px.
    // Rows a click opens have the pointer, as Mantine's own row-click demos set it: the grid
    // highlights such a row but leaves the cursor as it is. The details an expanded row shows are
    // not a target.
    DataGrid: DataGrid.extend({
      defaultProps: {
        tableLayout: 'auto',
        textOverflow: 'wrap',
        scrollAreaProps: { viewportProps: { tabIndex: 0 } },
      },
      vars: () => ({
        root: {
          '--dg-font-size': 'var(--mantine-font-size-sm)',
          '--dg-control-size': 'var(--dg-control-size-md)',
        },
      }),
      styles: (_theme, props) =>
        props.onRowClick
          ? { tbody: { cursor: 'pointer' }, expandedRow: { cursor: 'default' } }
          : {},
    }),
    // An empty list or report shows an icon in a neutral circle above its title, so it reads as a
    // placeholder and not as a stray line of text. A caller passes its own `icon` when one fits.
    // The icon is decoration: a screen reader reads the title alone.
    EmptyState: EmptyState.extend({
      defaultProps: {
        icon: <Icon icon={IconInbox} />,
        withIndicatorBackground: true,
        py: 'xl',
        attributes: { indicator: { 'aria-hidden': true } },
      },
    }),
  },
})

// The CSS variables the app sets over Mantine's, for the third-party components that style
// themselves from variables of their own: both App.tsx and the test providers mount it with the theme.
export const cssVariablesResolver: CSSVariablesResolver = () => ({
  variables: {},
  light: queryBuilderVariables,
  dark: queryBuilderVariables,
})

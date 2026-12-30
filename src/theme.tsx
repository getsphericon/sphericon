import { CodeHighlight } from '@mantine/code-highlight'
import {
  Button,
  Anchor,
  Breadcrumbs,
  createTheme,
  mergeThemeOverrides,
  Drawer,
  EmptyState,
  InputDescription,
  InputWrapper,
  List,
  Menu,
  Modal,
  NavLink,
  TableScrollContainer,
  Text,
  Title,
} from '@mantine/core'
import type { CSSVariablesResolver } from '@mantine/core'
import { DataGrid } from '@mantine/data-grid'
import { IconInbox } from '@tabler/icons-react'
import type { TFunction } from 'i18next'
import { useMemo } from 'react'
import { useTranslation } from 'react-i18next'

import { Icon } from './components/Icon.tsx'
import { queryBuilderVariables } from './queryBuilderCssVariables.ts'

const descriptionWidth = '72ch'
// The path to a page (PageHeader's `trail`), within the app's theme: the page's title is what the
// person reads first, so the path is small and its links are the color of a link muted halfway to
// secondary text, in both color schemes. They are underlined on hover, Mantine's default: the app
// underlines every link because one in a text needs more than its color, and the path holds nothing
// but links.
export const trailTheme = createTheme({
  components: {
    Breadcrumbs: Breadcrumbs.extend({ defaultProps: { fz: 'xs' } }),
    Anchor: Anchor.extend({
      defaultProps: {
        c: 'color-mix(in oklab, var(--mantine-color-anchor), var(--mantine-color-dimmed))',
        underline: 'hover',
      },
    }),
  },
})

// The buttons of a page a recipient opens (PublicBrand), within the app's theme: their labels name
// a Sending source and are read on a phone, so a long one wraps and the button grows with it, where
// Mantine cuts it off at the button's edge.
export const recipientTheme = createTheme({
  components: {
    Button: Button.extend({
      styles: {
        root: { height: 'auto', minHeight: 'var(--button-height)', paddingBlock: '0.25rem' },
        // Mantine's one-line label has no room between lines and cuts descenders when it wraps.
        label: { whiteSpace: 'normal', lineHeight: 'var(--mantine-line-height-sm)' },
      },
    }),
  },
})

// The app's Mantine theme. It starts as Mantine's defaults and grows one decision at a time:
// a color, a component default, a size. A look is set here and nowhere else: a screen passes a
// component's own props, and `styles` on one is a lint error (oxlint.config.ts). The app and the test providers mount it through useAppTheme, so a
// component renders the same in the app and in a test.
const theme = createTheme({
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
    // A block of code to paste elsewhere carries its own copy button, which shows only an icon:
    // its name and the tooltip after a click are the app's words. A long line scrolls the block
    // sideways, and a keyboard reaches that scroll through its focus (WCAG 2.1.1); CodeHighlight
    // takes no props for its ScrollArea, so they go through the Styles API's attributes.
    // `variant="wrap"` wraps the code instead, for a value without spaces or a text to copy.
    CodeHighlight: CodeHighlight.extend({
      defaultProps: {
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
    // A modal's and a drawer's close button takes the md size, so it keeps the 24px target WCAG 2.2
    // asks.
    Drawer: Drawer.extend({ defaultProps: { closeButtonProps: { size: 'md' } } }),
    // A dialog names a record (a confirmation) or quotes a host: one without spaces wraps inside it.
    Modal: Modal.extend({
      defaultProps: { closeButtonProps: { size: 'md' } },
      styles: { body: { overflowWrap: 'break-word' } },
    }),
    // An item breaks anywhere when it has to: a finding quotes a URL or a tag without spaces.
    List: List.extend({ styles: { itemLabel: { overflowWrap: 'anywhere' } } }),
    // The check mark of a menu's option takes the room of an item's icon, so the options and the items
    // under them (the Workspaces and Create workspace) start on one line.
    Menu: Menu.extend({
      styles: {
        itemIndicator: { width: 16, height: 16, marginInlineEnd: 'var(--mantine-spacing-xs)' },
      },
    }),
    // Every NavLink is an entry of a sidebar: the current one is marked by Mantine's rail, and the
    // pages of a group hang on its guideline, so a long navigation reads as its tree.
    NavLink: NavLink.extend({ defaultProps: { variant: 'rail', withGuideline: true } }),
    // Our own component (src/components/Icon.tsx): Cloudscape's normal size, for every icon.
    Icon: { defaultProps: { size: 16 } },
    // A field's description sits under its input, not between the label and the input as Mantine
    // puts it: fields side by side in a row, one with a description and one without, keep their
    // inputs on one line. The error stays under the description, in Mantine's order.
    InputWrapper: InputWrapper.extend({
      defaultProps: { inputWrapperOrder: ['label', 'input', 'description', 'error'] },
      // A label can hold a record's name (the typed confirmation): one without spaces breaks inside
      // the form instead of widening it.
      // Mantine leaves no gap between a label and its input, and has no prop for one: the label
      // takes the gap Mantine puts between the input and its description ("Forms and validation"
      // in docs/standards/ui.md).
      styles: {
        label: { overflowWrap: 'anywhere', marginBottom: 'calc(var(--mantine-spacing-xs) / 2)' },
      },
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
    // Every table's text search has one width, the grid's own basis for it: Mantine stretches it over
    // the free room of the toolbar, so it would differ from table to table with the filters beside it.
    DataGridGlobalFilter: DataGrid.GlobalFilter.extend({ defaultProps: { flex: '0 1 15rem' } }),
    // Size grid columns to their contents. Fixed layout gives spare width to the last column,
    // even when an earlier column clips a contact address or a resource name.
    // Rows a click opens have the pointer, as Mantine's own row-click demos set it: the grid
    // highlights such a row but leaves the cursor as it is. The details an expanded row shows are
    // not a target.
    DataGrid: DataGrid.extend({
      defaultProps: {
        tableLayout: 'auto',
        textOverflow: 'wrap',
        scrollAreaProps: { viewportProps: { tabIndex: 0 } },
      },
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

// What the theme says in the interface's language: the names of the buttons that show only an icon
// and Mantine's own words. A catalog other than English is fetched when a page first needs it, so
// these are read while rendering, never as the module loads.
function themeWords(t: TFunction) {
  const closeButtonProps = { 'aria-label': t(($) => $.actions.close) }
  return createTheme({
    components: {
      CodeHighlight: {
        defaultProps: {
          copyLabel: t(($) => $.settings.copy),
          copiedLabel: t(($) => $.settings.copied),
        },
      },
      ActionBarCloseButton: { defaultProps: closeButtonProps },
      Drawer: { defaultProps: { closeButtonProps } },
      Modal: { defaultProps: { closeButtonProps } },
      Notification: { defaultProps: { closeButtonProps } },
      InputClearButton: { defaultProps: { 'aria-label': t(($) => $.actions.clear) } },
      DataGrid: {
        defaultProps: {
          // Mantine fills the single braces itself.
          labels: {
            footerRange: t(($) => $.dataGrid.range),
            footerRows: t(($) => $.dataGrid.rows),
            footerRowsOne: t(($) => $.dataGrid.rowsOne),
            footerPage: t(($) => $.dataGrid.page),
            paginationPrevious: t(($) => $.dataGrid.previousPage),
            paginationNext: t(($) => $.dataGrid.nextPage),
            expandRow: t(($) => $.dataGrid.expandRow),
            collapseRow: t(($) => $.dataGrid.collapseRow),
            selectAll: t(($) => $.dataGrid.selectAll),
            selectRow: t(($) => $.dataGrid.selectRow),
          },
        },
      },
    },
  })
}

// The app's theme, its words in the language the interface is in now.
export function useAppTheme(options?: Parameters<typeof useTranslation>[1]) {
  const { t } = useTranslation(undefined, options)
  return useMemo(() => mergeThemeOverrides(theme, themeWords(t)), [t])
}

// The CSS variables the app sets over Mantine's, for the third-party components that style
// themselves from variables of their own: both App.tsx and the test providers mount it with the theme.
export const cssVariablesResolver: CSSVariablesResolver = () => ({
  variables: {},
  light: queryBuilderVariables,
  dark: queryBuilderVariables,
})

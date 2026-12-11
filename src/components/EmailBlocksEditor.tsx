import '@blocknote/mantine/blocknoteStyles.css'
import {
  BlockNoteSchema,
  COLORS_DEFAULT,
  createHeadingBlockSpec,
  defaultBlockSpecs,
  defaultInlineContentSpecs,
  defaultStyleSpecs,
  filterSuggestionItems,
  insertOrUpdateBlockForSlashMenu,
} from '@blocknote/core'
import type {
  BlockNoteEditor,
  BlockSchema,
  Dictionary,
  InlineContentSchema,
  PartialBlock,
  StyleSchema,
} from '@blocknote/core'
import * as locales from '@blocknote/core/locales'
import { BlockNoteView } from '@blocknote/mantine'
import type { Theme } from '@blocknote/mantine'
import {
  BlockNoteContext,
  createReactBlockSpec,
  createReactInlineContentSpec,
  FormattingToolbar,
  FormattingToolbarController,
  getDefaultReactSlashMenuItems,
  getFormattingToolbarItems,
  SideMenuController,
  SuggestionMenuController,
  TextAlignButton,
  useCreateBlockNote,
} from '@blocknote/react'
import type { DefaultReactSuggestionItem } from '@blocknote/react'
import {
  Affix,
  Badge,
  Box,
  Button,
  Group,
  Modal,
  Popover,
  SegmentedControl,
  Stack,
  TextInput,
  useComputedColorScheme,
} from '@mantine/core'
import { IconClick, IconMinimize } from '@tabler/icons-react'
import { createContext, use, useMemo } from 'react'
import { useTranslation } from 'react-i18next'

import type { EmailBlock, MessageStyle } from '../generated/site/types.gen.ts'
import { liquidEnd, splitLiquid } from '../utils/liquid.ts'
import { mergeTag } from '../utils/mergeTags.ts'
import { PICTURE_SCHEMES } from '../utils/pictures.ts'
import type { UploadImage } from '../utils/pictures.ts'

import { editor as editorClass } from './EmailBlocksEditor.module.css'

// The Email blocks editor (ADR 0218): BlockNote with the schema of the Email blocks, the one the
// server checks a document against (internal/kernel/emailblocks). It is its own chunk, loaded when
// a message is first edited.

// A button's alignment, as a Mantine Group lays it out.
const ALIGN = { left: 'flex-start', center: 'center', right: 'flex-end' } as const
type Alignment = keyof typeof ALIGN

// The message's style, which the blocks drawn by the app (the button) read.
const StyleContext = createContext<MessageStyle | null>(null)

function ButtonBlock({
  text,
  url,
  alignment,
  onChange,
}: {
  text: string
  url: string
  alignment: Alignment
  onChange: (props: { text?: string; url?: string; alignment?: Alignment }) => void
}) {
  const { t } = useTranslation()
  const style = use(StyleContext)
  return (
    <Group justify={ALIGN[alignment]} w="100%" contentEditable={false}>
      <Popover position="bottom" trapFocus withinPortal={false}>
        <Popover.Target>
          <Button
            leftSection={<IconClick size={14} />}
            {...(style !== null && {
              color: style.accentColor,
              c: style.buttonTextColor,
              radius: style.buttonRadius,
              ff: style.bodyFont,
            })}
          >
            {text}
          </Button>
        </Popover.Target>
        <Popover.Dropdown>
          <Stack gap="xs" w={280}>
            <TextInput
              label={t(($) => $.emailEditor.buttonTextLabel)}
              value={text}
              onChange={(event) => onChange({ text: event.currentTarget.value })}
            />
            <TextInput
              label={t(($) => $.emailEditor.buttonUrlLabel)}
              description={t(($) => $.emailEditor.buttonUrlDescription)}
              value={url}
              onChange={(event) => onChange({ url: event.currentTarget.value })}
            />
            <SegmentedControl
              aria-label={t(($) => $.emailEditor.buttonAlignmentLabel)}
              data={[
                { value: 'left', label: t(($) => $.emailEditor.alignLeft) },
                { value: 'center', label: t(($) => $.emailEditor.alignCenter) },
                { value: 'right', label: t(($) => $.emailEditor.alignRight) },
              ]}
              value={alignment}
              onChange={(value) => onChange({ alignment: value })}
            />
          </Stack>
        </Popover.Dropdown>
      </Popover>
    </Group>
  )
}

// The button: no text of its own to edit in place; its text, address and alignment are props, set
// in a popover. Its look is the message's style, as the email draws it.
const createButton = createReactBlockSpec(
  {
    type: 'button',
    propSchema: {
      text: { default: '' },
      url: { default: '' },
      alignment: { default: 'center', values: ['left', 'center', 'right'] },
    },
    content: 'none',
  },
  {
    render: ({ block, editor }) => (
      <ButtonBlock
        text={block.props.text}
        url={block.props.url}
        alignment={block.props.alignment}
        onChange={(props) => {
          editor.updateBlock(block, { props })
        }}
      />
    ),
  },
)

// A variable: an atom in the text, stored as its name and sent as Liquid `{{ name }}`. Copied out
// of the editor, it is that Liquid.
const Variable = createReactInlineContentSpec(
  { type: 'variable', propSchema: { name: { default: '' } }, content: 'none' },
  {
    render: ({ inlineContent }) => (
      <Badge component="span" variant="light" radius="sm" tt="none">
        {mergeTag(inlineContent.props.name)}
      </Badge>
    ),
    toExternalHTML: ({ inlineContent }) => <span>{mergeTag(inlineContent.props.name)}</span>,
  },
)

// The schema of the Email blocks. All three spec maps are given: one left out falls back to every
// default. BlockNote 0.57.1's heading spec and boolean style specs fail its own constraints under
// the repository's `exactOptionalPropertyTypes` (an optional prop, an `undefined` member), so the
// schema's inferred types widen; this module is the one place that knows, and it works with the
// generic schema types below.
const schema = BlockNoteSchema.create({
  blockSpecs: {
    paragraph: defaultBlockSpecs.paragraph,
    // @ts-expect-error -- BlockNote 0.57.1's spec under exactOptionalPropertyTypes, see above.
    heading: createHeadingBlockSpec({ levels: [1, 2, 3], allowToggleHeadings: false }),
    bulletListItem: defaultBlockSpecs.bulletListItem,
    numberedListItem: defaultBlockSpecs.numberedListItem,
    quote: defaultBlockSpecs.quote,
    image: defaultBlockSpecs.image,
    divider: defaultBlockSpecs.divider,
    button: createButton(),
  },
  inlineContentSpecs: {
    text: defaultInlineContentSpecs.text,
    link: defaultInlineContentSpecs.link,
    variable: Variable,
  },
  styleSpecs: {
    // @ts-expect-error -- BlockNote 0.57.1's spec under exactOptionalPropertyTypes, see above.
    bold: defaultStyleSpecs.bold,
    // @ts-expect-error -- BlockNote 0.57.1's spec under exactOptionalPropertyTypes, see above.
    italic: defaultStyleSpecs.italic,
    // @ts-expect-error -- BlockNote 0.57.1's spec under exactOptionalPropertyTypes, see above.
    underline: defaultStyleSpecs.underline,
    // @ts-expect-error -- BlockNote 0.57.1's spec under exactOptionalPropertyTypes, see above.
    strike: defaultStyleSpecs.strike,
    textColor: defaultStyleSpecs.textColor,
    backgroundColor: defaultStyleSpecs.backgroundColor,
  },
})

type Editor = BlockNoteEditor<BlockSchema, InlineContentSchema, StyleSchema>
type EditorPartialBlock = PartialBlock<BlockSchema, InlineContentSchema, StyleSchema>

// The highest heading level of the Email blocks.
const TOP_LEVEL = 3

// The named colors a block or a text may have: BlockNote's nine and its default.
const COLORS = new Set(['default', ...Object.keys(COLORS_DEFAULT)])

// The bounds of a numbered list's start, 1 to 2^30 (internal/kernel/emailblocks, Schema).
const START = { min: 1, max: 1_073_741_824 }

// The schemes the email's links may use (internal/kernel/emailblocks, Schema); a picture's are
// PICTURE_SCHEMES.
const LINK_SCHEMES = ['https', 'http', 'mailto', 'tel']

// Liquid in an address, and the tags it begins with (internal/kernel/emailblocks, check.go).
const SCHEME = /^([a-zA-Z][a-zA-Z0-9+.-]*):/
// oxlint-disable-next-line no-control-regex -- the control characters an address may not hold
const UNSAFE_IN_URL = /[\x00-\x20\x7f"<>]/
// oxlint-disable-next-line no-control-regex -- the control characters Liquid in an address may not hold
const UNSAFE_IN_LIQUID = /[\x00-\x1f\x7f"<>]/

// The length of the Liquid outputs (`{{ … }}`) an address begins with.
function outputsLead(address: string): number {
  let at = 0
  while (address.startsWith('{{', at)) {
    const end = liquidEnd(address, at)
    if (end === -1) {
      break
    }
    at = end
  }
  return at
}

// Whether the server takes address as one of a link or a picture: an absolute URL of one of the
// schemes, a web one with its host, or one that begins with Liquid, which is known only at send
// (internal/kernel/emailblocks, check.go's url).
function sendable(address: string, schemes: readonly string[]): boolean {
  const parts = splitLiquid(address)
  const plain = parts.map((part, i) => (i % 2 === 1 ? 'x' : part)).join('')
  const inside = parts.filter((_, i) => i % 2 === 1).join('')
  if (address === '' || UNSAFE_IN_URL.test(plain) || UNSAFE_IN_LIQUID.test(inside)) {
    return false
  }
  const rest = address.slice(outputsLead(address))
  const scheme = (rest === address ? plain : rest).match(SCHEME)?.[1]?.toLowerCase()
  if (rest !== address) {
    return scheme === undefined || schemes.includes(scheme)
  }
  if (scheme === undefined || !schemes.includes(scheme)) {
    return false
  }
  return !(scheme === 'http' || scheme === 'https') || URL.parse(plain)?.host !== ''
}

// Paste goes around the schema (BlockNote keeps `<h4>` as a heading of level 4, a CSS color, a
// link to `#top` and a picture held in the page as they are), and the server refuses what is
// outside it (ADR 0040): what a paste brought in is brought into the schema here. A deeper heading
// takes the deepest level, an unnamed color none, a link the email cannot open is its text, a
// picture the email cannot show is left out, and a numbered list's start is held to its bounds.
function fitBlocks(editor: Editor, blocks: Editor['document'] = editor.document) {
  for (const block of blocks) {
    const props: Record<string, string | number> = {}
    const { level, start, url } = block.props as { level?: unknown; start?: unknown; url?: unknown }
    if (
      block.type === 'image' &&
      typeof url === 'string' &&
      url !== '' &&
      !sendable(url, PICTURE_SCHEMES)
    ) {
      editor.removeBlocks([block])
      continue
    }
    if (typeof level === 'number' && level > TOP_LEVEL) {
      props.level = TOP_LEVEL
    }
    if (
      typeof start === 'number' &&
      (start < START.min || start > START.max || !Number.isInteger(start))
    ) {
      props.start = Math.min(Math.max(Math.trunc(start), START.min), START.max)
    }
    for (const name of ['textColor', 'backgroundColor']) {
      const color = (block.props as Record<string, unknown>)[name]
      if (typeof color === 'string' && !COLORS.has(color)) {
        props[name] = 'default'
      }
    }
    const content = Array.isArray(block.content) ? fitContent(block.content) : null
    if (Object.keys(props).length > 0 || content !== null) {
      const update = { props, ...(content !== null && { content }) }
      // oxlint-disable-next-line typescript/no-unsafe-type-assertion -- BlockNote 0.57.1 types this schema's blocks as never under exactOptionalPropertyTypes (see the schema)
      editor.updateBlock(block, update as unknown as EditorPartialBlock)
    }
    fitBlocks(editor, block.children)
  }
}

// The inline content fitted to the schema (fitNode), or null when it is already.
function fitContent(content: unknown[]): unknown[] | null {
  const fitted = content.flatMap((node) => fitNode(node))
  return fitted.length === content.length && fitted.every((node, index) => node === content[index])
    ? null
    : fitted
}

// The inline node fitted to the schema: a link the email cannot open is its text, and every
// unnamed color is dropped from a text (and a link's); the node itself when it fits.
function fitNode(node: unknown): unknown[] {
  if (typeof node !== 'object' || node === null) {
    return [node]
  }
  if ('content' in node && Array.isArray(node.content)) {
    const linked = fitContent(node.content) ?? node.content
    if ('href' in node && typeof node.href === 'string' && !sendable(node.href, LINK_SCHEMES)) {
      return linked
    }
    return [linked === node.content ? node : { ...node, content: linked }]
  }
  if (!('styles' in node) || typeof node.styles !== 'object' || node.styles === null) {
    return [node]
  }
  const styles = Object.entries(node.styles)
  const kept = styles.filter(
    ([name, value]) =>
      !(name === 'textColor' || name === 'backgroundColor') ||
      (typeof value === 'string' && COLORS.has(value)),
  )
  return [kept.length === styles.length ? node : { ...node, styles: Object.fromEntries(kept) }]
}

// The editor's colors are the app's (Mantine's variables, in the app's scheme) but for the sheet,
// which is the message as its style draws it, light whatever the app's scheme (ADR 0201): an email
// is light, and the nine named colors are the light ones the email sends.
function theme(style: MessageStyle): Theme {
  return {
    colors: {
      editor: { text: style.textColor, background: style.backgroundColor },
      menu: { text: 'var(--mantine-color-text)', background: 'var(--mantine-color-body)' },
      tooltip: {
        text: 'var(--mantine-color-text)',
        background: 'var(--mantine-color-default-hover)',
      },
      hovered: {
        text: 'var(--mantine-color-text)',
        background: 'var(--mantine-color-default-hover)',
      },
      selected: {
        text: 'var(--mantine-primary-color-contrast)',
        background: 'var(--mantine-primary-color-filled)',
      },
      disabled: {
        text: 'var(--mantine-color-dimmed)',
        background: 'var(--mantine-color-default-hover)',
      },
      shadow: 'var(--mantine-color-default-border)',
      border: 'var(--mantine-color-default-border)',
      sideMenu: 'var(--mantine-color-dimmed)',
      highlights: COLORS_DEFAULT,
    },
    // Mantine's default radius (sm, 0.25rem); the Theme takes a number of pixels.
    borderRadius: 4,
    fontFamily: style.bodyFont,
  }
}

// BlockNote's dictionaries by language; the editor's interface text is the one of the app's
// language, or English for a language BlockNote has none for.
const DICTIONARIES: Partial<Record<string, Dictionary>> = locales

// BlockNote's toolbar aligns a block left, center or right; the Email blocks align it justified too
// (ADR 0218), with BlockNote's own button, after the right one.
function EmailFormattingToolbar() {
  const items = getFormattingToolbarItems()
  const right = items.findIndex((item) => item.key === 'textAlignRightButton')
  return (
    <FormattingToolbar>
      {items.toSpliced(
        right + 1,
        0,
        <TextAlignButton textAlignment="justify" key="textAlignJustifyButton" />,
      )}
    </FormattingToolbar>
  )
}

export interface EmailBlocksEditorProps {
  expanded: boolean
  onCollapse: () => void
  // The message's document as stored, or null for a message with nothing written yet.
  initial: EmailBlock[] | null
  onChange: (doc: EmailBlock[]) => void
  // The message's style: the sheet draws the message in it.
  messageStyle: MessageStyle
  // The merge tags the `{{` menu offers.
  variables: readonly string[]
  // Stores a picture put into the message; null on an instance with no storage for uploads, where
  // a picture goes in by its address.
  upload: UploadImage | null
}

export function EmailBlocksEditor({
  initial,
  onChange,
  messageStyle: style,
  expanded,
  onCollapse,
  variables,
  upload,
}: EmailBlocksEditorProps) {
  const { t, i18n } = useTranslation()
  const scheme = useComputedColorScheme('light')
  const dictionary = useMemo(() => {
    const own = DICTIONARIES[i18n.language] ?? locales.en
    return {
      ...own,
      placeholders: { ...own.placeholders, default: t(($) => $.messageEditor.placeholder) },
    }
  }, [t, i18n.language])
  // Under `exactOptionalPropertyTypes` the hook infers the default schema; the editor is this one.
  // oxlint-disable-next-line typescript/no-unsafe-type-assertion -- BlockNote 0.57.1 types this schema's blocks as never under exactOptionalPropertyTypes (see the schema)
  const editor = useCreateBlockNote({
    schema,
    dictionary,
    // The text field is named as the message it holds. Escape is the editor's while the caret is
    // there, to close BlockNote's menus: Mantine's mark keeps a dialog around the editor open.
    domAttributes: {
      editor: {
        'aria-label': t(($) => $.messageEditor.label),
        'data-mantine-stop-propagation': 'true',
      },
    },
    ...(initial !== null &&
      initial.length > 0 && {
        initialContent: initial,
      }),
    ...(upload !== null && { uploadFile: upload }),
    pasteHandler: ({ editor: pasted, defaultPasteHandler }) => {
      const handled = defaultPasteHandler()
      fitBlocks(pasted)
      return handled
    },
  }) as unknown as Editor
  // One theme while the style holds: BlockNote sets the theme's variables again for a new one.
  const editorTheme = useMemo(() => theme(style), [style])

  const slashItems = (): DefaultReactSuggestionItem[] => {
    const items = getDefaultReactSlashMenuItems(editor)
    // The Button is one of BlockNote's basic blocks. The menu heads each run of one group's items,
    // so it goes right after the last of them, not at the end under a second heading.
    const basic = dictionary.slash_menu.paragraph.group
    const button: DefaultReactSuggestionItem = {
      title: t(($) => $.emailEditor.buttonItem),
      subtext: t(($) => $.emailEditor.buttonItemHint),
      aliases: ['button', 'cta'],
      group: basic,
      icon: <IconClick size={18} />,
      onItemClick: () => {
        // A button is not saved without its text and address: it comes with a text, and the
        // Member gives it its address.
        const block = {
          type: 'button',
          props: { text: t(($) => $.emailEditor.buttonDefaultText) },
        }
        // oxlint-disable-next-line typescript/no-unsafe-type-assertion -- BlockNote 0.57.1 types this schema's blocks as never under exactOptionalPropertyTypes (see the schema)
        insertOrUpdateBlockForSlashMenu(editor, block as unknown as EditorPartialBlock)
      },
    }
    return items.toSpliced(items.findLastIndex((item) => item.group === basic) + 1, 0, button)
  }
  const variableItems = (): DefaultReactSuggestionItem[] =>
    variables.map((name) => ({
      title: name,
      onItemClick: () => {
        editor.insertInlineContent([
          // oxlint-disable-next-line typescript/no-unsafe-type-assertion -- BlockNote 0.57.1 types this schema's blocks as never under exactOptionalPropertyTypes (see the schema)
          { type: 'variable', props: { name } } as unknown as string,
          ' ',
        ])
      },
    }))

  const view = (
    <StyleContext value={style}>
      {/* BlockNote's Mantine view takes the system's color scheme otherwise, not the app's. */}
      <BlockNoteContext.Provider value={{ colorSchemePreference: scheme }}>
        <Box
          __vars={{
            '--email-heading-font': style.headingFont,
            '--email-accent': style.accentColor,
            '--email-editor-min-height': expanded ? '100dvh' : '50dvh',
          }}
        >
          <BlockNoteView
            editor={editor}
            theme={editorTheme}
            className={editorClass}
            slashMenu={false}
            sideMenu={false}
            formattingToolbar={false}
            onChange={() => onChange(editor.document)}
          >
            <SideMenuController />
            <FormattingToolbarController formattingToolbar={EmailFormattingToolbar} />
            <SuggestionMenuController
              triggerCharacter="/"
              // oxlint-disable-next-line typescript/require-await -- BlockNote's menu takes its items as a promise; these are at hand
              getItems={async (query) => filterSuggestionItems(slashItems(), query)}
            />
            <SuggestionMenuController
              triggerCharacter="{{"
              // oxlint-disable-next-line typescript/require-await -- BlockNote's menu takes its items as a promise; these are at hand
              getItems={async (query) => filterSuggestionItems(variableItems(), query)}
            />
          </BlockNoteView>
        </Box>
      </BlockNoteContext.Provider>
    </StyleContext>
  )
  // Keep the BlockNote instance, including its undo history, when its view moves into the dialog.
  return expanded ? (
    <Modal.Root
      opened
      onClose={onCollapse}
      fullScreen
      padding={0}
      transitionProps={{ duration: 0 }}
    >
      <Modal.Overlay />
      <Modal.Content aria-label={t(($) => $.messageEditor.label)}>
        <Modal.Body>
          {view}
          <Affix withinPortal={false} position={{ bottom: 'md', right: 'md' }}>
            <Button
              size="compact-sm"
              variant="default"
              leftSection={<IconMinimize size={14} />}
              onClick={onCollapse}
            >
              {t(($) => $.emailEditor.collapse)}
            </Button>
          </Affix>
        </Modal.Body>
      </Modal.Content>
    </Modal.Root>
  ) : (
    view
  )
}

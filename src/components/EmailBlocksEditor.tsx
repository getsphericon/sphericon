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
  Badge,
  Box,
  Button,
  Group,
  Popover,
  SegmentedControl,
  Stack,
  TextInput,
  useComputedColorScheme,
} from '@mantine/core'
import { IconClick } from '@tabler/icons-react'
import { createContext, use, useMemo } from 'react'
import { useTranslation } from 'react-i18next'

import type { EmailDocument, MessageStyle } from '../generated/site/types.gen.ts'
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
      <Popover position="bottom" withArrow trapFocus>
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
        {`{{ ${inlineContent.props.name} }}`}
      </Badge>
    ),
    toExternalHTML: ({ inlineContent }) => <span>{`{{ ${inlineContent.props.name} }}`}</span>,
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

// Paste goes around the schema (BlockNote keeps `<h4>` as a heading of level 4 and a CSS color as
// it is), and the server refuses what is outside it (ADR 0040): what a paste brought in is brought
// into the schema here, a deeper heading to the deepest level and an unnamed color to none.
function fitDocument(editor: Editor) {
  fitBlocks(editor, editor.document)
}

function fitBlocks(editor: Editor, blocks: Editor['document']) {
  for (const block of blocks) {
    const props: Record<string, string | number> = {}
    const level = (block.props as { level?: unknown }).level
    if (typeof level === 'number' && level > TOP_LEVEL) {
      props.level = TOP_LEVEL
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

// The inline content with every unnamed color dropped from its text, or null when it has none.
function fitContent(content: unknown[]): unknown[] | null {
  const fitted = content.map((node) => fitNode(node))
  return fitted.some((node, index) => node !== content[index]) ? fitted : null
}

// The inline node with every unnamed color dropped from its text (and a link's), or the node itself
// when it has none.
function fitNode(node: unknown): unknown {
  if (typeof node !== 'object' || node === null) {
    return node
  }
  if ('content' in node && Array.isArray(node.content)) {
    const linked = fitContent(node.content)
    return linked === null ? node : { ...node, content: linked }
  }
  if (!('styles' in node) || typeof node.styles !== 'object' || node.styles === null) {
    return node
  }
  const styles = Object.entries(node.styles)
  const kept = styles.filter(
    ([name, value]) =>
      !(name === 'textColor' || name === 'backgroundColor') ||
      (typeof value === 'string' && COLORS.has(value)),
  )
  return kept.length === styles.length ? node : { ...node, styles: Object.fromEntries(kept) }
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
function formattingToolbarItems() {
  const items = getFormattingToolbarItems()
  const right = items.findIndex((item) => item.key === 'textAlignRightButton')
  return items.toSpliced(
    right + 1,
    0,
    <TextAlignButton textAlignment="justify" key="textAlignJustifyButton" />,
  )
}

export interface EmailBlocksEditorProps {
  // The message's document as stored, or null for a message with nothing written yet.
  initial: EmailDocument | null
  onChange: (doc: EmailDocument) => void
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
    // The text field is named as the message it holds.
    domAttributes: { editor: { 'aria-label': t(($) => $.messageEditor.label) } },
    ...(initial !== null &&
      initial.length > 0 && {
        initialContent: initial,
      }),
    ...(upload !== null && {
      uploadFile: async (file: File) => {
        const picture = await upload(file)
        return picture.url
      },
    }),
    pasteHandler: ({ editor: pasted, defaultPasteHandler }) => {
      const handled = defaultPasteHandler()
      fitDocument(pasted)
      return handled
    },
  }) as unknown as Editor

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

  return (
    <StyleContext value={style}>
      <BlockNoteContext.Provider value={{ colorSchemePreference: scheme }}>
        <Box
          __vars={{
            '--email-heading-font': style.headingFont,
            '--email-accent': style.accentColor,
          }}
        >
          <BlockNoteView
            editor={editor}
            theme={theme(style)}
            className={editorClass}
            slashMenu={false}
            sideMenu={false}
            formattingToolbar={false}
            onChange={() => onChange(editor.document)}
          >
            <SideMenuController />
            <FormattingToolbarController
              formattingToolbar={() => (
                <FormattingToolbar>{formattingToolbarItems()}</FormattingToolbar>
              )}
            />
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
}

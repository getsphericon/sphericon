import '@blocknote/mantine/blocknoteStyles.css'
import {
  BlockNoteSchema,
  COLORS_DEFAULT,
  createExtension,
  createHeadingBlockSpec,
  defaultBlockSpecs,
  defaultInlineContentSpecs,
  defaultStyleSpecs,
  filterSuggestionItems,
  insertOrUpdateBlockForSlashMenu,
} from '@blocknote/core'
import type { Dictionary } from '@blocknote/core'
import { SuggestionMenu } from '@blocknote/core/extensions'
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
import { mergeTag } from '@sphericon/liquid'
import { IconClick, IconMinimize } from '@tabler/icons-react'
import { createContext, use, useMemo } from 'react'

import { PICTURE_SCHEMES, LINK_SCHEMES, sendable } from './sendableAddress.ts'
import type { EmailBlock, MessageStyle } from './src/generated/models.ts'
import { typedProperty } from './variableMenu.ts'

import { editor as editorClass } from './EmailBlocksEditor.module.css'

// The Email blocks editor (ADR 0218): BlockNote with the schema of the Email blocks, the one the
// server checks a document against (libs/email-editor/emailblocksrender). It is its own chunk, loaded when
// a message is first edited.

// A button's alignment, as a Mantine Group lays it out.
const ALIGN = { left: 'flex-start', center: 'center', right: 'flex-end' } as const
type Alignment = keyof typeof ALIGN

interface Labels {
  buttonTextLabel: string
  buttonUrlLabel: string
  buttonUrlDescription: string
  buttonAlignmentLabel: string
  alignLeft: string
  alignCenter: string
  alignRight: string
  placeholder: string
  label: string
  buttonItem: string
  buttonItemHint: string
  buttonDefaultText: string
  collapse: string
  fallbackLabel: string
  fallbackDescription: string
  fallbackMaxLength: number
  propertyHint: string
}
const LabelsContext = createContext<Labels | null>(null)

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
  const labels = use(LabelsContext)
  if (!labels) {
    throw new Error('Missing email editor labels')
  }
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
              label={labels.buttonTextLabel}
              value={text}
              onChange={(event) => onChange({ text: event.currentTarget.value })}
            />
            <TextInput
              label={labels.buttonUrlLabel}
              description={labels.buttonUrlDescription}
              value={url}
              onChange={(event) => onChange({ url: event.currentTarget.value })}
            />
            <SegmentedControl
              aria-label={labels.buttonAlignmentLabel}
              data={[
                { value: 'left', label: labels.alignLeft },
                { value: 'center', label: labels.alignCenter },
                { value: 'right', label: labels.alignRight },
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

// A variable's tag as the email holds it, and its fallback, set in a popover on it as the button's
// props are.
function VariableBadge({
  name,
  fallback,
  onFallbackChange,
}: {
  name: string
  fallback: string
  onFallbackChange: (fallback: string) => void
}) {
  const labels = use(LabelsContext)
  const tag = mergeTag(name, fallback)
  // Outside the editor's own render (copied out of it) there is the tag alone.
  if (!labels) {
    return <span>{tag}</span>
  }
  return (
    <span contentEditable={false}>
      <Popover position="bottom" trapFocus returnFocus withinPortal={false}>
        <Popover.Target>
          {/* The larger size is as high as a target a pointer hits needs to be (WCAG 2.5.8). */}
          <Badge component="button" type="button" variant="light" radius="sm" size="lg" tt="none">
            {tag}
          </Badge>
        </Popover.Target>
        <Popover.Dropdown>
          <TextInput
            w={280}
            label={labels.fallbackLabel}
            description={labels.fallbackDescription}
            value={fallback}
            maxLength={labels.fallbackMaxLength}
            data-mantine-stop-propagation="true"
            onChange={(event) => onFallbackChange(event.currentTarget.value)}
          />
        </Popover.Dropdown>
      </Popover>
    </span>
  )
}

// Enter on a selection of one variable (Shift with an arrow selects it) opens its popover, as a
// click does: without it the fallback is out of the keyboard's reach, since BlockNote makes inline
// content with no content of its own unselectable as a node and Tab does not enter the text.
const openVariable = createExtension({
  key: 'openVariable',
  keyboardShortcuts: {
    Enter: ({ editor }) => {
      const { from, to } = editor.prosemirrorState.selection
      // A variable takes one position of the document.
      const node = to - from === 1 ? editor.prosemirrorView.nodeDOM(from) : null
      const badge =
        node instanceof HTMLElement
          ? node.querySelector<HTMLElement>('[data-inline-content-type="variable"] button')
          : null
      badge?.click()
      return badge !== null
    },
  },
})

// A variable: an atom in the text, stored as its name and fallback and sent as Liquid
// `{{ name | default: "fallback" }}`. Copied out of the editor, it is that Liquid.
const Variable = createReactInlineContentSpec(
  {
    type: 'variable',
    propSchema: { name: { default: '' }, fallback: { default: '' } },
    content: 'none',
  },
  {
    render: ({ inlineContent, updateInlineContent }) => (
      <VariableBadge
        name={inlineContent.props.name}
        fallback={inlineContent.props.fallback}
        onFallbackChange={(fallback) => {
          updateInlineContent({
            type: 'variable',
            props: { name: inlineContent.props.name, fallback },
          })
        }}
      />
    ),
    toExternalHTML: ({ inlineContent }) => (
      <span>{mergeTag(inlineContent.props.name, inlineContent.props.fallback)}</span>
    ),
  },
  [openVariable],
)

// The schema of the Email blocks. All three spec maps are given: one left out falls back to every
// default. The editor and the document it emits both take their types from this schema.
const schema = BlockNoteSchema.create({
  blockSpecs: {
    paragraph: defaultBlockSpecs.paragraph,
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
    bold: defaultStyleSpecs.bold,
    italic: defaultStyleSpecs.italic,
    underline: defaultStyleSpecs.underline,
    strike: defaultStyleSpecs.strike,
    textColor: defaultStyleSpecs.textColor,
    backgroundColor: defaultStyleSpecs.backgroundColor,
  },
})

type Editor = typeof schema.BlockNoteEditor
type EditorBlock = typeof schema.Block
type Inline = NonNullable<EditorBlock['content']>[number]
type TextNode = Extract<Inline, { type: 'text' }>

// The highest heading level of the Email blocks.
const TOP_LEVEL = 3

// The named colors a block or a text may have: BlockNote's nine and its default.
const COLORS = new Set(['default', ...Object.keys(COLORS_DEFAULT)])

// The bounds of a numbered list's start, 1 to 2^30 (libs/email-editor/emailblocksrender, Schema).
const START = { min: 1, max: 1_073_741_824 }
// Paste goes around the schema (BlockNote keeps `<h4>` as a heading of level 4, a CSS color, a
// link to `#top` and a picture held in the page as they are), and the server refuses what is
// outside it (ADR 0040): what a paste brought in is brought into the schema here. A deeper heading
// takes the deepest level, an unnamed color none, a link the email cannot open is its text, a
// picture the email cannot show is left out, and a numbered list's start is held to its bounds.
function fitBlocks(editor: Editor, blocks: Editor['document'] = editor.document) {
  for (const block of blocks) {
    if (
      block.type === 'image' &&
      block.props.url !== '' &&
      !sendable(block.props.url, PICTURE_SCHEMES)
    ) {
      editor.removeBlocks([block])
      continue
    }
    const changes = fitProps(block.props)
    const content = block.content && fitContent(block.content)
    if (Object.keys(changes).length > 0 || content !== block.content) {
      editor.updateBlock(block, { props: changes, ...(content && { content }) })
    }
    fitBlocks(editor, block.children)
  }
}

function fitProps(props: EditorBlock['props']) {
  const start = 'start' in props ? props.start : undefined
  return {
    ...('level' in props && props.level > TOP_LEVEL && { level: TOP_LEVEL }),
    ...(typeof start === 'number' &&
      (start < START.min || start > START.max || !Number.isInteger(start)) && {
        start: Math.min(Math.max(Math.trunc(start), START.min), START.max),
      }),
    ...('textColor' in props && !COLORS.has(props.textColor) && { textColor: 'default' }),
    ...('backgroundColor' in props &&
      !COLORS.has(props.backgroundColor) && {
        backgroundColor: 'default',
      }),
  }
}

function fitContent(content: Inline[]) {
  const fitted = content.flatMap((node) => fitNode(node))
  return fitted.length === content.length && fitted.every((node, index) => node === content[index])
    ? content
    : fitted
}

function fitText(node: TextNode): TextNode {
  const { textColor, backgroundColor } = node.styles
  const invalidText = textColor !== undefined && !COLORS.has(textColor)
  const invalidBackground = backgroundColor !== undefined && !COLORS.has(backgroundColor)
  if (!invalidText && !invalidBackground) {
    return node
  }
  const styles = { ...node.styles }
  if (invalidText) {
    delete styles.textColor
  }
  if (invalidBackground) {
    delete styles.backgroundColor
  }
  return { ...node, styles }
}

// A link the email cannot open becomes plain text. Keep unchanged nodes by identity so a
// paste only rewrites the blocks that need it.
function fitNode(node: Inline): Inline[] {
  switch (node.type) {
    case 'variable':
      return [node]
    case 'text':
      return [fitText(node)]
    case 'link': {
      const content = node.content.map((text) => fitText(text))
      if (!sendable(node.href, LINK_SCHEMES)) {
        return content
      }
      return [content.some((text, i) => text !== node.content[i]) ? { ...node, content } : node]
    }
  }
  throw new Error('Unexpected inline content', { cause: node satisfies never })
}

// Named colors use the email's light palette even when the editor menus are dark (ADR 0218).
const highlights = Object.fromEntries(
  Object.entries(COLORS_DEFAULT).flatMap(([name, { text, background }]) => [
    [`${name}Text`, text],
    [`${name}Background`, background],
  ]),
)

function theme(style: MessageStyle): Theme {
  return {
    textColor: {
      primary: 'var(--mantine-color-text)',
      menu: 'var(--mantine-color-text)',
      tooltip: 'var(--mantine-color-text)',
      hovered: 'var(--mantine-color-text)',
      selected: 'var(--mantine-primary-color-contrast)',
      disabled: 'var(--mantine-color-dimmed)',
      muted: 'var(--mantine-color-dimmed)',
    },
    backgroundColor: {
      editor: style.backgroundColor,
      menu: 'var(--mantine-color-body)',
      tooltip: 'var(--mantine-color-default-hover)',
      hovered: 'var(--mantine-color-default-hover)',
      selected: 'var(--mantine-primary-color-filled)',
      disabled: 'var(--mantine-color-default-hover)',
    },
    border: { color: 'var(--mantine-color-default-border)' },
    shadow: { default: 'var(--mantine-shadow-sm)', subtle: 'var(--mantine-shadow-xs)' },
    fontFamily: { default: 'var(--mantine-font-family)' },
    elements: {
      editor: {
        fontFamily: style.bodyFont,
        color: style.textColor,
        radius: 'var(--mantine-radius-sm)',
      },
      highlight: highlights,
    },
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

// An item of the "/" menu: the button, or one of BlockNote's under its key in BlockNote's dictionary.
export type MenuItem =
  | 'button'
  | 'paragraph'
  | 'heading'
  | 'heading_2'
  | 'heading_3'
  | 'bullet_list'
  | 'numbered_list'
  | 'quote'
  | 'image'
  | 'divider'
  | 'emoji'

function normalizeDocumentLinks(
  blocks: EditorBlock[],
  normalizeLink: (href: string) => string,
): EditorBlock[] {
  return blocks.map((block) => {
    const children = normalizeDocumentLinks(block.children, normalizeLink)
    if (!block.content) {
      return { ...block, children }
    }
    const content = block.content.map((node) =>
      node.type === 'link' ? { ...node, href: normalizeLink(node.href) } : node,
    )
    return { ...block, children, content }
  })
}

export interface EmailBlocksEditorProps {
  language: string
  labels: Labels
  // The items the "/" menu offers; all of them when absent. It limits the menu alone: a document may
  // hold any Email block.
  menuItems?: readonly MenuItem[]
  expanded: boolean
  onCollapse: () => void
  // The message's document as stored, or null for a message with nothing written yet.
  initial: EmailBlock[] | null
  onChange: (doc: EditorBlock[]) => void
  // Applied to inline links in the emitted document without changing the editor's own state.
  normalizeLink: (href: string) => string
  // The message's style: the sheet draws the message in it.
  messageStyle: MessageStyle
  // The merge tags the `{{` menu offers.
  variables: readonly string[]
  // The names properties are under (`event.properties.`): the `{{` menu takes a property typed
  // under one.
  propertyPaths: readonly string[]
  // Stores a picture put into the message; null on an instance with no storage for uploads, where
  // a picture goes in by its address.
  upload: ((file: File) => Promise<string>) | null
}

export function EmailBlocksEditor({
  labels,
  language,
  menuItems,
  initial,
  onChange,
  normalizeLink,
  messageStyle: style,
  expanded,
  onCollapse,
  variables,
  propertyPaths,
  upload,
}: EmailBlocksEditorProps) {
  const scheme = useComputedColorScheme('light')
  const dictionary = useMemo(() => {
    const own = DICTIONARIES[language] ?? locales.en
    return {
      ...own,
      placeholders: { ...own.placeholders, default: labels.placeholder },
    }
  }, [labels.placeholder, language])
  const editor = useCreateBlockNote({
    schema,
    dictionary,
    // The text field is named as the message it holds. Escape is the editor's while the caret is
    // there, to close BlockNote's menus: Mantine's mark keeps a dialog around the editor open.
    domAttributes: {
      editor: {
        'aria-label': labels.label,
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
  })
  // One theme while the style holds: BlockNote sets the theme's variables again for a new one.
  const editorTheme = useMemo(() => theme(style), [style])

  const slashItems = (): DefaultReactSuggestionItem[] => {
    const items = getDefaultReactSlashMenuItems(editor)
    // The Button is one of BlockNote's basic blocks. The menu heads each run of one group's items,
    // so it goes right after the last of them, not at the end under a second heading.
    const basic = dictionary.slash_menu.paragraph.group
    const button: DefaultReactSuggestionItem = {
      title: labels.buttonItem,
      subtext: labels.buttonItemHint,
      aliases: ['button', 'cta'],
      group: basic,
      icon: <IconClick size={18} />,
      onItemClick: () => {
        // A button is not saved without its text and address: it comes with a text, and the
        // Member gives it its address.
        const block: typeof schema.PartialBlock = {
          type: 'button',
          props: { text: labels.buttonDefaultText },
        }
        insertOrUpdateBlockForSlashMenu(editor, block)
      },
    }
    const all = items.toSpliced(items.findLastIndex((item) => item.group === basic) + 1, 0, button)
    if (menuItems === undefined) {
      return all
    }
    // The items carry their titles alone, which name them.
    const titles = new Set(
      menuItems.map((key) =>
        key === 'button' ? labels.buttonItem : dictionary.slash_menu[key].title,
      ),
    )
    return all.filter((item) => titles.has(item.title))
  }
  const insertVariable = (name: string) => {
    editor.insertInlineContent([{ type: 'variable', props: { name, fallback: '' } }, ' '])
  }
  // The merge tags, each path a property's name is typed under, and the property typed. The paths
  // hold the menu open while a name is typed: BlockNote closes it three characters after it last
  // had an item.
  const variableItems = (query: string): DefaultReactSuggestionItem[] => {
    const typed = typedProperty(propertyPaths, query)
    const names = typed === null ? variables : [...variables, typed]
    return [
      ...names.map((name) => ({ title: name, onItemClick: () => insertVariable(name) })),
      ...propertyPaths.map((path) => ({
        title: path,
        subtext: labels.propertyHint,
        // The menu opens again with the path typed, for the property's name.
        onItemClick: () => {
          editor.getExtension(SuggestionMenu)?.openSuggestionMenu('{{')
          editor.insertInlineContent(path)
        },
      })),
    ]
  }

  const view = (
    <LabelsContext value={labels}>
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
              onChange={() => onChange(normalizeDocumentLinks(editor.document, normalizeLink))}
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
                getItems={async (query) => filterSuggestionItems(variableItems(query), query)}
              />
            </BlockNoteView>
          </Box>
        </BlockNoteContext.Provider>
      </StyleContext>
    </LabelsContext>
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
      <Modal.Content aria-label={labels.label}>
        <Modal.Body>
          {view}
          <Affix withinPortal={false} position={{ bottom: 'md', right: 'md' }}>
            <Button
              size="compact-sm"
              variant="default"
              leftSection={<IconMinimize size={14} />}
              onClick={onCollapse}
            >
              {labels.collapse}
            </Button>
          </Affix>
        </Modal.Body>
      </Modal.Content>
    </Modal.Root>
  ) : (
    view
  )
}

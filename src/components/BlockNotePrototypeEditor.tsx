// PROTOTYPE, throwaway: a BlockNote editor with the restricted email schema. Not production code;
// it answers whether BlockNote fits the message editor. Nothing imports it but the prototype page.
import {
  BlockNoteSchema,
  createHeadingBlockSpec,
  defaultBlockSpecs,
  defaultInlineContentSpecs,
  defaultStyleSpecs,
  filterSuggestionItems,
  insertOrUpdateBlockForSlashMenu,
} from '@blocknote/core'
import type {
  Block,
  BlockNoteEditor,
  BlockSchema,
  InlineContentSchema,
  PartialBlock,
  StyleSchema,
} from '@blocknote/core'
import { BlockNoteView } from '@blocknote/mantine'
import type { Theme } from '@blocknote/mantine'
import {
  BlockNoteContext,
  createReactBlockSpec,
  createReactInlineContentSpec,
  getDefaultReactSlashMenuItems,
  SuggestionMenuController,
  useCreateBlockNote,
} from '@blocknote/react'
import type { DefaultReactSuggestionItem } from '@blocknote/react'
import {
  Badge,
  Button,
  Group,
  Popover,
  SegmentedControl,
  Stack,
  TextInput,
  useComputedColorScheme,
} from '@mantine/core'
import { IconClick } from '@tabler/icons-react'

// The demo list of variables the `{{` menu offers.
const VARIABLES = ['first_name', 'last_name', 'email', 'company', 'unsubscribe_url']

const ALIGN = { left: 'flex-start', center: 'center', right: 'flex-end' } as const

// The button block: no editable content, its text, address and alignment are props edited in a
// popover drawn with Mantine.
const createButton = createReactBlockSpec(
  {
    type: 'button',
    propSchema: {
      text: { default: 'Click me' },
      url: { default: '' },
      alignment: { default: 'center', values: ['left', 'center', 'right'] },
    },
    content: 'none',
  },
  {
    render: ({ block, editor }) => (
      <Group justify={ALIGN[block.props.alignment]} w="100%" contentEditable={false}>
        <Popover position="bottom" withArrow trapFocus>
          <Popover.Target>
            <Button leftSection={<IconClick size={14} />}>{block.props.text}</Button>
          </Popover.Target>
          <Popover.Dropdown>
            <Stack gap="xs" w={280}>
              <TextInput
                label="Text"
                value={block.props.text}
                onChange={(event) => {
                  editor.updateBlock(block, { props: { text: event.currentTarget.value } })
                }}
              />
              <TextInput
                label="URL"
                value={block.props.url}
                onChange={(event) => {
                  editor.updateBlock(block, { props: { url: event.currentTarget.value } })
                }}
              />
              <SegmentedControl
                data={['left', 'center', 'right']}
                value={block.props.alignment}
                onChange={(value) => {
                  editor.updateBlock(block, {
                    props: { alignment: value as keyof typeof ALIGN },
                  })
                }}
              />
            </Stack>
          </Popover.Dropdown>
        </Popover>
      </Group>
    ),
  },
)

// The variable: an atom in the text, stored as its name and sent as Liquid `{{ name }}`.
const Variable = createReactInlineContentSpec(
  {
    type: 'variable',
    propSchema: { name: { default: 'first_name' } },
    content: 'none',
  },
  {
    render: ({ inlineContent }) => (
      <Badge component="span" variant="light" radius="sm" tt="none">
        {`{{ ${inlineContent.props.name} }}`}
      </Badge>
    ),
  },
)

// All three spec maps are passed: one left out falls back to every default.
export const prototypeSchema = BlockNoteSchema.create({
  blockSpecs: {
    paragraph: defaultBlockSpecs.paragraph,
    // @ts-expect-error -- PROTOTYPE: BlockNote 0.57.1's own spec fails its constraint under exactOptionalPropertyTypes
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
    // @ts-expect-error -- PROTOTYPE: BlockNote 0.57.1's own spec fails its constraint under exactOptionalPropertyTypes
    bold: defaultStyleSpecs.bold,
    // @ts-expect-error -- PROTOTYPE: BlockNote 0.57.1's own spec fails its constraint under exactOptionalPropertyTypes
    italic: defaultStyleSpecs.italic,
    // @ts-expect-error -- PROTOTYPE: BlockNote 0.57.1's own spec fails its constraint under exactOptionalPropertyTypes
    underline: defaultStyleSpecs.underline,
    // @ts-expect-error -- PROTOTYPE: BlockNote 0.57.1's own spec fails its constraint under exactOptionalPropertyTypes
    strike: defaultStyleSpecs.strike,
    textColor: defaultStyleSpecs.textColor,
    backgroundColor: defaultStyleSpecs.backgroundColor,
  },
})

// PROTOTYPE: BlockNote 0.57.1's heading spec has an optional `isToggleable` prop, which under the
// repo's `exactOptionalPropertyTypes` fails BlockNote's own `PropSchema` constraint, so the schema's
// inferred types collapse; the prototype works with the generic schema types instead.
type PrototypeEditor = BlockNoteEditor<BlockSchema, InlineContentSchema, StyleSchema>
export type PrototypeBlock = Block<BlockSchema, InlineContentSchema, StyleSchema>
export type PrototypePartialBlock = PartialBlock<BlockSchema, InlineContentSchema, StyleSchema>

function slashItems(editor: PrototypeEditor): DefaultReactSuggestionItem[] {
  const defaults = getDefaultReactSlashMenuItems(editor).filter(
    (item) => !('key' in item && item.key === 'emoji'),
  )
  return [
    ...defaults,
    {
      title: 'Button',
      subtext: 'A call to action',
      aliases: ['button', 'cta'],
      group: 'Basic blocks',
      icon: <IconClick size={18} />,
      onItemClick: () => {
        insertOrUpdateBlockForSlashMenu(editor, { type: 'button' })
      },
    },
  ]
}

function variableItems(editor: PrototypeEditor): DefaultReactSuggestionItem[] {
  return VARIABLES.map((name) => ({
    title: name,
    onItemClick: () => {
      editor.insertInlineContent([{ type: 'variable', props: { name } } as unknown as string, ' '])
    },
  }))
}

// The theme of the editor derived from the app's Mantine theme: every value is a Mantine CSS
// variable, so it resolves to the scheme the app has (BlockNote writes these as inline `--bn-*`
// variables on its root). The nine highlight colours are left as BlockNote's own.
const MANTINE_THEME: Theme = {
  colors: {
    editor: { text: 'var(--mantine-color-text)', background: 'var(--mantine-color-body)' },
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
  },
  // Mantine's default radius (sm, 0.25rem); the Theme type takes a number of pixels.
  borderRadius: 4,
  fontFamily: 'var(--mantine-font-family)',
}

// How the editor is told the app's scheme, to compare the three ways:
// - `context`: the Mantine-derived Theme, with the app's computed scheme given through BlockNote's
//   own context (BlockNoteView reads `colorSchemePreference` from a parent BlockNoteContext);
// - `object`: the Mantine-derived Theme alone (BlockNoteView then takes the scheme from the OS);
// - `string`: `theme="light" | "dark"` from the app's computed scheme, BlockNote's own palette.
export type ThemeMode = 'context' | 'object' | 'string'

export function BlockNotePrototypeEditor({
  initialContent,
  upload,
  themeMode,
  onChange,
}: {
  initialContent: PrototypePartialBlock[]
  upload: (file: File) => Promise<string>
  themeMode: ThemeMode
  onChange: (document: PrototypeBlock[]) => void
}) {
  const scheme = useComputedColorScheme('light')
  // PROTOTYPE: under the repo's `exactOptionalPropertyTypes` the hook's inference falls back to the
  // default schema, so the editor is cast to the schema's own type.
  const editor = useCreateBlockNote({
    schema: prototypeSchema,
    initialContent,
    uploadFile: upload,
    // PROTOTYPE: test whether the content takes the app's font without BlockNote's default styles.
    defaultStyles: new URLSearchParams(window.location.search).get('defaultStyles') !== 'off',
  }) as unknown as PrototypeEditor
  // PROTOTYPE: reachable from the browser console for the checks.
  ;(window as unknown as { bnEditor: unknown }).bnEditor = editor

  const view = (
    <BlockNoteView
      editor={editor}
      theme={themeMode === 'string' ? scheme : MANTINE_THEME}
      slashMenu={false}
      // PROTOTYPE: by default the floating UI portals into the editor's own container, and a menu
      // that opens to the left of the side menu goes under the AppShell's navbar; `?portal=body`
      // tries BlockNote's documented `portalElements` instead.
      {...(new URLSearchParams(window.location.search).get('portal') === 'body' && {
        portalElements: { default: document.body },
      })}
      onChange={() => {
        onChange(editor.document)
      }}
    >
      <SuggestionMenuController
        triggerCharacter="/"
        getItems={async (query) => filterSuggestionItems(slashItems(editor), query)}
      />
      <SuggestionMenuController
        triggerCharacter="{{"
        getItems={async (query) => filterSuggestionItems(variableItems(editor), query)}
      />
    </BlockNoteView>
  )

  return themeMode === 'context' ? (
    <BlockNoteContext.Provider value={{ colorSchemePreference: scheme }}>
      {view}
    </BlockNoteContext.Provider>
  ) : (
    view
  )
}

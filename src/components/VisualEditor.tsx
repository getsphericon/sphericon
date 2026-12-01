import {
  ActionIcon,
  Button,
  Divider,
  Group,
  Menu,
  Paper,
  Popover,
  Stack,
  TextInput,
  Tooltip,
} from '@mantine/core'
import { getHotkeyHandler, useDisclosure } from '@mantine/hooks'
import { EmailEditor } from '@react-email/editor'
import type { EmailEditorRef } from '@react-email/editor'
import {
  IconArrowBackUp,
  IconArrowForwardUp,
  IconBold,
  IconH1,
  IconH2,
  IconItalic,
  IconLink,
  IconList,
  IconListNumbers,
  IconQuote,
  IconStrikethrough,
  IconUnderline,
} from '@tabler/icons-react'
import { useEditorState } from '@tiptap/react'
import type { ComponentType } from 'react'
import { useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import * as z from 'zod'

import type { EditorTheme } from '../utils/brandTheme.ts'
import { docCodec } from '../utils/messageDoc.ts'
import type { MessageDoc } from '../utils/messageDoc.ts'
import { PropertyTagInsert } from './PropertyTagInsert.tsx'

export interface VisualEditorProps {
  // The document the editor opens with; read once, the editor owns it afterwards.
  initial: MessageDoc | null
  onChange: (doc: MessageDoc) => void
  variables: readonly string[]
  // The Events whose property it offers by name (PropertyTagInsert): an Automation's message binds
  // the one its Enrollment began on (#752) and those earlier Wait for events arrived on (ADR 0136).
  propertySources: readonly string[]
  // The editor's theme, read once when the editor mounts: it writes the theme into a document that
  // has none, so it is the Brand kit's palette for a message that is being authored.
  theme: EditorTheme
}

type Editor = NonNullable<EmailEditorRef['editor']>
type Chain = ReturnType<Editor['chain']>

interface ToolbarButton {
  label: string
  Icon: ComponentType<{ size?: number }>
  // The command, chained after the editor takes focus.
  command: (chain: Chain) => Chain
  // Whether the selection is in what the button toggles; a button that toggles nothing has none.
  active?: (editor: Editor) => boolean
  enabled?: (editor: Editor) => boolean
}

// What makes a button toggle a mark or a node of the type on the selection (of the attributes: a
// heading's level): its command, and pressed while the selection is in one.
function toggles(
  type: string,
  command: ToolbarButton['command'],
  attributes?: Record<string, unknown>,
): Pick<ToolbarButton, 'command' | 'active'> {
  return { command, active: (editor) => editor.isActive(type, attributes) }
}

function EditorToolbar({ editor }: { editor: Editor }) {
  const { t } = useTranslation()
  // The toolbar shows the state of the selection, so it redraws on every transaction.
  useEditorState({ editor, selector: ({ transactionNumber }) => transactionNumber })

  const [linkOpen, link] = useDisclosure(false)
  const [href, setHref] = useState('')

  const groups: ToolbarButton[][] = [
    [
      {
        label: t(($) => $.messageEditor.toolbar.undo),
        Icon: IconArrowBackUp,
        enabled: (e) => e.can().undo(),
        command: (chain) => chain.undo(),
      },
      {
        label: t(($) => $.messageEditor.toolbar.redo),
        Icon: IconArrowForwardUp,
        enabled: (e) => e.can().redo(),
        command: (chain) => chain.redo(),
      },
    ],
    [
      {
        label: t(($) => $.messageEditor.toolbar.heading1),
        Icon: IconH1,
        ...toggles('heading', (chain) => chain.toggleHeading({ level: 1 }), { level: 1 }),
      },
      {
        label: t(($) => $.messageEditor.toolbar.heading2),
        Icon: IconH2,
        ...toggles('heading', (chain) => chain.toggleHeading({ level: 2 }), { level: 2 }),
      },
    ],
    [
      {
        label: t(($) => $.messageEditor.toolbar.bold),
        Icon: IconBold,
        ...toggles('bold', (chain) => chain.toggleBold()),
      },
      {
        label: t(($) => $.messageEditor.toolbar.italic),
        Icon: IconItalic,
        ...toggles('italic', (chain) => chain.toggleItalic()),
      },
      {
        label: t(($) => $.messageEditor.toolbar.underline),
        Icon: IconUnderline,
        ...toggles('underline', (chain) => chain.toggleUnderline()),
      },
      {
        label: t(($) => $.messageEditor.toolbar.strike),
        Icon: IconStrikethrough,
        ...toggles('strike', (chain) => chain.toggleStrike()),
      },
    ],
    [
      {
        label: t(($) => $.messageEditor.toolbar.bulletList),
        Icon: IconList,
        ...toggles('bulletList', (chain) => chain.toggleBulletList()),
      },
      {
        label: t(($) => $.messageEditor.toolbar.orderedList),
        Icon: IconListNumbers,
        ...toggles('orderedList', (chain) => chain.toggleOrderedList()),
      },
      {
        label: t(($) => $.messageEditor.toolbar.quote),
        Icon: IconQuote,
        ...toggles('blockquote', (chain) => chain.toggleBlockquote()),
      },
    ],
  ]

  const applyLink = () => {
    const chain = editor.chain().focus().extendMarkRange('link')
    if (href.trim() === '') {
      chain.unsetLink().run()
    } else {
      chain.setLink({ href: href.trim() }).run()
    }
    link.close()
  }

  return (
    <Group gap={4} role="toolbar" aria-label={t(($) => $.messageEditor.toolbar.label)}>
      {groups.map((group, index) => (
        <Group key={group[0]?.label} gap={2}>
          {index > 0 ? <Divider orientation="vertical" mr={2} /> : null}
          {group.map(({ label, Icon, command, active, enabled }) => {
            const pressed = active?.(editor) ?? false
            return (
              <Tooltip key={label} label={label}>
                <ActionIcon
                  variant={pressed ? 'filled' : 'default'}
                  aria-label={label}
                  aria-pressed={pressed}
                  disabled={enabled ? !enabled(editor) : false}
                  // Keeps the selection in the editor when the button is pressed.
                  onMouseDown={(event) => event.preventDefault()}
                  onClick={() => {
                    command(editor.chain().focus()).run()
                  }}
                >
                  <Icon size={16} />
                </ActionIcon>
              </Tooltip>
            )
          })}
        </Group>
      ))}
      <Divider orientation="vertical" />
      <Popover opened={linkOpen} onChange={link.set} withArrow>
        <Popover.Target>
          <Tooltip label={t(($) => $.messageEditor.toolbar.link)}>
            <ActionIcon
              variant={editor.isActive('link') ? 'filled' : 'default'}
              aria-label={t(($) => $.messageEditor.toolbar.link)}
              onMouseDown={(event) => event.preventDefault()}
              onClick={() => {
                setHref(String(editor.getAttributes('link').href ?? ''))
                link.toggle()
              }}
            >
              <IconLink size={16} />
            </ActionIcon>
          </Tooltip>
        </Popover.Target>
        <Popover.Dropdown>
          <Group gap="xs" align="flex-end">
            <TextInput
              size="xs"
              aria-label={t(($) => $.messageEditor.toolbar.linkUrl)}
              placeholder="https://"
              value={href}
              onChange={(event) => setHref(event.currentTarget.value)}
              onKeyDown={getHotkeyHandler([['Enter', applyLink]])}
            />
            <Button size="xs" onClick={applyLink}>
              {t(($) => $.messageEditor.toolbar.linkApply)}
            </Button>
          </Group>
        </Popover.Dropdown>
      </Popover>
    </Group>
  )
}

// The only module that imports the editor, so MessageEditor loads it lazily and a page that
// edits no message never pays for it.
export function VisualEditor({
  initial,
  onChange,
  variables,
  propertySources,
  theme,
}: VisualEditorProps) {
  const { t } = useTranslation()
  const [tiptap, setTiptap] = useState<Editor | null>(null)

  // Opening the menu moves the editor's selection to the start of the message, so the caret is
  // remembered while the editor has focus and the tag goes there.
  const caret = useRef<number | null>(null)

  const insertVariable = (name: string) => {
    const tag = `{{ ${name} }}`
    if (caret.current === null) {
      tiptap?.chain().focus().insertContent(tag).run()
    } else {
      tiptap?.chain().insertContentAt(caret.current, tag).focus().run()
    }
  }

  return (
    <Stack gap="xs">
      <Group>
        <Menu>
          <Menu.Target>
            <Button variant="default" size="xs" disabled={tiptap === null}>
              {t(($) => $.messageEditor.insertVariable)}
            </Button>
          </Menu.Target>
          <Menu.Dropdown>
            {variables.map((name) => (
              <Menu.Item key={name} onClick={() => insertVariable(name)}>
                {name}
              </Menu.Item>
            ))}
          </Menu.Dropdown>
        </Menu>
        <PropertyTagInsert
          sources={propertySources}
          disabled={tiptap === null}
          onInsert={insertVariable}
        />
      </Group>
      {tiptap ? <EditorToolbar editor={tiptap} /> : null}
      {/* The sheet is white and its text black in both app schemes, on purpose: it is a preview of the
          email, and the email does not follow the app's scheme. The editor's basic theme sets no
          colors of its own, so without this the message would turn dark in the dark scheme while
          the recipient sees it on white. A Brand kit's colors are explicit in the document and
          win over these. The frame also has a minimum height, and a click anywhere on it puts
          the caret at the end. */}
      <Paper
        withBorder
        p="md"
        mih={320}
        bg="white"
        c="black"
        onClick={() => {
          tiptap?.commands.focus('end')
        }}
      >
        <EmailEditor
          theme={theme}
          {...(initial && { content: initial })}
          placeholder={t(($) => $.messageEditor.placeholder)}
          onReady={(current) => {
            // The editable area is a textbox of its own, which the editor leaves without a name. Set on
            // its element: ProseMirror keeps an attribute it did not set, while `editorProps` would be
            // replaced the next time the editor's options change.
            current.editor?.view.dom.setAttribute(
              'aria-label',
              t(($) => $.messageEditor.label),
            )
            current.editor?.on('selectionUpdate', ({ editor: instance }) => {
              if (instance.isFocused) {
                caret.current = instance.state.selection.to
              }
            })
            setTiptap(current.editor)
          }}
          // Through its JSON text: the editor's theme leaves `undefined` values in the document, which
          // are not JSON and which the API's document object cannot carry.
          onUpdate={(current) => onChange(z.decode(docCodec, JSON.stringify(current.getJSON())))}
        />
      </Paper>
    </Stack>
  )
}

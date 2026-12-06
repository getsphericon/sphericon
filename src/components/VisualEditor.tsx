import { Group, Paper, Stack } from '@mantine/core'
import { EmailEditor } from '@react-email/editor'
import type { EmailEditorRef } from '@react-email/editor'
import { Inspector } from '@react-email/editor/ui'
import type { ReactNode } from 'react'
import { useCallback, useEffect, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import * as z from 'zod'

import { useNotify } from '../hooks/useNotify.ts'
import type { EditorTheme } from '../utils/brandTheme.ts'
import { mergeTag } from '../utils/mergeTags.ts'
import { docCodec } from '../utils/messageDoc.ts'
import type { MessageDoc } from '../utils/messageDoc.ts'
import type { PictureUploads, UploadImage } from '../utils/pictures.ts'
import { InsertImage } from './InsertImage.tsx'
import { MergeTagMenu } from './MergeTagMenu.tsx'

import { editable, inspector } from './VisualEditor.module.css'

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
  // The surface's own controls beside the merge tags (a Broadcast's template).
  actions?: ReactNode
  // How a picture dropped, pasted or chosen in "Insert image" is uploaded: the upload, whose
  // rejection takes the picture out (the upload tells the Member why), or why nothing uploads (the
  // instance has no storage), which the dialog says, and so does a toast when a picture dropped or
  // pasted is taken out.
  uploads: PictureUploads
}

type Editor = NonNullable<EmailEditorRef['editor']>

// The editor adds its image node to the schema only with an upload function; without the node it
// drops a whole document that holds an image, text included. Where upload is not offered the
// function refuses, as the server render's does (packages/emaildoc).
const refuseUpload: UploadImage = async () => Promise.reject(new Error('upload is not available'))

// The only module that imports the editor, so MessageEditor loads it lazily and a page that
// edits no message never pays for it.
export function VisualEditor({
  initial,
  onChange,
  variables,
  propertySources,
  theme,
  actions,
  uploads,
}: VisualEditorProps) {
  const { t } = useTranslation()
  const notify = useNotify()
  const [tiptap, setTiptap] = useState<Editor | null>(null)

  // The editor builds its image node with the first function it is given and keeps it, so the one it
  // gets never changes and calls the caller's latest through a ref: the upload, or without one the
  // refusal, which tells the Member why.
  const upload = useRef<UploadImage>(refuseUpload)
  useEffect(() => {
    upload.current =
      'upload' in uploads
        ? uploads.upload
        : async (file) => {
            notify({
              outcome: 'error',
              title: t(($) => $.messageEditor.uploadFailedTitle),
              message: uploads.off,
            })
            return refuseUpload(file)
          }
  }, [uploads, notify, t])
  const onUploadImage = useCallback<UploadImage>(async (file) => upload.current(file), [])

  // Opening the menu or the dialog moves the editor's selection to the start of the message, so the
  // caret is remembered while the editor has focus and the tag or the picture goes there.
  const caret = useRef<number | null>(null)

  const insertVariable = (name: string) => {
    const tag = mergeTag(name)
    if (caret.current === null) {
      tiptap?.chain().focus().insertContent(tag).run()
    } else {
      tiptap?.chain().insertContentAt(caret.current, tag).focus().run()
    }
  }

  // A picture is a block of its own: placed at the caret, it goes between the blocks around it.
  const insertImage = (src: string) => {
    const picture = { type: 'image', attrs: { src } }
    if (caret.current === null) {
      tiptap?.chain().focus().insertContent(picture).run()
    } else {
      tiptap?.chain().insertContentAt(caret.current, picture).focus().run()
    }
  }

  // A file chosen in "Insert image" goes in as a dropped one does: shown at the caret at once from a
  // local `blob:` address, which a Save refuses, then given its public address once the upload
  // answers, or taken out when it fails. The editor's own flow for a dropped file is not exported,
  // and its file-pick command opens a picker of its own at the editor's selection, which the dialog
  // has moved away from the caret, so this one follows it (@react-email/editor's upload-flow.ts).
  const uploadAtCaret: UploadImage = async (file) => {
    const local = URL.createObjectURL(file)
    insertImage(local)
    const picture = await onUploadImage(file).catch((error: unknown) => {
      replacePicture(tiptap, local, null)
      URL.revokeObjectURL(local)
      throw error
    })
    replacePicture(tiptap, local, picture.url)
    URL.revokeObjectURL(local)
    return picture
  }

  return (
    <Stack gap="xs">
      <Group gap="xs">
        <MergeTagMenu
          tags={variables}
          sources={propertySources}
          disabled={tiptap === null}
          onInsert={insertVariable}
        />
        <InsertImage
          disabled={tiptap === null}
          uploads={'upload' in uploads ? { upload: uploadAtCaret } : uploads}
          onInsert={insertImage}
        />
        {actions}
      </Group>
      {/* The sheet is white and its text black in both app schemes, on purpose: it is a preview of the
          email, and the email does not follow the app's scheme. The editor's basic theme sets no
          colors of its own, so without this the message would turn dark in the dark scheme while
          the recipient sees it on white. A Brand kit's colors are explicit in the document and
          win over these; the editor's menus and Inspector stay light too (editorCssVariables.ts).
          The sheet has a fixed height, and a click on it outside the text puts the caret at
          the end. The rest is the editor's own UI: its menu over the selected text, `/` for the
          blocks, and the Inspector beside the text, a child of EmailEditor as its documentation
          places it. */}
      <Paper
        withBorder
        display="flex"
        p="md"
        h={560}
        bg="white"
        c="black"
        onClick={(event) => {
          // Only on the sheet around the text: a click in the text is the editor's, and moving the
          // caret then would undo the selection the click made.
          if (
            event.target === event.currentTarget ||
            event.target === tiptap?.view.dom.parentElement
          ) {
            tiptap?.commands.focus('end')
          }
        }}
      >
        <EmailEditor
          className={editable}
          theme={theme}
          {...(initial && { content: initial })}
          placeholder={t(($) => $.messageEditor.placeholder)}
          onUploadImage={onUploadImage}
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
        >
          <Inspector.Root className={inspector} aria-label={t(($) => $.messageEditor.inspector)}>
            <Inspector.Breadcrumb />
            <Inspector.Document />
            <Inspector.Node />
            <Inspector.Text />
          </Inspector.Root>
        </EmailEditor>
      </Paper>
    </Stack>
  )
}

// replacePicture gives the picture at the address from the address to, or takes it out for null.
// An editor gone since (its dialog closed) is left as it is.
function replacePicture(editor: Editor | null, from: string, to: string | null) {
  if (editor === null || editor.isDestroyed) {
    return
  }
  const { state } = editor
  const found: number[] = []
  state.doc.descendants((node, pos) => {
    if (node.type.name === 'image' && node.attrs.src === from) {
      found.push(pos)
    }
    return found.length === 0
  })
  const [at] = found
  const node = at === undefined ? null : state.doc.nodeAt(at)
  if (at === undefined || node === null) {
    return
  }
  editor.view.dispatch(
    to === null
      ? state.tr.delete(at, at + node.nodeSize)
      : state.tr.setNodeMarkup(at, undefined, { ...node.attrs, src: to }),
  )
}

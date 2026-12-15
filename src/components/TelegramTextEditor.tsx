import { Box, Button, FileButton, Group, Image, Input, Skeleton, Stack } from '@mantine/core'
import { RichTextEditor } from '@mantine/tiptap'
import type { RichTextEditorProps } from '@mantine/tiptap'
import { IconEyeOff, IconPhoto } from '@tabler/icons-react'
import { useEditor, useEditorState } from '@tiptap/react'
import type { Editor } from '@tiptap/react'
import { useLatest } from 'ahooks'
import type { ReactNode, Ref } from 'react'
import { useImperativeHandle, useState } from 'react'
import { useTranslation } from 'react-i18next'

import { mergeTag } from '../utils/mergeTags.ts'
import { isPictureAddress, PICTURE_FILES } from '../utils/pictures.ts'
import type { UploadImage } from '../utils/pictures.ts'
import { TELEGRAM_PARSE_OPTIONS, telegramExtensions } from './telegram/telegramExtensions.ts'
import { editorToTelegram, telegramToEditor } from './telegram/telegramHtml.ts'

import { editor as editorClass } from './TelegramTextEditor.module.css'

// Mantine's declarations are CommonJS, so under `nodenext` they read Tiptap's CommonJS declarations
// (index.d.cts) where this file reads its ES module's (index.d.ts): one Editor class, declared
// twice, which TypeScript holds unrelated. The editor handed over is the very one Mantine expects.
const forMantine = (editor: Editor) =>
  // oxlint-disable-next-line typescript/no-unsafe-type-assertion -- the same class, declared twice (above)
  editor as unknown as RichTextEditorProps['editor']

// What the surface does to the text from outside the editor: its merge-tag picker inserts a tag at
// the caret. The picker stands in the surface's row over its columns (TelegramContentEditor), so the
// text's top lines up with what goes beside it.
export interface TelegramTextEditorHandle {
  insertTag: (tag: string) => void
}

interface Props {
  ref?: Ref<TelegramTextEditorHandle>
  // The text as stored, read once when the editor mounts: the editor owns it from then on.
  initial: string
  onChange: (text: string) => void
  error?: ReactNode
  // What goes under the editor: its counter.
  footer: ReactNode
  // The message's image ('' for none), drawn over the text as Telegram draws a photo over its
  // caption, and how a picture is uploaded: null where the instance stores none, and the image is
  // given by its address outside the editor.
  image: string
  onImage: (url: string) => void
  upload: UploadImage | null
}

// The first picture among files, which a drop or a paste carries.
const pictureOf = (files: FileList | null | undefined) =>
  [...(files ?? [])].find((file) => file.type.startsWith('image/'))

// TelegramTextEditor writes a Telegram message's text (ADR 0078) as Telegram shows it: formatted,
// not as its HTML. The toolbar offers what Telegram's HTML holds and nothing more, so it is the
// list of what a message may carry; the text is stored as Telegram's HTML (telegramHtml.ts). The
// image is part of the editor too: a toolbar control picks it, a picture dropped or pasted on the
// text uploads, and it shows over the text with its replace and remove. A message holds one image,
// so a new picture takes the place of the old. It is its own chunk, loaded when a Telegram message is
// first edited (TelegramContentEditor).
export function TelegramTextEditor({
  ref,
  initial,
  onChange,
  error,
  footer,
  image,
  onImage,
  upload,
}: Props) {
  const { t } = useTranslation()
  const [content] = useState(() => telegramToEditor(initial))
  const [uploading, setUploading] = useState(false)
  // The editor is made once, with the handlers of that render; an upload answers renders later. Both
  // call the latest callbacks, which write over the latest message, not the one they started on.
  const latestOnChange = useLatest(onChange)
  const latestOnImage = useLatest(onImage)

  // A refused upload is told by its toast (useUploadImage) and leaves the image as it was.
  const put = (file: File | null | undefined) => {
    if (file === null || file === undefined || upload === null) {
      return false
    }
    setUploading(true)
    upload(file)
      .then(
        (url) => latestOnImage.current(url),
        () => undefined,
      )
      .finally(() => setUploading(false))
    return true
  }
  const latestPut = useLatest(put)

  const editor = useEditor({
    extensions: telegramExtensions(
      t(($) =>
        upload === null ? $.telegramEditor.placeholder : $.telegramEditor.placeholderWithImage,
      ),
    ),
    content,
    parseOptions: TELEGRAM_PARSE_OPTIONS,
    editorProps: {
      attributes: {
        role: 'textbox',
        'aria-multiline': 'true',
        'aria-label': t(($) => $.messageEditor.label),
      },
      handleDrop: (_view, event) => latestPut.current(pictureOf(event.dataTransfer?.files)),
      // A paste of text from an office app carries a picture of it too: only a paste of a picture
      // alone is taken as the image.
      handlePaste: (_view, event) =>
        event.clipboardData?.getData('text/plain') === ''
          ? latestPut.current(pictureOf(event.clipboardData.files))
          : false,
    },
    onUpdate: ({ editor: e }) => latestOnChange.current(editorToTelegram(e.getHTML())),
  })
  useImperativeHandle(
    ref,
    () => ({ insertTag: (tag) => editor.chain().focus().insertContent(mergeTag(tag)).run() }),
    [editor],
  )
  const pick = (render: (props: { onClick: () => void }) => ReactNode) =>
    upload === null ? null : (
      <FileButton
        accept={PICTURE_FILES}
        onChange={(file) => {
          put(file)
        }}
      >
        {render}
      </FileButton>
    )

  // Over the text, as Telegram draws a photo over its caption: the image, or its place while it
  // uploads.
  let imageArea: ReactNode = null
  if (uploading) {
    imageArea = (
      <Box px="md" pt="md">
        <Skeleton h={160} w={240} />
      </Box>
    )
  } else if (isPictureAddress(image)) {
    imageArea = (
      <Stack px="md" pt="md" gap="xs" align="flex-start">
        <Image
          src={image.trim()}
          alt={t(($) => $.telegramEditor.imageAlt)}
          radius="sm"
          mah={240}
          maw="100%"
          w="auto"
          fit="contain"
        />
        <Group gap="xs">
          {pick((props) => (
            <Button {...props} size="compact-sm" variant="default">
              {t(($) => $.telegramEditor.imageReplace)}
            </Button>
          ))}
          <Button size="compact-sm" variant="default" onClick={() => onImage('')}>
            {t(($) => $.telegramEditor.imageRemove)}
          </Button>
        </Group>
      </Stack>
    )
  }

  return (
    <Stack gap="xs">
      <Input.Wrapper withBlockChildren error={error}>
        <RichTextEditor
          editor={forMantine(editor)}
          className={editorClass}
          data-invalid={error ?? undefined}
        >
          <RichTextEditor.Toolbar>
            <RichTextEditor.ControlsGroup>
              <RichTextEditor.Bold />
              <RichTextEditor.Italic />
              <RichTextEditor.Underline />
              <RichTextEditor.Strikethrough />
              <SpoilerControl editor={editor} />
            </RichTextEditor.ControlsGroup>
            <RichTextEditor.ControlsGroup>
              <RichTextEditor.Link />
              <RichTextEditor.Unlink />
            </RichTextEditor.ControlsGroup>
            <RichTextEditor.ControlsGroup>
              <RichTextEditor.Blockquote />
              <RichTextEditor.Code />
              <RichTextEditor.CodeBlock />
            </RichTextEditor.ControlsGroup>
            {pick((props) => (
              <RichTextEditor.ControlsGroup>
                <RichTextEditor.Control
                  {...props}
                  aria-label={t(($) => $.telegramEditor.imageAdd)}
                  title={t(($) => $.telegramEditor.imageAdd)}
                >
                  <IconPhoto stroke={1.5} size={16} />
                </RichTextEditor.Control>
              </RichTextEditor.ControlsGroup>
            ))}
          </RichTextEditor.Toolbar>
          {imageArea}
          <RichTextEditor.Content />
        </RichTextEditor>
      </Input.Wrapper>
      {footer}
    </Stack>
  )
}

// SpoilerControl toggles Telegram's spoiler, the one mark of Telegram's that Tiptap has no control
// for: drawn as Mantine's own controls are, pressed while the selection is hidden.
function SpoilerControl({ editor }: { editor: Editor }) {
  const { t } = useTranslation()
  const active = useEditorState({ editor, selector: (ctx) => ctx.editor.isActive('spoiler') })
  const label = t(($) => $.telegramEditor.spoiler)
  return (
    <RichTextEditor.Control
      aria-label={label}
      title={label}
      active={active}
      onClick={() => {
        editor.chain().focus().toggleMark('spoiler').run()
      }}
    >
      <IconEyeOff stroke={1.5} size={16} />
    </RichTextEditor.Control>
  )
}

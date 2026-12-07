// PROTOTYPE, throwaway: a page that mounts the BlockNote editor and shows the document it stores.
import { Code, SegmentedControl, Stack, Text, Title } from '@mantine/core'
import { useState } from 'react'

import { BlockNotePrototypeEditor } from '../../components/BlockNotePrototypeEditor.tsx'
import type {
  PrototypeBlock,
  PrototypePartialBlock,
  ThemeMode,
} from '../../components/BlockNotePrototypeEditor.tsx'
import { siteImagesUploadMutation } from '../../generated/site/@tanstack/react-query.gen.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { Route } from '../../routes/workspaces/$workspaceId/blocknote-prototype.tsx'

// A starting document with every block; the rest (a variable, an upload, a colour) is added by hand.
const INITIAL = [
  { type: 'heading', props: { level: 1 }, content: 'Welcome to Acme' },
  {
    type: 'paragraph',
    content: [
      { type: 'text', text: 'Hello, this is ', styles: {} },
      { type: 'text', text: 'bold', styles: { bold: true } },
      { type: 'text', text: ', ', styles: {} },
      { type: 'text', text: 'italic', styles: { italic: true } },
      { type: 'text', text: ' and ', styles: {} },
      {
        type: 'link',
        href: 'https://example.com/?ref={{ email }}',
        content: [{ type: 'text', text: 'a link', styles: {} }],
      },
      { type: 'text', text: '.', styles: {} },
    ],
  },
  { type: 'heading', props: { level: 2 }, content: 'What you get' },
  {
    type: 'bulletListItem',
    content: 'First point',
    children: [{ type: 'bulletListItem', content: 'A nested point' }],
  },
  { type: 'bulletListItem', content: 'Second point' },
  { type: 'numberedListItem', content: 'Step one' },
  { type: 'numberedListItem', content: 'Step two' },
  { type: 'quote', content: 'A quote from a happy customer.' },
  { type: 'divider' },
  {
    type: 'paragraph',
    content: 'A paragraph with a child block under it:',
    children: [{ type: 'paragraph', content: 'An indented child paragraph.' }],
  },
  {
    type: 'image',
    props: {
      url: 'https://placehold.co/1200x400.png',
      name: 'Banner',
      caption: 'A caption under the picture',
    },
  },
  {
    type: 'button',
    props: { text: 'Shop now', url: 'https://example.com/shop', alignment: 'center' },
  },
  { type: 'paragraph' },
  { type: 'heading', props: { level: 3 }, content: 'Small print' },
] as unknown as PrototypePartialBlock[]

export function BlockNotePrototypePage() {
  const { workspaceId } = Route.useParams()
  const [mode, setMode] = useState<ThemeMode>('context')
  const [document, setDocument] = useState<PrototypeBlock[] | null>(null)
  const upload = useResourceMutation({
    mutation: siteImagesUploadMutation(),
    errorTitle: 'Upload failed',
  })

  return (
    <Stack>
      <Title order={2}>BlockNote prototype</Title>
      <SegmentedControl
        data={['context', 'object', 'string']}
        value={mode}
        onChange={(value) => {
          setMode(value as ThemeMode)
        }}
      />
      <BlockNotePrototypeEditor
        key={mode}
        initialContent={INITIAL}
        themeMode={mode}
        upload={async (file) => {
          const image = await upload.mutateAsync({ path: { workspaceId }, body: file })
          return image.url
        }}
        onChange={setDocument}
      />
      <Text fw={600}>Stored document (editor.document)</Text>
      <Code block>{JSON.stringify(document, null, 2)}</Code>
    </Stack>
  )
}

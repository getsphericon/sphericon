import { Box, Button, Group } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { IconMaximize } from '@tabler/icons-react'
import { lazy, Suspense, useState } from 'react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import type { EmailBlock, MessageStyle } from '../generated/site/types.gen.ts'
import { useUploadImage } from '../hooks/useUploadImage.ts'
import { channelTags, NOTHING_BOUND } from '../utils/mergeTags.ts'
import type { BoundTags } from '../utils/mergeTags.ts'
import { BlockSkeleton } from './Skeletons.tsx'

// The editor's code is its own chunk: it loads when a message is first edited.
const EmailBlocksEditor = lazy(async () =>
  import('./EmailBlocksEditor.tsx').then((m) => ({ default: m.EmailBlocksEditor })),
)

interface EmailMessageEditorProps {
  // The message's document as stored, or null for a message with nothing written yet.
  doc: EmailBlock[] | null
  onChange: (doc: EmailBlock[]) => void
  // The message's style, which the editor draws the message in.
  messageStyle: MessageStyle
  // What the surface binds beyond the Channel's tags: an Automation's message also binds `event`
  // and the Events earlier Wait for events arrived on (ADR 0136).
  bound?: BoundTags
  // The surface's own controls beside the editor.
  actions?: ReactNode
}

// The editor of a message on email, written in Email blocks (ADR 0218), for every place that holds
// one: the server checks the document and renders the body from it, its style and its preview text.
export function EmailMessageEditor({
  doc,
  onChange,
  messageStyle,
  bound = NOTHING_BOUND,
  actions,
}: EmailMessageEditorProps) {
  const { t } = useTranslation()
  const [expanded, { open, close }] = useDisclosure(false)
  // The editor reads its document once, when it mounts.
  const [initial] = useState(doc)
  // A picture put into the message goes to the Workspace's image library (useUploadImage).
  const { upload: uploadImage, ready } = useUploadImage()

  return (
    <Box pt="lg">
      <Group
        component="section"
        aria-label={t(($) => $.messageEditor.label)}
        justify="flex-end"
        gap="xs"
        mb="xs"
      >
        {actions}
        <Button
          size="compact-sm"
          variant="default"
          leftSection={<IconMaximize size={14} />}
          onClick={open}
        >
          {t(($) => $.emailEditor.expand)}
        </Button>
      </Group>
      {/* The editor takes how it uploads when it is made: it waits for the Workspace. */}
      {!ready ? (
        <BlockSkeleton />
      ) : (
        <Suspense fallback={<BlockSkeleton />}>
          <EmailBlocksEditor
            initial={initial}
            expanded={expanded}
            onCollapse={close}
            onChange={onChange}
            messageStyle={messageStyle}
            variables={channelTags('email', bound)}
            upload={uploadImage}
          />
        </Suspense>
      )}
    </Box>
  )
}

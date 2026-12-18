import { ActionIcon, Box, Group, Tooltip } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { IconMaximize } from '@tabler/icons-react'
import { lazy, Suspense, useState } from 'react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import type { EmailBlock, MessageStyle } from '../generated/site/types.gen.ts'
import { useUploadImage } from '../hooks/useUploadImage.ts'
import { withoutSchemeBeforeVariable, channelTags, NOTHING_BOUND } from '../utils/mergeTags.ts'
import type { BoundTags } from '../utils/mergeTags.ts'
import { BlockSkeleton } from './Skeletons.tsx'

// The editor's code is its own chunk: it loads when a message is first edited.
const EmailBlocksEditor = lazy(async () =>
  import('@sphericon/email-editor').then((m) => ({ default: m.EmailBlocksEditor })),
)

interface EmailMessageEditorProps {
  // The editor of the Brand kit's footer, limited to the blocks a footer needs (ADR 0255).
  footer?: boolean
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
  // The surface's Preview, last in the row, as every message editor ends its row of actions.
  preview?: ReactNode
}

// The editor of a message on email, written in Email blocks (ADR 0218), for every place that holds
// one: the server checks the document and renders the body from it, its style and its preview text.
export function EmailMessageEditor({
  footer = false,
  doc,
  onChange,
  messageStyle,
  bound = NOTHING_BOUND,
  actions,
  preview,
}: EmailMessageEditorProps) {
  const { t, i18n } = useTranslation()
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
        {/* As high as the row's compact-sm buttons (26px): ActionIcon has no compact size. */}
        <Tooltip label={t(($) => $.emailEditor.expand)}>
          <ActionIcon
            variant="default"
            size={26}
            aria-label={t(($) => $.emailEditor.expand)}
            onClick={open}
          >
            <IconMaximize size={14} />
          </ActionIcon>
        </Tooltip>
        {preview}
      </Group>
      {/* The editor takes how it uploads when it is made: it waits for the Workspace. */}
      {!ready ? (
        <BlockSkeleton />
      ) : (
        <Suspense fallback={<BlockSkeleton />}>
          <EmailBlocksEditor
            footer={footer}
            language={i18n.language}
            labels={{
              buttonTextLabel: t(($) => $.emailEditor.buttonTextLabel),
              buttonUrlLabel: t(($) => $.emailEditor.buttonUrlLabel),
              buttonUrlDescription: t(($) => $.emailEditor.buttonUrlDescription),
              buttonAlignmentLabel: t(($) => $.emailEditor.buttonAlignmentLabel),
              alignLeft: t(($) => $.emailEditor.alignLeft),
              alignCenter: t(($) => $.emailEditor.alignCenter),
              alignRight: t(($) => $.emailEditor.alignRight),
              placeholder: t(($) => $.messageEditor.placeholder),
              label: t(($) => $.messageEditor.label),
              buttonItem: t(($) => $.emailEditor.buttonItem),
              buttonItemHint: t(($) => $.emailEditor.buttonItemHint),
              buttonDefaultText: t(($) => $.emailEditor.buttonDefaultText),
              collapse: t(($) => $.emailEditor.collapse),
            }}
            initial={initial}
            expanded={expanded}
            onCollapse={close}
            onChange={(value) => onChange(withoutSchemeBeforeVariables(value))}
            messageStyle={messageStyle}
            variables={channelTags('email', bound)}
            upload={uploadImage}
          />
        </Suspense>
      )}
    </Box>
  )
}

// The document with every link whose whole address is `{{ unsubscribe_url }}` written as the tag
// alone: the link toolbar prefixes `https://` to what the Member types (ADR 0218), which would break
// it. Any other address keeps its scheme.
function withoutSchemeBeforeVariables<T>(node: T): T {
  if (Array.isArray(node)) {
    // oxlint-disable-next-line typescript/no-unsafe-type-assertion -- the same shape, mapped
    return node.map((child: unknown) => withoutSchemeBeforeVariables(child)) as T
  }
  if (typeof node !== 'object' || node === null) {
    return node
  }
  // oxlint-disable-next-line typescript/no-unsafe-type-assertion -- the same shape, its hrefs mapped
  return Object.fromEntries(
    Object.entries(node).map(([key, value]) => [
      key,
      key === 'href' && typeof value === 'string'
        ? withoutSchemeBeforeVariable(value)
        : withoutSchemeBeforeVariables(value),
    ]),
  ) as T
}

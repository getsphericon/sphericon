import { Group, Input, Stack, Textarea } from '@mantine/core'
import { useMutation, useQuery } from '@tanstack/react-query'
import { lazy, Suspense, useMemo, useState } from 'react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import {
  siteBrandKitGetOptions,
  siteImagesUploadMutation,
} from '../generated/site/@tanstack/react-query.gen.ts'
import { useNotify } from '../hooks/useNotify.ts'
import { Route as workspaceRoute } from '../routes/workspaces/$workspaceId/route.tsx'
import { getApiErrorMessage } from '../utils/apiErrors.ts'
import { brandTheme } from '../utils/brandTheme.ts'
import { channelTags, NOTHING_BOUND } from '../utils/mergeTags.ts'
import type { BoundTags } from '../utils/mergeTags.ts'
import type { MessageDoc } from '../utils/messageDoc.ts'
import { workspaceOptions } from '../utils/workspace.ts'
import { BlockSkeleton } from './Skeletons.tsx'
import type { UploadImage } from './VisualEditor.tsx'

// The editor's code is its own chunk: it loads when a message is first edited visually.
const VisualEditor = lazy(async () =>
  import('./VisualEditor.tsx').then((m) => ({ default: m.VisualEditor })),
)

// What an edit leaves behind: the document written in the editor, or the source text of a
// message with no document. A caller stores one and clears the other.
type MessageEdit = { doc: MessageDoc } | { body: string }

export interface MessageEditorProps {
  // The message as stored: its document, or null for a message that arrived as HTML.
  doc: MessageDoc | null
  // The message's HTML. Shown (and edited) only for a message with no document.
  body: string
  onChange: (edit: MessageEdit) => void
  // What the surface binds beyond the Channel's tags: an Automation's message also binds `event`,
  // the Event its Enrollment began on (#752), and the Events earlier Wait for events arrived on (ADR
  // 0136).
  bound?: BoundTags
  // The surface's own controls beside the merge tags (a Broadcast's template).
  actions?: ReactNode
}

// The visual editor for a message (ADR 0040), shared by every place that holds one. A message
// with no document and a body opens as editable source and is never loaded into the editor,
// which would drop what it does not model. The mode is decided once, when the editor mounts,
// so clearing the source text does not flip it into the editor mid-typing.
export function MessageEditor({
  doc,
  body,
  onChange,
  bound = NOTHING_BOUND,
  actions,
}: MessageEditorProps) {
  const { t } = useTranslation()
  const [asSource] = useState(() => doc === null && body !== '')
  const [initial] = useState(doc)
  const { workspaceId } = workspaceRoute.useParams()
  // Only a new message is authored in the Brand kit's palette.
  const isNew = !asSource && initial === null
  const brandKit = useQuery({
    ...siteBrandKitGetOptions({ path: { workspaceId } }),
    enabled: isNew,
  })

  // The Brand kit is written into a message when the message is authored (ADR 0040): a new message
  // opens with its palette, an existing one keeps the look it was written with. The editor reads
  // its theme once, on mount, so a new message waits for the kit. A stable theme keeps the editor
  // from rebuilding its extensions on every keystroke.
  const theme = useMemo(() => brandTheme(isNew ? brandKit.data : undefined), [isNew, brandKit.data])

  // A picture dropped or pasted into the message goes to the Workspace's image library (ADR 0078),
  // which every Member who edits a message may upload to; the message holds its public address. The
  // editor takes a failed picture out and only logs why, so the Member is told here. An instance
  // with no storage for uploads offers none, and the editor says so instead.
  const notify = useNotify()
  const workspace = useQuery(workspaceOptions(workspaceId))
  const uploadOn = workspace.data?.imageUploadAvailable === true
  const upload = useMutation(siteImagesUploadMutation())
  const uploadImage: UploadImage = async (file) => {
    try {
      const image = await upload.mutateAsync({ path: { workspaceId }, body: file })
      return { url: image.url }
    } catch (error) {
      notify({
        outcome: 'error',
        title: t(($) => $.messageEditor.uploadFailedTitle),
        message: getApiErrorMessage(
          error,
          t(($) => $.messageEditor.uploadFailed),
        ),
      })
      throw error
    }
  }

  if (asSource) {
    return (
      <Stack gap="xs">
        {actions ? <Group gap="xs">{actions}</Group> : null}
        <Textarea
          label={t(($) => $.messageEditor.sourceLabel)}
          description={t(($) => $.messageEditor.sourceHint)}
          autosize
          minRows={12}
          value={body}
          onChange={(event) => onChange({ body: event.currentTarget.value })}
        />
      </Stack>
    )
  }

  return (
    <Input.Wrapper label={t(($) => $.messageEditor.label)}>
      {brandKit.isLoading ? (
        <BlockSkeleton />
      ) : (
        <Suspense fallback={<BlockSkeleton />}>
          <VisualEditor
            initial={initial}
            variables={channelTags('email', bound)}
            propertySources={bound.sources}
            theme={theme}
            actions={actions}
            {...(uploadOn ? { uploadImage } : { uploadOff: t(($) => $.messageEditor.storageOff) })}
            onChange={(next) => onChange({ doc: next })}
          />
        </Suspense>
      )}
    </Input.Wrapper>
  )
}

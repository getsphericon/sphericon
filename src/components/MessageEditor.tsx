import { Input } from '@mantine/core'
import { useQuery } from '@tanstack/react-query'
import { lazy, Suspense, useMemo, useState } from 'react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import {
  siteBrandKitGetOptions,
  siteImagesUploadMutation,
} from '../generated/site/@tanstack/react-query.gen.ts'
import { useResourceMutation } from '../hooks/useResourceMutation.ts'
import { Route as workspaceRoute } from '../routes/workspaces/$workspaceId/route.tsx'
import { brandTheme } from '../utils/brandTheme.ts'
import { channelTags, NOTHING_BOUND } from '../utils/mergeTags.ts'
import type { BoundTags } from '../utils/mergeTags.ts'
import type { MessageDoc } from '../utils/messageDoc.ts'
import type { PictureUploads } from '../utils/pictures.ts'
import { workspaceOptions } from '../utils/workspace.ts'
import { BlockSkeleton } from './Skeletons.tsx'

// The editor's code is its own chunk: it loads when a message is first edited visually.
const VisualEditor = lazy(async () =>
  import('./VisualEditor.tsx').then((m) => ({ default: m.VisualEditor })),
)

export interface MessageEditorProps {
  // The message as stored: its document, or null for a message with nothing written yet.
  doc: MessageDoc | null
  onChange: (doc: MessageDoc) => void
  // What the surface binds beyond the Channel's tags: an Automation's message also binds `event`,
  // the Event its Enrollment began on (#752), and the Events earlier Wait for events arrived on (ADR
  // 0136).
  bound?: BoundTags
  // The surface's own controls beside the merge tags (a Broadcast's template).
  actions?: ReactNode
}

// The visual editor for a message (ADR 0040), shared by every place that holds one. A message is
// always its document (ADR 0216): the server renders the body from it.
export function MessageEditor({
  doc,
  onChange,
  bound = NOTHING_BOUND,
  actions,
}: MessageEditorProps) {
  const { t } = useTranslation()
  const [initial] = useState(doc)
  const { workspaceId } = workspaceRoute.useParams()
  // Only a new message is authored in the Brand kit's palette.
  const isNew = initial === null
  const brandKit = useQuery({
    ...siteBrandKitGetOptions({ path: { workspaceId } }),
    enabled: isNew,
  })

  // The Brand kit is written into a message when the message is authored (ADR 0040): a new message
  // opens with its palette, an existing one keeps the look it was written with. The editor reads
  // its theme once, on mount, so a new message waits for the kit. A stable theme keeps the editor
  // from rebuilding its extensions on every keystroke.
  const theme = useMemo(() => brandTheme(isNew ? brandKit.data : undefined), [isNew, brandKit.data])

  // A picture put into the message goes to the Workspace's image library (ADR 0078), which every
  // Member who edits a message may upload to; the message holds its public address. The editor
  // takes a failed picture out and only logs why, so the Member is told by the mutation's toast. An
  // instance with no storage for uploads offers none, and the editor says so instead.
  const workspace = useQuery(workspaceOptions(workspaceId))
  const upload = useResourceMutation({
    mutation: siteImagesUploadMutation(),
    errorTitle: t(($) => $.messageEditor.uploadFailedTitle),
  })
  const uploads: PictureUploads =
    workspace.data?.imageUploadAvailable === true
      ? {
          upload: async (file) => {
            const image = await upload.mutateAsync({ path: { workspaceId }, body: file })
            return { url: image.url }
          },
        }
      : { off: t(($) => $.messageEditor.storageOff) }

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
            uploads={uploads}
            onChange={onChange}
          />
        </Suspense>
      )}
    </Input.Wrapper>
  )
}

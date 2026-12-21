import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { useSiteImagesCreate } from '../generated/site-orval/site-images/site-images.ts'
import { Route as workspaceRoute } from '../routes/workspaces/$workspaceId/route.tsx'
import type { UploadImage } from '../utils/pictures.ts'
import { workspaceOptions } from '../utils/workspace.ts'
import { useMutationFeedback } from './useMutationFeedback.ts'
import { useUploadMeta } from './useUploadRunning.ts'

// useUploadImage is how a message editor puts a picture into the message: to the Workspace's image
// library (ADR 0078), which every Member who edits a message may upload to, the message holding its
// public address. A failed upload is told by the mutation's toast, and rejects. The message's
// own Save and Send wait while one runs (useUploadRunning). `upload` is null on an instance with no storage for
// uploads, where a picture goes in by its address, and while the Workspace is still read (`ready`).
export function useUploadImage(): { upload: UploadImage | null; ready: boolean } {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  const workspace = useQuery(workspaceOptions(workspaceId))
  const meta = useUploadMeta()
  const mutation = useSiteImagesCreate({
    mutation: {
      meta,
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.messageEditor.uploadFailedTitle),
        ),
    },
  })
  const upload: UploadImage | null =
    workspace.data?.imageUploadAvailable === true
      ? async (file) => {
          const image = await mutation.mutateAsync({ workspaceId, data: file })
          return image.url
        }
      : null
  return { upload, ready: !workspace.isPending }
}

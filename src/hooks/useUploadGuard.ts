import { useQueryClient } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { useNotify } from './useNotify.ts'

// useUploadGuard returns the check that a picture put into a message is still uploading: while one
// is, it tells the Member so and answers true. BlockNote holds the picture's block with no address
// until the upload answers, so a write made meanwhile would store an empty picture. Every write
// runs it (useResourceMutation); so does a dialog that would take the editor away before the
// upload answers, and with it the address it puts into the message.
export function useUploadGuard(): () => boolean {
  const { t } = useTranslation()
  const notify = useNotify()
  const queryClient = useQueryClient()
  return () => {
    if (queryClient.isMutating({ predicate: (m) => m.meta?.messagePicture === true }) === 0) {
      return false
    }
    notify({
      outcome: 'warning',
      title: t(($) => $.messageEditor.uploadRunningTitle),
      message: t(($) => $.messageEditor.uploadRunning),
    })
    return true
  }
}

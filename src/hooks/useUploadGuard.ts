import { useTranslation } from 'react-i18next'

import { uploading } from '../utils/messageDoc.ts'
import { useNotify } from './useNotify.ts'

// useUploadGuard returns the check that a message's picture is still uploading: while one of the
// values is, it tells the Member so and answers true. Every write runs it (useResourceMutation),
// since the message would point at a picture only this browser has; so does a dialog that would
// take the editor away before the upload answers.
export function useUploadGuard(): (values: unknown) => boolean {
  const { t } = useTranslation()
  const notify = useNotify()
  return (values) => {
    if (!uploading(values)) {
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

import { useTranslation } from 'react-i18next'

import { uploading } from '../utils/messageDoc.ts'
import { useNotify } from './useNotify.ts'

// useUploadGuard returns the check a Save of a message runs first: while a picture of the values is
// still uploading it tells the Member so and answers true, and the Save stops, since the message
// would point at a picture only this browser has.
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

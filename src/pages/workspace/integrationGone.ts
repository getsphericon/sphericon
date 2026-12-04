import { useTranslation } from 'react-i18next'

import { useNotify } from '../../hooks/useNotify.ts'
import { hasErrorStatus } from '../../utils/apiErrors.ts'

// useIntegrationGone handles a write from an Integration's window that answers 404: someone
// deleted the Integration while the window was open. It says so in a toast under the write's
// error title and closes the window, and returns true; the list, read again after the refusal as
// after any write, no longer has it.
// Any other error is left to the write's own handling, and it returns false.
export function useIntegrationGone(onClose: () => void) {
  const { t } = useTranslation()
  const notify = useNotify()
  return (error: unknown, errorTitle: string) => {
    if (!hasErrorStatus(error, [404])) {
      return false
    }
    notify({ outcome: 'error', title: errorTitle, message: t(($) => $.settings.integrations.gone) })
    onClose()
    return true
  }
}

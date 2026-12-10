import { Modal } from '@mantine/core'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { ProblemCode } from '../generated/staff/types.gen.ts'
import type { ProblemDetails } from '../generated/staff/types.gen.ts'
import { StaffTOTPForm } from './StaffTOTPForm.tsx'

// A sensitive mutation supplies the action to retry only when the server requires a fresh code.
export function useStaffTOTPRetry() {
  const { t } = useTranslation()
  const [retry, setRetry] = useState<() => void>()
  const close = () => setRetry(undefined)

  return {
    handleError: (error: ProblemDetails, action: () => void) => {
      if (error.code !== ProblemCode.STAFF_TOTP_RECONFIRMATION_REQUIRED) {
        return false
      }
      setRetry(() => action)
      return true
    },
    dialog: (
      <Modal
        opened={retry !== undefined}
        onClose={close}
        title={t(($) => $.console.reconfirm.title)}
      >
        {retry && (
          <StaffTOTPForm
            onConfirmed={() => {
              close()
              retry()
            }}
          />
        )}
      </Modal>
    ),
  }
}

import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { FormModal } from '../components/FormModal.tsx'
import { ProblemCode } from '../generated/staff-orval/models.ts'
import { getStaffProblem } from '../utils/apiErrors.ts'
import { StaffTOTPForm } from './StaffTOTPForm.tsx'

// A sensitive mutation supplies the action to retry only when the server requires a fresh code.
export function useStaffTOTPRetry() {
  const { t } = useTranslation()
  const [retry, setRetry] = useState<() => void>()
  const close = () => setRetry(undefined)

  return {
    handleError: (error: unknown, action: () => void) => {
      if (getStaffProblem(error)?.code !== ProblemCode.staff_totp_reconfirmation_required) {
        return false
      }
      setRetry(() => action)
      return true
    },
    dialog: (
      <FormModal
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
      </FormModal>
    ),
  }
}

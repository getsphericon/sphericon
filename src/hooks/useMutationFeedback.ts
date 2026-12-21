import type { AnyFormApi } from '@tanstack/react-form'
import { useTranslation } from 'react-i18next'

import { placeRefusals } from '../forms/refusals.ts'
import { isSecondFactorRequiredError } from '../utils/apiErrors.ts'
import { useApiErrorMessage } from './useApiErrorMessage.ts'
import { useNotify } from './useNotify.ts'

export function useMutationFeedback() {
  const { t } = useTranslation()
  const notify = useNotify()
  const apiErrorMessage = useApiErrorMessage()

  return {
    success(message: string) {
      notify({ outcome: 'success', title: t(($) => $.notifications.successTitle), message })
    },
    error(error: unknown, title: string, form?: AnyFormApi) {
      if (isSecondFactorRequiredError(error)) {
        return
      }
      const refusal = form ? placeRefusals(form, error) : undefined
      if (refusal && refusal.unplaced === undefined) {
        return
      }
      notify({
        outcome: 'error',
        title,
        message:
          refusal?.unplacedMessage ??
          apiErrorMessage(
            error,
            t(($) => $.notifications.errorMessage),
          ),
      })
    },
  }
}

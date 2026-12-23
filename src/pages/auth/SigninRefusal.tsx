import type { AnyFormApi } from '@tanstack/react-form'
import { useTranslation } from 'react-i18next'

import { ApiErrorAlert } from '../../components/ApiErrorAlert.tsx'
import { placeRefusals } from '../../forms/refusals.ts'
import { useApiErrorMessage } from '../../hooks/useApiErrorMessage.ts'

interface SigninRefusalProps {
  form: AnyFormApi
  // The error of the attempt's own mutation: the next attempt clears it, and leaving the page takes
  // it along. A toast would stay over the console of a person who has since signed in.
  error: unknown
}

// SigninRefusal says why the last sign-in attempt was refused, unless a field already does.
export function SigninRefusal({ form, error }: SigninRefusalProps) {
  const { t } = useTranslation()
  const apiErrorMessage = useApiErrorMessage()
  const refusal = error ? placeRefusals(form, error) : undefined
  if (!refusal?.unplaced) {
    return null
  }
  return (
    <ApiErrorAlert
      title={t(($) => $.login.errorTitle)}
      error={error}
      message={
        refusal.unplacedMessage ??
        apiErrorMessage(
          error,
          t(($) => $.login.errorMessage),
        )
      }
    />
  )
}

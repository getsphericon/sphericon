import type { AnyFormApi } from '@tanstack/react-form'
import { useTranslation } from 'react-i18next'

import { ApiErrorAlert } from '../../components/ApiErrorAlert.tsx'
import { placeRefusals } from '../../forms/refusals.ts'
import { useApiErrorMessage } from '../../hooks/useApiErrorMessage.ts'

interface SigninRefusalProps {
  form: AnyFormApi
  // The error of the attempt's own mutation: the next attempt clears it, and leaving the page takes
  // it along. A toast would stay over the frontend of a person who has since signed in.
  error: unknown
  // In place of the sign-in's own words, for another form of the signed-out pages.
  title?: string
  fallback?: string
}

// SigninRefusal says why the last attempt was refused, unless a field already does.
export function SigninRefusal({ form, error, title, fallback }: SigninRefusalProps) {
  const { t } = useTranslation()
  const apiErrorMessage = useApiErrorMessage()
  const refusal = error ? placeRefusals(form, error) : undefined
  if (!refusal?.unplaced) {
    return null
  }
  return (
    <ApiErrorAlert
      title={title ?? t(($) => $.login.errorTitle)}
      error={error}
      message={
        refusal.unplacedMessage ??
        apiErrorMessage(error, fallback ?? t(($) => $.login.errorMessage))
      }
    />
  )
}

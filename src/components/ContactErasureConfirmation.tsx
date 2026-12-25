import { Alert, Stack } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { ApiErrorAlert } from './ApiErrorAlert.tsx'
import { TypedConfirmation } from './TypedConfirmation.tsx'

// ContactErasureConfirmation asks to type the number of Contacts an erasure takes (ADR 0283). A
// `count` the server found changed asks again, and none left says `nothing`.
export function ContactErasureConfirmation({
  count,
  warning,
  nothing,
  error,
  loading,
  onCancel,
  onConfirm,
}: {
  count: number
  warning: string
  nothing: string
  error: Error | null
  loading: boolean
  onCancel: () => void
  onConfirm: (confirmedCount: number) => void
}) {
  const { t } = useTranslation()
  return (
    <Stack>
      {error && <ApiErrorAlert error={error} title={t(($) => $.contactErasure.startError)} />}
      {count === 0 ? (
        <Alert>{nothing}</Alert>
      ) : (
        <TypedConfirmation
          key={count}
          warning={warning}
          inputLabel={t(($) => $.contactErasure.input)}
          name={String(count)}
          confirmLabel={t(($) => $.contactErasure.start)}
          loading={loading}
          onCancel={onCancel}
          onConfirm={(typed) => onConfirm(Number(typed))}
        />
      )}
    </Stack>
  )
}

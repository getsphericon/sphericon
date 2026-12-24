import { Button, Group, useModalCloseGuard } from '@mantine/core'
import { useTranslation } from 'react-i18next'

// The footer of a form: in a modal, Cancel closes it, the submit button runs the step.
// The submit button is labelled Save unless `submitLabel` says otherwise. A form with nothing to cancel has no `onCancel`.
export function FormActions({
  submitLabel,
  loading,
  onCancel,
}: {
  submitLabel?: string
  loading: boolean
  onCancel?: (() => void) | undefined
}) {
  const { t } = useTranslation()
  // The modal's own close, so that Cancel asks what the close button asks (`CloseGuard`).
  const cancel = useModalCloseGuard()
  return (
    <Group justify="flex-end">
      {onCancel ? (
        <Button variant="default" onClick={cancel}>
          {t(($) => $.actions.cancel)}
        </Button>
      ) : null}
      <Button type="submit" loading={loading}>
        {submitLabel ?? t(($) => $.actions.save)}
      </Button>
    </Group>
  )
}

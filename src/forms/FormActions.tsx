import { Button, Group } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { useModalCancel } from '../hooks/formModalContext.ts'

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
  const cancel = useModalCancel(onCancel)
  return (
    <Group justify="flex-end">
      {cancel ? (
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

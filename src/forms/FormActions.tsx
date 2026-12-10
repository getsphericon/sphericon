import { Button, Group } from '@mantine/core'
import { useTranslation } from 'react-i18next'

// The footer of an account form in its modal: Cancel closes it, the submit button runs the step.
// A step that takes something away (a Passkey, the Second factor, the User) is `destructive`: a red
// button, labelled Save unless `submitLabel` says otherwise. A form shown outside a modal has nothing to cancel and no `onCancel`.
export function FormActions({
  submitLabel,
  loading,
  destructive = false,
  onCancel,
}: {
  submitLabel?: string
  loading: boolean
  destructive?: boolean
  onCancel?: (() => void) | undefined
}) {
  const { t } = useTranslation()
  return (
    <Group justify="flex-end">
      {onCancel ? (
        <Button variant="default" onClick={onCancel}>
          {t(($) => $.actions.cancel)}
        </Button>
      ) : null}
      <Button type="submit" loading={loading} {...(destructive ? { color: 'red' } : {})}>
        {submitLabel ?? t(($) => $.actions.save)}
      </Button>
    </Group>
  )
}

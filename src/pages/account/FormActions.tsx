import { Button, Group } from '@mantine/core'
import { useTranslation } from 'react-i18next'

// The footer of a security form in its modal: Cancel closes it, the submit button runs the step.
// A step that takes something away (a Passkey, the Second factor) is `destructive`: a red button.
export function FormActions({
  submitLabel,
  loading,
  destructive = false,
  onCancel,
}: {
  submitLabel: string
  loading: boolean
  destructive?: boolean
  onCancel: () => void
}) {
  const { t } = useTranslation()
  return (
    <Group justify="flex-end">
      <Button variant="default" onClick={onCancel}>
        {t(($) => $.actions.cancel)}
      </Button>
      <Button type="submit" loading={loading} {...(destructive ? { color: 'red' } : {})}>
        {submitLabel}
      </Button>
    </Group>
  )
}

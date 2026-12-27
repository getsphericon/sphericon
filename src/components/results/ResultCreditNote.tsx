import { Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

// The sentence under a report's Result figures (ADR 0404): what a credit says and what it does not.
export function ResultCreditNote() {
  const { t } = useTranslation()
  return (
    <Text size="xs" c="dimmed">
      {t(($) => $.workspaceResults.creditNote)}
    </Text>
  )
}

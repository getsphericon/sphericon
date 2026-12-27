import { Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { useFormat } from '../../hooks/useFormat.ts'

// What stands beside the figures of a Result while it is being counted over the past (ADR 0404):
// how far the count is, so a partial figure is not read as the whole. Nothing once it is whole.
export function StillCounting({ counting }: { counting: number | null }) {
  const { t } = useTranslation()
  const { formatRate } = useFormat()
  if (counting === null) {
    return null
  }
  return (
    <Text size="xs" c="dimmed">
      {t(($) => $.workspaceResults.counting, { share: formatRate(counting) })}
    </Text>
  )
}

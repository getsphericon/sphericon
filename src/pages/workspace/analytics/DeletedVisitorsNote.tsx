import { Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { useFormat } from '../../../hooks/useFormat.ts'

// DeletedVisitorsNote says that a report may miss Events of Visitors nobody identified (ADR 0215): the
// server gives the moment they were deleted up to only to a report that reaches back before it.
export function DeletedVisitorsNote({ upTo }: { upTo: string | null }) {
  const { t } = useTranslation()
  const { formatZonedDateTime } = useFormat()
  if (upTo === null) {
    return null
  }
  return (
    <Text variant="description" size="sm" c="dimmed">
      {t(($) => $.analytics.deletedVisitors, { date: formatZonedDateTime(upTo) })}
    </Text>
  )
}

import { Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type { SiteAdAudienceResource } from '../generated/site-orval/models.ts'
import { useFormat } from '../hooks/useFormat.ts'
import { adAudienceExplanation, adAudienceStatus, STATUS_TYPES } from '../utils/adAudienceStatus.ts'
import { StatusIndicator } from './StatusIndicator.tsx'

// The state of an Ad audience in its words, which read the same wherever it is shown (ADR 0402).
export function AdAudienceStatus({ audience }: { audience: SiteAdAudienceResource }) {
  const { t } = useTranslation()
  const status = adAudienceStatus(audience)
  return (
    <StatusIndicator type={STATUS_TYPES[status]}>
      {t(($) => $.adAudiences.status[status])}
    </StatusIndicator>
  )
}

// What the state means and what the Member can do, with the issue or the hold.
export function AdAudienceExplanation({ audience }: { audience: SiteAdAudienceResource }) {
  const { t } = useTranslation()
  const { formatNumber } = useFormat()
  const explanation = adAudienceExplanation(audience)
  return (
    <Text size="sm">
      {t(($) => $.adAudiences.explanation[explanation], {
        provider: audience.providerName,
        count: audience.minimumMembers,
        formatted: formatNumber(audience.minimumMembers),
      })}
    </Text>
  )
}

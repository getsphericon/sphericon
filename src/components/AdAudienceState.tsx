import { Alert, Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type { SiteAdAudienceResource } from '../generated/site-orval/models.ts'
import { useFormat } from '../hooks/useFormat.ts'
import {
  adAudienceExplanation,
  adAudienceStatus,
  listIsStale,
  STATUS_TYPES,
} from '../utils/adAudienceStatus.ts'
import { StatusIndicator } from './StatusIndicator.tsx'

// The state of an Ad audience in its words, which read the same wherever it is shown (ADR 0402): what
// the state means and what the Member can do, and that people who left may still be in the list.
function useAdAudienceWords(audience: SiteAdAudienceResource) {
  const { t } = useTranslation()
  const { formatNumber } = useFormat()
  const status = adAudienceStatus(audience)
  const explanation = adAudienceExplanation(audience)
  const provider = audience.providerName
  return {
    type: STATUS_TYPES[status],
    status: t(($) => $.adAudiences.status[status]),
    explanation: t(($) => $.adAudiences.explanation[explanation], {
      provider,
      count: audience.minimumMembers,
      formatted: formatNumber(audience.minimumMembers),
    }),
    stale: listIsStale(audience) ? t(($) => $.adAudiences.stale, { provider }) : undefined,
  }
}

// The status alone, for a place that shows AdAudienceExplanation beside it.
export function AdAudienceStatus({ audience }: { audience: SiteAdAudienceResource }) {
  const { type, status } = useAdAudienceWords(audience)
  return <StatusIndicator type={type}>{status}</StatusIndicator>
}

// The status that opens the rest in its popover, for a table's cell.
export function AdAudienceStatusDetails({ audience }: { audience: SiteAdAudienceResource }) {
  const { type, status, explanation, stale } = useAdAudienceWords(audience)
  return (
    <StatusIndicator type={type} details={[explanation, stale]}>
      {status}
    </StatusIndicator>
  )
}

export function AdAudienceExplanation({ audience }: { audience: SiteAdAudienceResource }) {
  const { explanation, stale } = useAdAudienceWords(audience)
  return (
    <>
      <Text size="sm">{explanation}</Text>
      {stale && <Alert>{stale}</Alert>}
    </>
  )
}

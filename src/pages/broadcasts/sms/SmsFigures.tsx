import { useTranslation } from 'react-i18next'

import type { SiteSmsBroadcastFigures } from '../../../generated/site-orval/models.ts'
import { shareOf } from '../../../utils/shareOf.ts'
import type { ChannelFigures } from '../BroadcastFigures.tsx'

// What SMS's report adds to the figures every Channel has (ADR 0210): the delivery rate the server
// gives as a key figure; the sends its Sending window judged by one time zone; the delivered and
// undelivered texts (ADR 0079).
export function useSmsFigures(stats: SiteSmsBroadcastFigures): ChannelFigures {
  const { t } = useTranslation()
  return {
    headlines: [
      {
        label: t(($) => $.broadcasts.stats.deliveryRate),
        rate: stats.deliveryRate,
        count: stats.deliveredCount,
        base: t(($) => $.broadcastReport.headlineBase.sent, { count: stats.sentCount }),
      },
    ],
    rows: {
      sending: [
        {
          label: t(($) => $.broadcasts.stats.singleZone),
          count: stats.singleZoneCount,
          rate: shareOf(stats.singleZoneCount, stats.sentCount),
          base: 'sent',
        },
      ],
      delivery: [
        {
          label: t(($) => $.broadcasts.stats.delivered),
          count: stats.deliveredCount,
          rate: stats.deliveryRate,
          base: 'sent',
        },
        {
          label: t(($) => $.broadcasts.stats.undelivered),
          count: stats.undeliveredCount,
          rate: shareOf(stats.undeliveredCount, stats.sentCount),
          base: 'sent',
          adverse: true,
        },
      ],
      engagement: [],
    },
  }
}

import { useTranslation } from 'react-i18next'

import { MachineOpensLine } from '../../../components/openFigure/MachineOpensLine.tsx'
import type { SiteEmailBroadcastFigures } from '../../../generated/site/types.gen.ts'
import type { ChannelFigures } from '../BroadcastFigures.tsx'
import { shareOf } from '../shareOf.ts'

// What email's report adds to the figures every Channel has (ADR 0210): the open rate as a key
// figure; the deliveries, captured mail, bounces and complaints; the opens with the machine opens
// under them, and the click-to-open rate.
export function useEmailFigures(stats: SiteEmailBroadcastFigures): ChannelFigures {
  const { t } = useTranslation()
  const overSent = (count: number, adverse = false) => ({
    rate: shareOf(count, stats.sentCount),
    base: 'sent' as const,
    adverse,
  })
  return {
    headlines: [
      {
        label: t(($) => $.broadcasts.stats.openRate),
        rate: stats.openRate,
        count: stats.openedCount,
        base: t(($) => $.broadcastReport.headlineBase.tracked, {
          count: stats.sentCount - stats.untrackedCount,
        }),
      },
    ],
    rows: {
      sending: [],
      delivery: [
        {
          label: t(($) => $.broadcasts.stats.delivered),
          count: stats.deliveredCount,
          ...overSent(stats.deliveredCount),
        },
        {
          label: t(($) => $.broadcasts.stats.captured),
          count: stats.capturedCount,
          ...overSent(stats.capturedCount),
        },
        {
          label: t(($) => $.broadcasts.stats.bounced),
          count: stats.bouncedCount,
          ...overSent(stats.bouncedCount, true),
        },
        // Complaints are over the messages delivered, as a mailbox provider counts its spam rate.
        {
          label: t(($) => $.broadcastReport.spamComplaints),
          count: stats.complainedCount,
          rate: shareOf(stats.complainedCount, stats.deliveredCount),
          base: 'delivered',
          adverse: true,
        },
      ],
      engagement: [
        {
          label: t(($) => $.broadcasts.stats.opened),
          count: stats.openedCount,
          rate: stats.openRate,
          base: 'tracked',
          details: (
            <MachineOpensLine
              figure={stats.machineOpenedCount}
              eventsRetentionDays={stats.eventsRetentionDays}
            />
          ),
        },
        {
          label: t(($) => $.broadcasts.stats.clickToOpenRate),
          count: undefined,
          rate: stats.clickToOpenRate,
          base: 'opened',
        },
      ],
    },
  }
}

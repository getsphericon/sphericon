import { Trans, useTranslation } from 'react-i18next'

import type { SiteBroadcastSummary } from '../generated/site-orval/models.ts'
import { useFormat } from '../hooks/useFormat.ts'
import { useScheduleText } from '../hooks/useScheduleText.ts'
import { scheduleStart, shownSchedule } from '../utils/broadcastSchedule.ts'
import { RelativeTime } from './RelativeTime.tsx'

// The cells a Broadcast's row shows wherever Broadcasts are listed (the Broadcast list, the
// overview's Sends), so a row reads the same in both: when it is about, how many it is for, and
// how it did.

// at is the moment a row is about: when it went out or failed, or when it is due to go.
const at = (b: SiteBroadcastSummary) => {
  if (b.sendState === 'sent') {
    return b.sentAt
  }
  if (b.sendState === 'failed') {
    return b.failedAt
  }
  return b.schedule ? scheduleStart(b.schedule) : null
}

// BroadcastWhen is that moment as "3 days ago" or "in 2 hours", the exact time on hover; a draft
// says when it was last edited. A local time is the Recipient's own, so it reads as such and not
// as the instant it starts (ADR 0157).
export function BroadcastWhen({ broadcast: b }: { broadcast: SiteBroadcastSummary }) {
  const { t } = useTranslation()
  const { scheduleText } = useScheduleText()
  const schedule = shownSchedule(b.sendState, b.schedule)
  if (schedule?.kind === 'localTime') {
    return scheduleText(schedule)
  }
  if (b.sendState === 'draft') {
    return (
      <Trans
        t={t}
        i18nKey={($) => $.broadcasts.edited}
        components={{ when: <RelativeTime value={b.updatedAt} /> }}
      />
    )
  }
  const moment = at(b)
  return moment ? <RelativeTime value={moment} /> : '-'
}

// BroadcastRecipients is how many a Broadcast is for; while it sends, how far it is. The audience
// is counted when the send is planned, which comes after the move to sending and waits out a hold,
// so before that (a draft, a scheduled or held one, one that failed or was cancelled first) there
// is no count, and "0" would read as none.
export function BroadcastRecipients({ broadcast: b }: { broadcast: SiteBroadcastSummary }) {
  const { t } = useTranslation()
  const { formatNumber } = useFormat()
  const total = b.stats.recipientsTotal
  if (b.sendState === 'sent') {
    return formatNumber(total)
  }
  if (b.sendState === 'sending' && total > 0) {
    return t(($) => $.broadcasts.recipientsProgress, { sent: b.stats.sentCount, total })
  }
  const ended = b.sendState === 'failed' || b.sendState === 'cancelled'
  return ended && total > 0 ? formatNumber(total) : '-'
}

// BroadcastClickRate is the click rate of a sent Broadcast, which every Channel reports (ADR 0211).
export function BroadcastClickRate({ broadcast: b }: { broadcast: SiteBroadcastSummary }) {
  const { formatPercent } = useFormat()
  return b.sendState === 'sent' ? formatPercent(b.stats.clickRate) : '-'
}

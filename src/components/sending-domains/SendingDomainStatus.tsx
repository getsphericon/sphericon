import { useTranslation } from 'react-i18next'

import type { SendingDomainResource } from '../../generated/site-orval/models.ts'
import { StatusIndicator } from '../StatusIndicator.tsx'

// SendingDomainStatus is where a Sending domain stands: verified, verification lost since it was
// verified, or still pending.
export function SendingDomainStatus({ record }: { record: SendingDomainResource }) {
  const { t } = useTranslation()
  if (record.verified) {
    return (
      <StatusIndicator type="success">
        {t(($) => $.settings.sendingDomains.verified)}
      </StatusIndicator>
    )
  }
  if (record.verificationLostAt) {
    return (
      <StatusIndicator type="error">{t(($) => $.settings.sendingDomains.lost)}</StatusIndicator>
    )
  }
  return (
    <StatusIndicator type="pending">{t(($) => $.settings.sendingDomains.pending)}</StatusIndicator>
  )
}

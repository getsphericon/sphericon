import { Badge, Group, Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type {
  MessageDeliveryState,
  SiteMessageResource,
} from '../../generated/site-orval/models.ts'
import { AnchorLink } from '../RouterLink.tsx'
import { StatusIndicator } from '../StatusIndicator.tsx'
import type { StatusType } from '../StatusIndicator.tsx'
import { messageReport } from './messageReport.ts'

const DELIVERY_STATE_TYPES: Record<MessageDeliveryState, StatusType> = {
  pending: 'pending',
  sent: 'success',
  delivered: 'success',
  skipped: 'stopped',
  failed: 'error',
  bounced: 'error',
  undelivered: 'error',
  unconfirmed: 'warning',
}

// What asked for a message, as the link to its report when it has one.
export function MessageKindCell({
  workspaceId,
  message,
}: {
  workspaceId: string
  message: SiteMessageResource
}) {
  const { t } = useTranslation()
  const name = t(($) => $.messages.kind[message.kind])
  const report = messageReport(workspaceId, message)
  return report === null ? name : <AnchorLink {...report}>{name}</AnchorLink>
}

// Where a message is in its delivery, with why a skipped one was skipped and the mark of a captured
// one.
export function MessageStatus({
  message: { deliveryState, skippedReason, captured },
}: {
  message: SiteMessageResource
}) {
  const { t } = useTranslation()
  return (
    <Group gap="xs">
      <StatusIndicator type={DELIVERY_STATE_TYPES[deliveryState]}>
        {t(($) => $.messages.status[deliveryState])}
      </StatusIndicator>
      {skippedReason === null ? null : (
        <Text size="sm" c="dimmed">
          {t(($) => $.outcomes.skippedReason[skippedReason])}
        </Text>
      )}
      {captured ? (
        <Badge color="gray" variant="outline">
          {t(($) => $.messages.captured)}
        </Badge>
      ) : null}
    </Group>
  )
}

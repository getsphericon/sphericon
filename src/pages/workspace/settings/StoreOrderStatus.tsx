import { Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type { OrderSubscriptionState } from '../../../generated/site-orval/models.ts'

export function StoreOrderStatus({ state }: { state: OrderSubscriptionState }) {
  const { t } = useTranslation()
  const status = {
    active: t(($) => $.settings.store.receivingOrders),
    inactive: t(($) => $.settings.store.ordersInactive),
    registering: t(($) => $.settings.store.registrationPending),
    releasing: t(($) => $.settings.store.releasePending),
  }
  return <Text size="sm">{status[state]}</Text>
}

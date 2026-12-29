import { DataGrid } from '@mantine/data-grid'
import { useTranslation } from 'react-i18next'

import {
  ChannelStateChannel as zChannelStateChannel,
  MessageDeliveryState as zMessageDeliveryState,
  MessageKind as zMessageKind,
} from '../../generated/site-orval/forms.ts'
import { GridPeriodFilter } from '../DateFilters.tsx'

// The filters of a list of messages: the Messages page's and a Contact's.
export function MessageFilters() {
  const { t } = useTranslation()
  return (
    <>
      <DataGrid.SelectFilter
        column="kind"
        data={zMessageKind.options.map((value) => ({
          value,
          label: t(($) => $.messages.kind[value]),
        }))}
      />
      <DataGrid.SelectFilter
        column="channel"
        data={zChannelStateChannel.options.map((value) => ({
          value,
          label: t(($) => $.broadcasts.channels[value]),
        }))}
      />
      <DataGrid.SelectFilter
        column="deliveryState"
        data={zMessageDeliveryState.options.map((value) => ({
          value,
          label: t(($) => $.messages.status[value]),
        }))}
      />
      <GridPeriodFilter
        label={t(($) => $.messages.period)}
        afterColumn="createdAfter"
        beforeColumn="createdBefore"
      />
    </>
  )
}

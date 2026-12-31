import { Checkbox, Select, Stack } from '@mantine/core'
import { DataGrid, useDataGridContext } from '@mantine/data-grid'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import {
  ChannelState as zChannelState,
  ChannelStateChannel as zChannelStateChannel,
} from '../generated/site-orval/forms.ts'
import type { ChannelState, ChannelStateChannel } from '../generated/site-orval/models.ts'
import { columnFilters } from '../utils/columnFilters.ts'

// The one filter of a list of Contacts by Channel state (ADR 0213): a Channel, or any, and the
// states on it, so the toolbar does not grow with the Channels. The list holds it in the hidden
// columns `channel` and `channelState`.
// A Channel alone narrows nothing: until a state is picked
// it is the chip's own and the route does not hold it.
export function ChannelFilter({
  channel: filtered,
  states,
}: {
  channel: ChannelStateChannel | undefined
  states: ChannelState[]
}) {
  const { t } = useTranslation()
  const { table } = useDataGridContext()
  const [channel, setChosen] = useState(filtered)
  const [routed, setRouted] = useState(filtered)
  // The route's Channel is adopted when it changes with states, such as by the browser's history.
  // A route with no state holds no Channel, which leaves the chip's own.
  if (routed !== filtered) {
    setRouted(filtered)
    if (states.length > 0) {
      setChosen(filtered)
    }
  }
  // Both params change in one navigation, which ends once the new list is in: until then the chip
  // keeps the Channel itself, so a state picked meanwhile is asked on it too.
  const filterBy = (next: ChannelStateChannel | undefined, nextStates: ChannelState[]) => {
    setChosen(next)
    table.setColumnFilters((filters) => [
      ...filters.filter(({ id }) => id !== 'channel' && id !== 'channelState'),
      ...(nextStates.length > 0 ? columnFilters({ channel: next, channelState: nextStates }) : []),
    ])
  }
  const anyChannel = t(($) => $.contacts.channelFilter.any)
  const label = t(($) => $.contacts.channelFilter.channel)
  return (
    <DataGrid.FilterChip
      label={label}
      value={
        states.length > 0
          ? t(($) => $.contacts.channelFilter.value, {
              channel: channel ? t(($) => $.broadcasts.channels[channel]) : anyChannel,
              states: states.map((state) => t(($) => $.channelStates[state])).join(', '),
            })
          : undefined
      }
      onClear={() => filterBy(undefined, [])}
    >
      <Stack gap="sm" miw={220}>
        <Select
          label={label}
          allowDeselect={false}
          // Inside the chip's popover, which a click outside it closes.
          comboboxProps={{ withinPortal: false }}
          data={[
            { value: 'any', label: anyChannel },
            ...zChannelStateChannel.options.map((value) => ({
              value,
              label: t(($) => $.broadcasts.channels[value]),
            })),
          ]}
          value={channel ?? 'any'}
          onChange={(value) => {
            const next = zChannelStateChannel.options.find((option) => option === value)
            if (states.length > 0) {
              filterBy(next, states)
            } else {
              setChosen(next)
            }
          }}
        />
        <Checkbox.Group
          label={t(($) => $.contacts.channelFilter.state)}
          withBlockChildren
          value={states}
          onChange={(next) => filterBy(channel, next)}
        >
          <Stack gap="xs">
            {zChannelState.options.map((state) => (
              <Checkbox key={state} value={state} label={t(($) => $.channelStates[state])} />
            ))}
          </Stack>
        </Checkbox.Group>
      </Stack>
    </DataGrid.FilterChip>
  )
}

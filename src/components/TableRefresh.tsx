import { ActionIcon, Group, Tooltip } from '@mantine/core'
import type { ActionIconProps } from '@mantine/core'
import { IconRefresh } from '@tabler/icons-react'
import { useIsFetching, useQueryClient } from '@tanstack/react-query'
import type { QueryKey } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

// An action on the table, an icon with its name in a tooltip in the table's toolbar: the filter
// reset, Refresh, an export of the rows. The page's general actions are in its header. An action
// with nothing to act on (the reset of a clean list) gets `idleHint`, which its tooltip shows
// instead of its name: it stays in view and focusable, aria-disabled, and fades rather than takes
// the disabled fill, so it sits level with the other icons (docs/standards/ui.md). Inside the data
// grid's toolbar it takes `size="grid-toolbar"`, the size of the grid's own controls; elsewhere
// Mantine's default.
export function TableToolbarAction({
  label,
  icon,
  loading = false,
  idleHint,
  size,
  onClick,
}: {
  label: string
  size?: ActionIconProps['size'] | undefined
  icon: ReactNode
  loading?: boolean
  idleHint?: string | undefined
  onClick: () => void
}) {
  const idle = idleHint !== undefined
  return (
    <Tooltip label={idleHint ?? label}>
      <ActionIcon
        variant="subtle"
        color="gray"
        {...(size === undefined ? {} : { size })}
        aria-label={label}
        aria-disabled={idle}
        opacity={idle ? 0.4 : 1}
        loading={loading}
        onClick={idle ? undefined : onClick}
      >
        {icon}
      </ActionIcon>
    </Tooltip>
  )
}

// The table's own refresh: it reloads the shown query with its filters and page.
export function TableRefresh({
  queryKey,
  size,
}: {
  queryKey: QueryKey
  size?: ActionIconProps['size'] | undefined
}) {
  const { t } = useTranslation()
  const client = useQueryClient()
  const filter = { queryKey, exact: true }
  const fetching = useIsFetching(filter)
  // Alone above a table it keeps to the right, as it does at the end of a toolbar.
  return (
    <Group justify="flex-end" ml="auto">
      <TableToolbarAction
        label={t(($) => $.table.refresh)}
        icon={<IconRefresh size={16} />}
        loading={fetching > 0}
        size={size}
        onClick={() => void client.refetchQueries(filter)}
      />
    </Group>
  )
}

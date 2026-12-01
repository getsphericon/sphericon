import { ActionIcon, Group, Tooltip } from '@mantine/core'
import { IconRefresh } from '@tabler/icons-react'
import { useIsFetching, useQueryClient } from '@tanstack/react-query'
import type { QueryKey } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

// An action on the table, an icon with its name in a tooltip in the table's toolbar, beside the
// filter reset: Refresh, an export of the rows. The page's general actions are in its header.
export function TableToolbarAction({
  label,
  icon,
  loading = false,
  onClick,
}: {
  label: string
  icon: ReactNode
  loading?: boolean
  onClick: () => void
}) {
  return (
    <Tooltip withArrow label={label} events={{ hover: true, focus: true, touch: false }}>
      <ActionIcon
        variant="subtle"
        color="gray"
        aria-label={label}
        loading={loading}
        onClick={onClick}
      >
        {icon}
      </ActionIcon>
    </Tooltip>
  )
}

// The table's own refresh: it reloads the shown query with its filters and page.
export function TableRefresh({ queryKey }: { queryKey: QueryKey }) {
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
        onClick={() => void client.refetchQueries(filter)}
      />
    </Group>
  )
}

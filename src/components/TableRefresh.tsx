import { ActionIcon, Button, Group, Tooltip } from '@mantine/core'
import type { ActionIconProps } from '@mantine/core'
import { IconRefresh } from '@tabler/icons-react'
import { hashKey, useIsFetching, useQueryClient } from '@tanstack/react-query'
import type { Query, QueryKey } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { Icon } from './Icon.tsx'

// An action on the table, a plain labelled Mantine button in the table's toolbar: the filter reset,
// an export of the rows, a delete of all of them (docs/standards/ui.md, "Lists and tables"). The
// page's general actions are in its header. An action with nothing to act on (the reset of a clean
// list) is `disabled`. It looks like the grid's own `DataGrid.ExportButton`: `variant="default"`,
// `size="grid-toolbar"`.
export function TableToolbarAction({
  label,
  loading = false,
  disabled = false,
  onClick,
}: {
  label: string
  loading?: boolean
  disabled?: boolean
  onClick: () => void
}) {
  return (
    <Button
      variant="default"
      size="grid-toolbar"
      loading={loading}
      disabled={disabled}
      onClick={onClick}
    >
      {label}
    </Button>
  )
}

// The icon button of the table's Refresh, with its name in its tooltip and accessible name. Inside the data grid's toolbar it takes `size="grid-toolbar"`,
// the size of the grid's own controls; elsewhere Mantine's default.
function TableToolbarIconAction({
  label,
  icon,
  loading,
  size,
  onClick,
}: {
  label: string
  icon: ReactNode
  loading: boolean
  size?: ActionIconProps['size'] | undefined
  onClick: () => void
}) {
  return (
    <Tooltip label={label}>
      <ActionIcon
        variant="subtle"
        color="gray"
        {...(size === undefined ? {} : { size })}
        aria-label={label}
        loading={loading}
        onClick={onClick}
      >
        {icon}
      </ActionIcon>
    </Tooltip>
  )
}

// The table's own refresh: it reloads the shown query with its filters and page, and the other
// queries the rows are drawn from (`alsoQueryKeys`).
export function TableRefresh({
  queryKey,
  alsoQueryKeys,
  size,
}: {
  queryKey: QueryKey
  alsoQueryKeys?: readonly QueryKey[] | undefined
  size?: ActionIconProps['size'] | undefined
}) {
  const { t } = useTranslation()
  const client = useQueryClient()
  const shown = new Set([queryKey, ...(alsoQueryKeys ?? [])].map((key) => hashKey(key)))
  const filter = { predicate: (query: Query) => shown.has(query.queryHash) }
  const fetching = useIsFetching(filter)
  // Alone above a table it keeps to the right, as it does at the end of a toolbar.
  return (
    <Group justify="flex-end" ml="auto">
      <TableToolbarIconAction
        label={t(($) => $.table.refresh)}
        icon={<Icon icon={IconRefresh} />}
        loading={fetching > 0}
        size={size}
        onClick={() => void client.refetchQueries(filter)}
      />
    </Group>
  )
}

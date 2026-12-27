import { EmptyState, Stack, Text } from '@mantine/core'
import type { DataGridColumnDef } from '@mantine/data-grid'
import type { QueryKey } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import type { LinkClicks } from '../generated/site-orval/models.ts'
import { useFormat } from '../hooks/useFormat.ts'
import { DataTable } from './DataTable.tsx'

const NO_COLUMNS: never[] = []

/**
 * The clicked links of a Broadcast or an Automation, with how often each was. Renders nothing
 * while no click is recorded: the figures above stay the report. It has no title: a tab names it.
 */
export function LinkClickTable<Link extends LinkClicks>({
  links,
  extraColumns = NO_COLUMNS,
  refreshQueryKey,
  emptyTitle,
}: {
  links: Link[]
  /** Columns after Clicks. With them the table scrolls sideways and the link stays in view. */
  extraColumns?: DataGridColumnDef<Link>[]
  refreshQueryKey?: QueryKey
  emptyTitle?: string
}) {
  const { t } = useTranslation()
  const { formatNumber } = useFormat()

  if (links.length === 0 && !emptyTitle) {
    return null
  }

  return (
    <Stack gap="xs">
      {links.length > 0 && (
        <Text size="sm" c="dimmed">
          {t(($) => $.linkClicks.hint)}
        </Text>
      )}
      <DataTable
        searchPlaceholder={t(($) => $.table.searchUrl)}
        refreshQueryKey={refreshQueryKey}
        emptyState={<EmptyState title={emptyTitle} />}
        rowClick="none"
        withTableBorder
        data={links}
        {...(extraColumns.length > 0 && {
          options: { columnPinning: { start: ['url'], end: [] } },
        })}
        getRowId={(record) => record.url}
        columns={[
          {
            accessorKey: 'url',
            header: t(($) => $.linkClicks.url),
            // Beside extra columns the grid no longer stretches the link: at its default width an
            // address reads as little more than its host.
            ...(extraColumns.length > 0 && { size: 280 }),
            cell: ({ row: { original: link } }) => (
              <Text size="sm" lineClamp={1}>
                {link.url}
              </Text>
            ),
          },
          {
            id: 'clicks',
            header: t(($) => $.linkClicks.clicks),
            meta: { align: 'end' },
            cell: ({ row: { original: link } }) => formatNumber(link.clicks),
          },
          ...extraColumns,
        ]}
      />
    </Stack>
  )
}

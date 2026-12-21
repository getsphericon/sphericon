import { EmptyState, Stack, Text, Title } from '@mantine/core'
import type { QueryKey } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import type { LinkClicks } from '../generated/site-orval/models.ts'
import { useFormat } from '../hooks/useFormat.ts'
import { DataTable } from './DataTable.tsx'

/**
 * The clicked links of a Broadcast or an Automation, with how often each was. Renders nothing
 * while no click is recorded: the figures above stay the report. Without its title where a tab
 * already names it.
 */
export function LinkClickTable({
  links,
  withTitle = true,
  refreshQueryKey,
  emptyTitle,
}: {
  links: LinkClicks[]
  refreshQueryKey?: QueryKey
  emptyTitle?: string
  withTitle?: boolean
}) {
  const { t } = useTranslation()
  const { formatNumber } = useFormat()

  if (links.length === 0 && !emptyTitle) {
    return null
  }

  return (
    <Stack gap="xs">
      {withTitle && <Title order={5}>{t(($) => $.linkClicks.title)}</Title>}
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
        getRowId={(record) => record.url}
        columns={[
          {
            accessorKey: 'url',
            header: t(($) => $.linkClicks.url),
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
        ]}
      />
    </Stack>
  )
}

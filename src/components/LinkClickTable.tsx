import { Stack, Text, Title } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type { LinkClicks } from '../generated/site/types.gen.ts'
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
}: {
  links: LinkClicks[]
  withTitle?: boolean
}) {
  const { t } = useTranslation()
  const { formatNumber } = useFormat()

  if (links.length === 0) {
    return null
  }

  return (
    <Stack gap="xs">
      {withTitle && <Title order={5}>{t(($) => $.linkClicks.title)}</Title>}
      <Text size="sm" c="dimmed">
        {t(($) => $.linkClicks.hint)}
      </Text>
      <DataTable
        withTableBorder
        highlightOnHover
        records={links}
        idAccessor="url"
        columns={[
          {
            accessor: 'url',
            title: t(($) => $.linkClicks.url),
            render: (link) => (
              <Text size="sm" lineClamp={1}>
                {link.url}
              </Text>
            ),
          },
          {
            accessor: 'clicks',
            title: t(($) => $.linkClicks.clicks),
            textAlign: 'right',
            render: (link) => formatNumber(link.clicks),
          },
        ]}
      />
    </Stack>
  )
}

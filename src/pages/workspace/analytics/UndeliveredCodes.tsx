import { Stack, Table, Text, Title } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type { SiteAnalyticsUndeliveredCode } from '../../../generated/site-orval/models.ts'
import { useFormat } from '../../../hooks/useFormat.ts'

// UndeliveredCodes is the undelivered messages of the range split by the code their provider
// reported. It knows no Channel: a report hands it its codes and its words.
export function UndeliveredCodes({
  codes,
  title,
  note,
  counted,
}: {
  codes: SiteAnalyticsUndeliveredCode[]
  title: string
  note: string
  // The header of the count's column: what the Channel's messages are called.
  counted: string
}) {
  const { t } = useTranslation()
  const { formatNumber } = useFormat()
  if (codes.length === 0) {
    return null
  }
  return (
    <Stack gap="xs">
      <Title order={2}>{title}</Title>
      <Text size="sm" c="dimmed">
        {note}
      </Text>
      <Table>
        <Table.Thead>
          <Table.Tr>
            <Table.Th>{t(($) => $.analytics.report.code)}</Table.Th>
            <Table.Th ta="right">{counted}</Table.Th>
          </Table.Tr>
        </Table.Thead>
        <Table.Tbody>
          {codes.map(({ code, messages }) => (
            <Table.Tr key={code ?? ''}>
              <Table.Td>{code ?? t(($) => $.analytics.report.noCode)}</Table.Td>
              <Table.Td ta="right">{formatNumber(messages)}</Table.Td>
            </Table.Tr>
          ))}
        </Table.Tbody>
      </Table>
    </Stack>
  )
}

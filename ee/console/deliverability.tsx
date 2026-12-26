import { Card, Group, Table, Text, Title } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { RateCell } from '#core/components/RateCell.tsx'
import { formatNumber, formatPercent } from '#core/console/format.ts'

import type { StaffDeliverability, StaffRate } from './generated/staffee-orval/models.ts'

// A rate whose percentage is replaced by the floor notice while it is undefined (ADR 0011). A
// Complaint rate also says the share of the deliveries it counts (ADR 0185).
function FlooredRate({
  rate,
  belowFloor,
  coverage,
}: {
  rate: StaffRate
  belowFloor: string
  coverage?: StaffRate
}) {
  const { t } = useTranslation('edition')

  return (
    <RateCell
      counts={rate}
      formatNumber={formatNumber}
      rate={rate.rate === null ? belowFloor : formatPercent(rate.rate)}
      dimmed={rate.rate === null}
    >
      {coverage !== undefined && coverage.rate !== null && (
        <Text size="xs" c="dimmed">
          {t(($) => $.workspace.rates.complaintCoverage, {
            share: formatPercent(coverage.rate),
          })}
        </Text>
      )}
    </RateCell>
  )
}

// The Workspace's Complaint and Bounce rates per Sending domain and its send volume over
// the trailing window: counts only, never content (ADR 0026).
export function DeliverabilityCard({ deliverability }: { deliverability: StaffDeliverability }) {
  const { t } = useTranslation('edition')

  return (
    <Card withBorder>
      <Group justify="space-between" mb="sm">
        <Title order={2}>{t(($) => $.workspace.rates.title)}</Title>
        <Text size="sm" c="dimmed">
          {t(($) => $.workspace.rates.window, { hours: deliverability.windowHours })}
        </Text>
      </Group>
      <Group gap="xs" mb="sm" align="baseline">
        <Text size="sm" c="dimmed">
          {t(($) => $.workspace.rates.sendVolume)}
        </Text>
        <Text size="lg" variant="strong">
          {formatNumber(deliverability.sendVolume)}
        </Text>
      </Group>
      {deliverability.domains.length === 0 ? (
        <Text size="sm" c="dimmed">
          {t(($) => $.workspace.rates.noDomains)}
        </Text>
      ) : (
        <Table.ScrollContainer minWidth={420}>
          <Table>
            <Table.Thead>
              <Table.Tr>
                <Table.Th>{t(($) => $.workspace.rates.domain)}</Table.Th>
                <Table.Th>{t(($) => $.workspace.rates.complaintRate)}</Table.Th>
                <Table.Th>{t(($) => $.workspace.rates.bounceRate)}</Table.Th>
              </Table.Tr>
            </Table.Thead>
            <Table.Tbody>
              {deliverability.domains.map((domain) => (
                <Table.Tr key={domain.sendingDomainId}>
                  <Table.Td>{domain.domain}</Table.Td>
                  <Table.Td>
                    <FlooredRate
                      rate={domain.complaintRate}
                      coverage={domain.complaintCoverage}
                      belowFloor={t(($) => $.workspace.rates.belowComplaintFloor, {
                        floor: deliverability.complaintFloor,
                      })}
                    />
                  </Table.Td>
                  <Table.Td>
                    <FlooredRate
                      rate={domain.bounceRate}
                      belowFloor={t(($) => $.workspace.rates.belowFloor, {
                        floor: deliverability.volumeFloor,
                      })}
                    />
                  </Table.Td>
                </Table.Tr>
              ))}
            </Table.Tbody>
          </Table>
        </Table.ScrollContainer>
      )}
    </Card>
  )
}

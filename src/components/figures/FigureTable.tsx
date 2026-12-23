import { Progress, Stat, Table, Text, VisuallyHidden } from '@mantine/core'
import { isValidElement } from 'react'
import type { ReactElement, ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import type { OpenCount, OpenRate } from '../../generated/site-orval/models.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import type { Change } from '../../utils/change.ts'
import { OpenFigure } from '../openFigure/OpenFigure.tsx'
import { OpenFigureBar } from '../openFigure/OpenFigureBar.tsx'
import { ChangeDiff } from './ChangeDiff.tsx'

export interface FigureRow {
  label: string
  // An amount is a string formatted in its currency, or the element of a figure drawn by its own
  // component (Revenue per recipient); undefined is a figure with no count of its own
  // (click-to-open), shown as a hyphen.
  count: number | string | OpenCount | ReactElement | undefined
  // A rate of the contract, or a share of the count over its base the page works out (null where
  // the base is zero); undefined has no share.
  rate?: number | OpenRate | null
  // What the share is over, worded.
  base?: string
  // A figure that counts against the report: its bar is red and its rise is bad.
  adverse?: boolean
  // A figure whose change has no good direction, such as a duration.
  neutral?: boolean
  // The period before and the change since, read while the table has a period before.
  previous?: ReactNode
  change?: Change | null
  details?: ReactNode
  // A row that breaks down the one above it.
  nested?: boolean
}

export interface FigureGroup {
  title: string
  rows: FigureRow[]
}

function CountCell({ count }: { count: FigureRow['count'] }) {
  const { formatNumber } = useFormat()
  if (count === undefined) {
    return '-'
  }
  if (isValidElement(count)) {
    return count
  }
  if (typeof count === 'object') {
    return <OpenFigure figure={count} compact />
  }
  return typeof count === 'number' ? formatNumber(count) : count
}

function RateCell({ rate }: { rate: number | OpenRate | null }) {
  const { formatRate } = useFormat()
  return typeof rate === 'object' && rate !== null ? (
    <OpenFigure figure={rate} percent compact />
  ) : (
    formatRate(rate)
  )
}

// The bar beside a share: none for a share over nothing. It repeats the share beside it, so it is
// hidden from assistive technology.
function RateBar({ rate, adverse }: { rate: number | OpenRate | null; adverse: boolean }) {
  if (rate === null) {
    return null
  }
  if (typeof rate === 'object') {
    return <OpenFigureBar figure={rate} />
  }
  return (
    <Progress
      value={rate * 100}
      size="sm"
      color={adverse && rate > 0 ? 'red' : 'blue'}
      aria-hidden
    />
  )
}

// Every figure of a report in one table, grouped by stage: a row's count, its share and what the
// share is over, so a count and its rate are never apart. With `previousLabel` it adds the period
// before and the change since.
export function FigureTable({
  groups,
  previousLabel,
}: {
  groups: FigureGroup[]
  previousLabel?: string
}) {
  const { t } = useTranslation()
  const compared = previousLabel !== undefined
  return (
    <Table.ScrollContainer minWidth={compared ? 720 : 560}>
      <Table verticalSpacing={6} withTableBorder>
        <Table.Thead>
          <Table.Tr>
            <Table.Th>{t(($) => $.figureTable.columns.figure)}</Table.Th>
            <Table.Th ta="right">{t(($) => $.figureTable.columns.count)}</Table.Th>
            <Table.Th ta="right">{t(($) => $.figureTable.columns.share)}</Table.Th>
            <Table.Th w="20%">
              <VisuallyHidden>{t(($) => $.figureTable.columns.bar)}</VisuallyHidden>
            </Table.Th>
            <Table.Th>{t(($) => $.figureTable.columns.base)}</Table.Th>
            {compared && (
              <>
                <Table.Th ta="right">{previousLabel}</Table.Th>
                <Table.Th ta="right">{t(($) => $.figureTable.columns.change)}</Table.Th>
              </>
            )}
          </Table.Tr>
        </Table.Thead>
        {groups.map((group) => (
          <Table.Tbody key={group.title}>
            <Table.Tr bg="var(--mantine-color-default-hover)">
              <Table.Th colSpan={compared ? 7 : 5} scope="colgroup">
                <Text size="xs" fw={700} tt="uppercase">
                  {group.title}
                </Text>
              </Table.Th>
            </Table.Tr>
            {group.rows.map((row) => (
              <Table.Tr key={row.label}>
                <Table.Td {...(row.nested ? { pl: 'xl' } : {})}>
                  <Text size="sm" {...(row.nested ? { c: 'dimmed' } : {})}>
                    {row.label}
                  </Text>
                  {row.details}
                </Table.Td>
                <Table.Td ta="right" {...(row.nested ? {} : { fw: 600 })}>
                  <CountCell count={row.count} />
                </Table.Td>
                <Table.Td ta="right">
                  {row.rate === undefined ? null : <RateCell rate={row.rate} />}
                </Table.Td>
                <Table.Td>
                  {row.rate === undefined ? null : (
                    <RateBar rate={row.rate} adverse={row.adverse === true} />
                  )}
                </Table.Td>
                <Table.Td>
                  <Text size="xs" c="dimmed">
                    {row.base}
                  </Text>
                </Table.Td>
                {compared && (
                  <>
                    <Table.Td ta="right">
                      <Text component="span" size="sm" c="dimmed">
                        {row.previous}
                      </Text>
                    </Table.Td>
                    <Table.Td ta="right">
                      <Stat size="xs" display="inline-flex">
                        <ChangeDiff
                          change={row.change ?? null}
                          adverse={row.adverse ?? false}
                          neutral={row.neutral ?? false}
                        />
                      </Stat>
                    </Table.Td>
                  </>
                )}
              </Table.Tr>
            ))}
          </Table.Tbody>
        ))}
      </Table>
    </Table.ScrollContainer>
  )
}

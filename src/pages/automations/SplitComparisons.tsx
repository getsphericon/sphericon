import { Group, Select, Stack, Table, Text, Title } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { range } from 'es-toolkit'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { PathComparisonFigure } from '../../components/PathComparisonFigure.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import type {
  AbsentFigure,
  AutomationReport,
  AutomationSplitFigures,
} from '../../generated/site-orval/models.ts'
import { getSiteAutomationReportsGetSuspenseQueryOptions } from '../../generated/site-orval/site-automations/site-automations.ts'
import { useFormat } from '../../hooks/useFormat.ts'

// The line that says why a figure is absent, by its reason.
const ABSENT_KEY = {
  no_goal: 'absentNoGoal',
  paths_unlike: 'absentPathsUnlike',
} as const satisfies Record<AbsentFigure['reason'], 'absentNoGoal' | 'absentPathsUnlike'>

// The Splits of one version, each path compared with the first (ADR 0192). The live version is read
// with the report and picked first; an earlier one is read on request, by its number, and shows
// the comparison it ended with. A comparison is within one version: publishing a new one starts it
// again, which the tab says.
export function SplitComparisons({
  workspaceId,
  automationId,
  report,
  liveNumber,
}: {
  workspaceId: string
  automationId: string
  report: AutomationReport
  liveNumber: number | undefined
}) {
  const { t } = useTranslation()
  const [picked, setPicked] = useState<number>()
  const versions =
    liveNumber === undefined
      ? []
      : [
          {
            value: String(liveNumber),
            label: t(($) => $.automations.report.splits.versionLive, { number: liveNumber }),
          },
          ...range(liveNumber - 1, 0, -1).map((number) => ({
            value: String(number),
            label: t(($) => $.automations.report.splits.versionOption, { number }),
          })),
        ]

  return (
    <Stack>
      <Group justify="space-between" align="end" wrap="wrap">
        <Text size="sm" c="dimmed">
          {t(($) => $.automations.report.splits.restart)}
        </Text>
        {versions.length > 0 && (
          <Select
            size="sm"
            label={t(($) => $.automations.report.splits.versionLabel)}
            allowDeselect={false}
            data={versions}
            value={String(picked ?? liveNumber)}
            onChange={(value) =>
              setPicked(value === null || Number(value) === liveNumber ? undefined : Number(value))
            }
          />
        )}
      </Group>
      {picked === undefined ? (
        <SplitList splits={report.splits} currency={report.revenuePerRecipient.reportingCurrency} />
      ) : (
        <QueryBoundary
          fallback={<BlockSkeleton />}
          errorTitle={t(($) => $.automations.report.splits.loadError)}
        >
          <EarlierSplits workspaceId={workspaceId} automationId={automationId} version={picked} />
        </QueryBoundary>
      )}
    </Stack>
  )
}

// An earlier version's Splits, read when it is picked.
function EarlierSplits({
  workspaceId,
  automationId,
  version,
}: {
  workspaceId: string
  automationId: string
  version: number
}) {
  const { data } = useSuspenseQuery(
    getSiteAutomationReportsGetSuspenseQueryOptions(workspaceId, automationId, { version }),
  )
  return <SplitList splits={data.splits} currency={data.revenuePerRecipient.reportingCurrency} />
}

function SplitList({
  splits,
  currency,
}: {
  splits: AutomationSplitFigures[]
  currency: string | null
}) {
  const { t } = useTranslation()
  if (splits.length === 0) {
    return (
      <Text size="sm" c="dimmed">
        {t(($) => $.automations.report.splits.empty)}
      </Text>
    )
  }
  return splits.map((split, index) => (
    <SplitSection key={split.stepId} split={split} number={index + 1} currency={currency} />
  ))
}

function SplitSection({
  split,
  number,
  currency,
}: {
  split: AutomationSplitFigures
  number: number
  currency: string | null
}) {
  const { t } = useTranslation()
  const { formatNumber } = useFormat()
  const place = (pathId: string) => split.paths.findIndex((path) => path.pathId === pathId) + 1
  return (
    <Stack gap="xs">
      <Title order={5}>{t(($) => $.automations.report.splits.title, { number })}</Title>
      <Text size="sm" c="dimmed">
        {t(($) => $.automations.report.splits.window, { days: split.conversionWindowDays })}
      </Text>
      <Table.ScrollContainer minWidth={420}>
        <Table withTableBorder>
          <Table.Thead>
            <Table.Tr>
              <Table.Th>{t(($) => $.automations.report.splits.path)}</Table.Th>
              <Table.Th>{t(($) => $.automations.report.splits.enrollments)}</Table.Th>
              <Table.Th>{t(($) => $.automations.report.splits.counted)}</Table.Th>
              <Table.Th>{t(($) => $.automations.report.splits.conversions)}</Table.Th>
            </Table.Tr>
          </Table.Thead>
          <Table.Tbody>
            {split.paths.map((path, index) => (
              <Table.Tr key={path.pathId}>
                <Table.Td>
                  {t(($) => $.automations.pathNumbered, { number: index + 1 })}
                  {index === 0 ? ` · ${t(($) => $.automations.report.splits.control)}` : ''}
                </Table.Td>
                <Table.Td>{formatNumber(path.enrollments)}</Table.Td>
                <Table.Td>{formatNumber(path.counted)}</Table.Td>
                <Table.Td>
                  {path.conversions === undefined ? '-' : formatNumber(path.conversions)}
                </Table.Td>
              </Table.Tr>
            ))}
          </Table.Tbody>
        </Table>
      </Table.ScrollContainer>
      {split.absent.map((absent) => (
        <Text key={absent.figure} size="sm" c="dimmed">
          {t(($) => $.automations.report.splits[ABSENT_KEY[absent.reason]], {
            figure: t(($) => $.automations.report.splits.absent[absent.figure]),
          })}
        </Text>
      ))}
      {split.comparisons.length > 0 && (
        <Text size="sm" c="dimmed">
          {t(($) => $.automations.report.splits.collectingNote)}
        </Text>
      )}
      {split.comparisons.map((comparison) => (
        <Stack key={`${comparison.figure}/${comparison.path.pathId}`} gap={2}>
          <Text size="sm">
            {t(($) => $.automations.pathNumbered, { number: place(comparison.path.pathId) })}
          </Text>
          <PathComparisonFigure comparison={comparison} currency={currency} />
        </Stack>
      ))}
    </Stack>
  )
}

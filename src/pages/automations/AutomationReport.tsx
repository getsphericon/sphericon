import {
  Card,
  Group,
  Progress,
  SegmentedControl,
  SimpleGrid,
  Stack,
  Table,
  Tabs,
  Text,
  Title,
  VisuallyHidden,
} from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { sumBy } from 'es-toolkit'
import { startTransition, useState } from 'react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { ApiErrorAlert } from '../../components/ApiErrorAlert.tsx'
import { LinkClickTable } from '../../components/LinkClickTable.tsx'
import { MachineOpensLine } from '../../components/openFigure/MachineOpensLine.tsx'
import { OutcomeLines } from '../../components/OutcomeCounts.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import {
  RevenuePerRecipientCard,
  RevenuePerRecipientFigure,
} from '../../components/RevenuePerRecipientFigure.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import { StatCard } from '../../components/StatCard.tsx'
import { TableRefresh } from '../../components/TableRefresh.tsx'
import { UnsubscribesLink } from '../../components/UnsubscribesLink.tsx'
import { siteAutomationReportsGetOptions } from '../../generated/site/@tanstack/react-query.gen.ts'
import type {
  AutomationPeriodResults,
  AutomationReport,
  AutomationReportPeriod,
  AutomationStep,
  DeferralCauseCount,
} from '../../generated/site/types.gen.ts'
import { zAutomationReportPeriod, zBroadcastChannel } from '../../generated/site/zod.gen.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { Route as skippedEntriesRoute } from '../../routes/workspaces/$workspaceId/automations/$automationId/skipped-entries.tsx'
import { formatMessageRevenue } from '../../utils/messageRevenue.ts'
import { reportedStepLabel } from './stepLabel.ts'

const PERIODS = zAutomationReportPeriod.options

// How many Enrollments wait at a Step now, whatever the cause.
function waitingTotal(waitingByCause: DeferralCauseCount[]): number {
  return sumBy(waitingByCause, ({ count }) => count)
}

// The enrollments that ended in a period, whatever their outcome: what an outcome's share is over.
// Those that entered in it are another cohort (an enrollment counts as entered on the day it began
// and under its outcome on the day it ended), so a share of them would mix the two.
function endedIn(results: AutomationPeriodResults): number {
  return results.completed + results.goalReached + results.exited + results.failed
}

function shareOf(count: number, base: number): number | null {
  return base === 0 ? null : count / base
}

// The entries a period's entry checks refused, by reason, labelled.
function useRefusedReasons() {
  const { t } = useTranslation()
  return (skipped: AutomationPeriodResults['skipped']) =>
    [
      { key: 'cycle', label: t(($) => $.automations.results.skippedCycle), count: skipped.cycle },
      {
        key: 'activeEnrollment',
        label: t(($) => $.automations.results.skippedActiveEnrollment),
        count: skipped.activeEnrollment,
      },
      { key: 'once', label: t(($) => $.automations.results.skippedOnce), count: skipped.once },
      {
        key: 'cooldown',
        label: t(($) => $.automations.results.skippedCooldown),
        count: skipped.cooldown,
      },
      {
        key: 'noEnrollmentKey',
        label: t(($) => $.automations.results.skippedNoEnrollmentKey),
        count: skipped.noEnrollmentKey,
      },
      {
        key: 'enrollmentCeiling',
        label: t(($) => $.automations.results.skippedEnrollmentCeiling),
        count: skipped.enrollmentCeiling,
      },
      {
        key: 'missed',
        label: t(($) => $.automations.results.skippedMissed),
        count: skipped.missed,
      },
      {
        key: 'sendLocked',
        label: t(($) => $.automations.results.skippedSendLocked),
        count: skipped.sendLocked,
      },
    ] as const
}

// A change from the period before as quiet text, not a badge: green while it is good, red while it
// is bad (`adverse` turns a rise bad), dimmed while it is none or has no direction (`neutral`).
function Change({
  change,
  adverse = false,
  neutral = false,
}: {
  change: string | null
  adverse?: boolean
  neutral?: boolean
}) {
  if (change === null) {
    return null
  }
  const rose = change.startsWith('+')
  const flat = neutral || !/[1-9]/.test(change)
  const good = adverse ? !rose : rose
  let color = good ? 'teal.7' : 'red.7'
  if (flat) {
    color = 'dimmed'
  }
  return (
    <Text component="span" size="sm" fw={500} c={color}>
      {change}
    </Text>
  )
}

// A key figure as a card, as the Broadcast report has them: the figure large, its change in the
// corner and what it is of under it. The card is an article named by its label.
function Headline({
  label,
  value,
  change,
  adverse,
  children,
}: {
  label: string
  value: string
  change: string | null
  adverse?: boolean
  children: ReactNode
}) {
  return (
    <Card component="article" withBorder padding="md" aria-label={label}>
      <Group justify="space-between" gap="xs" wrap="nowrap">
        <Text size="sm" c="dimmed">
          {label}
        </Text>
        <Change change={change} adverse={adverse ?? false} />
      </Group>
      <Text component="div" fz={32} fw={700} lh={1.2}>
        {value}
      </Text>
      <Text component="div" size="sm" c="dimmed">
        {children}
      </Text>
    </Card>
  )
}

interface Row {
  label: string
  count: ReactNode
  // A share of the count over its base, null where the base is zero; undefined has no share.
  rate?: number | null
  base?: string
  // A figure that counts against the automation: its bar is red and its rise is bad.
  adverse?: boolean
  // A figure whose change has no good direction, such as a duration.
  neutral?: boolean
  previous: ReactNode
  change: string | null
  details?: ReactNode
  // A row that breaks down the one above it.
  nested?: boolean
}

// Every figure of the period in one table grouped by stage, as the Broadcast report's: a row's
// count, its share and what the share is over, and the period before with the change since.
function FigureTable({
  groups,
  previousLabel,
}: {
  groups: { title: string; rows: Row[] }[]
  previousLabel: string
}) {
  const { t } = useTranslation()
  const { formatRate } = useFormat()
  return (
    <Table.ScrollContainer minWidth={720}>
      <Table verticalSpacing={6} withTableBorder>
        <Table.Thead>
          <Table.Tr>
            <Table.Th>{t(($) => $.automations.report.columns.figure)}</Table.Th>
            <Table.Th ta="right">{t(($) => $.automations.report.columns.count)}</Table.Th>
            <Table.Th ta="right">{t(($) => $.automations.report.columns.share)}</Table.Th>
            <Table.Th w="16%">
              <VisuallyHidden>{t(($) => $.automations.report.columns.bar)}</VisuallyHidden>
            </Table.Th>
            <Table.Th>{t(($) => $.automations.report.columns.base)}</Table.Th>
            <Table.Th ta="right">{previousLabel}</Table.Th>
            <Table.Th ta="right">{t(($) => $.automations.report.change)}</Table.Th>
          </Table.Tr>
        </Table.Thead>
        {groups.map((group) => (
          <Table.Tbody key={group.title}>
            <Table.Tr bg="var(--mantine-color-default-hover)">
              <Table.Th colSpan={7} scope="colgroup">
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
                  {row.count}
                </Table.Td>
                <Table.Td ta="right">
                  {row.rate === undefined ? null : formatRate(row.rate)}
                </Table.Td>
                <Table.Td>
                  {row.rate === undefined || row.rate === null ? null : (
                    <Progress
                      size="sm"
                      value={row.rate * 100}
                      color={row.adverse && row.rate > 0 ? 'red' : 'blue'}
                      aria-hidden
                    />
                  )}
                </Table.Td>
                <Table.Td>
                  <Text size="xs" c="dimmed">
                    {row.base}
                  </Text>
                </Table.Td>
                <Table.Td ta="right">
                  <Text component="span" size="sm" c="dimmed">
                    {row.previous}
                  </Text>
                </Table.Td>
                <Table.Td ta="right">
                  <Change
                    change={row.change}
                    adverse={row.adverse ?? false}
                    neutral={row.neutral ?? false}
                  />
                </Table.Td>
              </Table.Tr>
            ))}
          </Table.Tbody>
        ))}
      </Table>
    </Table.ScrollContainer>
  )
}

// What an Automation's Enrollments did over the period against the period before: the key figures
// as cards above the tabs (`show="cards"`), or every figure in one table in the first tab
// (`show="table"`), both read the same way. An outcome's share is over the enrollments that ended
// in the period, and the change of a share is in percentage points.
function ResultsFigures({
  workspaceId,
  automationId,
  report,
  hasGoal,
  show,
}: {
  workspaceId: string
  automationId: string
  report: AutomationReport
  hasGoal: boolean
  show: 'cards' | 'table'
}) {
  const { t } = useTranslation()
  const {
    formatChange,
    formatDate,
    formatDuration,
    formatNumber,
    formatPointChange,
    formatRate,
    locale,
  } = useFormat()
  const refusedReasons = useRefusedReasons()
  const { current, previous } = report.results
  const ended = endedIn(current)
  const endedBefore = endedIn(previous)
  const refusedNow = refusedReasons(current.skipped)
  const refusedBefore = refusedReasons(previous.skipped)
  const refused = sumBy(refusedNow, ({ count }) => count)
  const refusedEarlier = sumBy(refusedBefore, ({ count }) => count)
  const revenue = formatMessageRevenue(current.revenue, locale)
  const revenueBefore = formatMessageRevenue(previous.revenue, locale)
  const skippedLink = { to: skippedEntriesRoute.to, params: { workspaceId, automationId } }
  // Goal reached is shown while the live version names a goal, or while either period counts one.
  const showGoal = hasGoal || current.goalReached > 0 || previous.goalReached > 0

  const pointChange = (now: number, before: number) => {
    const rate = shareOf(now, ended)
    const rateBefore = shareOf(before, endedBefore)
    return rate === null || rateBefore === null
      ? null
      : t(($) => $.automations.report.pointChange, { change: formatPointChange(rate, rateBefore) })
  }
  const outcome = (label: string, [now, before]: [number, number], adverse = false): Row => ({
    label,
    count: formatNumber(now),
    rate: shareOf(now, ended),
    base: t(($) => $.automations.report.base.ended),
    adverse,
    previous: `${formatNumber(before)} · ${formatRate(shareOf(before, endedBefore))}`,
    change: formatChange(now, before),
  })
  const count = (label: string, now: number, before: number): Row => ({
    label,
    count: formatNumber(now),
    previous: formatNumber(before),
    change: formatChange(now, before),
  })

  const groups = [
    {
      title: t(($) => $.automations.report.groups.entry),
      rows: [
        count(
          t(($) => $.automations.results.entered),
          current.entered,
          previous.entered,
        ),
        count(
          t(($) => $.automations.results.contacts),
          current.contacts,
          previous.contacts,
        ),
        {
          label: t(($) => $.automations.report.refused),
          count: formatNumber(refused),
          rate: shareOf(refused, refused + current.entered),
          base: t(($) => $.automations.report.base.attempts),
          adverse: true,
          previous: formatNumber(refusedEarlier),
          change: formatChange(refused, refusedEarlier),
          details:
            refused + refusedEarlier > 0 ? (
              <AnchorLink {...skippedLink} size="xs">
                {t(($) => $.automations.report.seeRefused)}
              </AnchorLink>
            ) : null,
        },
        // A reason that refused none in either period has no row.
        ...refusedNow.flatMap((reason, index) => {
          const before = refusedBefore[index]?.count ?? 0
          return reason.count + before === 0
            ? []
            : [{ ...count(reason.label, reason.count, before), adverse: true, nested: true }]
        }),
      ] satisfies Row[],
    },
    {
      title: t(($) => $.automations.report.groups.outcomes),
      rows: [
        ...(showGoal
          ? [
              outcome(
                t(($) => $.automations.results.goalReached),
                [current.goalReached, previous.goalReached],
              ),
            ]
          : []),
        outcome(
          t(($) => $.automations.results.completed),
          [current.completed, previous.completed],
        ),
        outcome(
          t(($) => $.automations.results.exited),
          [current.exited, previous.exited],
          true,
        ),
        outcome(
          t(($) => $.automations.results.failed),
          [current.failed, previous.failed],
          true,
        ),
        {
          label: t(($) => $.automations.results.averageDuration),
          count:
            current.averageDurationSeconds === null
              ? '–'
              : formatDuration(current.averageDurationSeconds),
          neutral: true,
          previous:
            previous.averageDurationSeconds === null
              ? '–'
              : formatDuration(previous.averageDurationSeconds),
          change:
            current.averageDurationSeconds === null || previous.averageDurationSeconds === null
              ? null
              : formatChange(current.averageDurationSeconds, previous.averageDurationSeconds),
        },
      ] satisfies Row[],
    },
    // Orders, Revenue and Revenue per recipient are left out while the Reporting currency is
    // unset: no figure, not a zero.
    ...(revenue === null || revenueBefore === null
      ? []
      : [
          {
            title: t(($) => $.automations.report.groups.revenue),
            rows: [
              count(
                t(($) => $.automations.results.orders),
                current.revenue.orders,
                previous.revenue.orders,
              ),
              {
                label: t(($) => $.automations.results.revenue),
                count: revenue,
                previous: revenueBefore,
                change: formatChange(current.revenue.amount, previous.revenue.amount),
              },
              {
                label: t(($) => $.automations.results.perRecipient),
                count: <RevenuePerRecipientFigure figure={current.revenuePerRecipient} />,
                previous: <RevenuePerRecipientFigure figure={previous.revenuePerRecipient} />,
                change: null,
              },
            ] satisfies Row[],
          },
        ]),
  ]

  const exitedOrFailed = current.exited + current.failed
  const exitedOrFailedBefore = previous.exited + previous.failed
  const settled = showGoal
    ? {
        label: t(($) => $.automations.report.goalConversion),
        now: current.goalReached,
        before: previous.goalReached,
      }
    : {
        label: t(($) => $.automations.results.completed),
        now: current.completed,
        before: previous.completed,
      }

  if (show === 'cards') {
    return (
      <SimpleGrid cols={{ base: 2, md: revenue === null ? 3 : 4 }}>
        <Headline
          label={t(($) => $.automations.results.entered)}
          value={formatNumber(current.entered)}
          change={formatChange(current.entered, previous.entered)}
        >
          {t(($) => $.automations.report.enrolledContacts, { count: current.contacts })}
          {' · '}
          <AnchorLink {...skippedLink} size="sm">
            {t(($) => $.automations.report.refusedCount, { count: refused })}
          </AnchorLink>
        </Headline>
        <Headline
          label={settled.label}
          value={formatRate(shareOf(settled.now, ended))}
          change={pointChange(settled.now, settled.before)}
        >
          {t(($) => $.automations.report.ofEnded, { part: settled.now, whole: ended })}
        </Headline>
        <Headline
          label={t(($) => $.automations.report.exitedOrFailed)}
          value={formatRate(shareOf(exitedOrFailed, ended))}
          change={pointChange(exitedOrFailed, exitedOrFailedBefore)}
          adverse
        >
          {t(($) => $.automations.report.ofEnded, { part: exitedOrFailed, whole: ended })}
        </Headline>
        {revenue === null ? null : (
          <Headline
            label={t(($) => $.automations.results.revenue)}
            value={revenue}
            change={formatChange(current.revenue.amount, previous.revenue.amount)}
          >
            {t(($) => $.automations.report.orders, { count: current.revenue.orders })}
          </Headline>
        )}
      </SimpleGrid>
    )
  }
  return (
    <Stack>
      <FigureTable
        groups={groups}
        previousLabel={t(($) => $.automations.results.previous, {
          period: t(($) => $.automations.results.periods[report.results.period]),
        })}
      />
      <Text size="xs" c="dimmed">
        {t(($) => $.automations.results.hint, {
          from: formatDate(current.from),
          to: formatDate(current.to),
        })}
      </Text>
    </Stack>
  )
}

// What each send Step sent and skipped, by its id over every version, named by its place in the live
// version; or, once more than one version sent, by version. A skipped send moves the Enrollment on
// (ADR 0081), so this is where a Step that missed people shows, with why, and where Enrollments wait
// now for a send of theirs to go, with what for (ADR 0178). Renders nothing before any send or wait.
function StepFigures({
  report,
  liveSteps,
}: {
  report: AutomationReport
  liveSteps: AutomationStep[]
}) {
  const { t } = useTranslation()
  const { formatNumber } = useFormat()
  const [view, setView] = useState('step')

  if (report.steps.length === 0) {
    return null
  }
  const byVersion = new Set(report.versionSteps.map((figures) => figures.version)).size > 1
  const rows =
    byVersion && view === 'version'
      ? report.versionSteps
      : report.steps.map((figures) => ({ ...figures, version: null }))

  return (
    <Stack gap="xs">
      <Group justify="space-between" wrap="nowrap" align="flex-start">
        <Stack gap={4}>
          <Title order={5}>{t(($) => $.automations.stepFigures.title)}</Title>
          <Text size="sm" c="dimmed">
            {t(($) => $.automations.stepFigures.hint)}
          </Text>
        </Stack>
        {byVersion && (
          <SegmentedControl
            size="xs"
            value={view}
            onChange={setView}
            data={[
              { value: 'step', label: t(($) => $.automations.report.byStep) },
              { value: 'version', label: t(($) => $.automations.report.byVersion) },
            ]}
          />
        )}
      </Group>
      <Table.ScrollContainer minWidth={320}>
        <Table withTableBorder>
          <Table.Thead>
            <Table.Tr>
              {view === 'version' && byVersion && (
                <Table.Th>{t(($) => $.automations.stepFigures.version)}</Table.Th>
              )}
              <Table.Th>{t(($) => $.automations.stepFigures.step)}</Table.Th>
              <Table.Th>{t(($) => $.automations.stepFigures.sent)}</Table.Th>
              <Table.Th>{t(($) => $.automations.stepFigures.skipped)}</Table.Th>
              <Table.Th>{t(($) => $.automations.stepFigures.waiting)}</Table.Th>
              <Table.Th>{t(($) => $.messageRevenue.perRecipient)}</Table.Th>
            </Table.Tr>
          </Table.Thead>
          <Table.Tbody>
            {rows.map((figures) => (
              <Table.Tr key={`${figures.version ?? ''}:${figures.stepId}`}>
                {figures.version !== null && <Table.Td>{figures.version}</Table.Td>}
                <Table.Td>{reportedStepLabel(t, liveSteps, figures.stepId)}</Table.Td>
                <Table.Td>
                  {formatNumber(figures.sent)}
                  {figures.singleZone > 0 && (
                    <Text size="xs" c="dimmed">
                      {t(($) => $.automations.stepFigures.singleZone, {
                        count: figures.singleZone,
                      })}
                    </Text>
                  )}
                </Table.Td>
                <Table.Td>
                  {formatNumber(figures.skipped)}
                  <OutcomeLines skippedByReason={figures.skippedByReason} />
                </Table.Td>
                <Table.Td>
                  {formatNumber(waitingTotal(figures.waitingByCause))}
                  <OutcomeLines waitingByCause={figures.waitingByCause} />
                </Table.Td>
                <Table.Td>
                  <RevenuePerRecipientFigure figure={figures.revenuePerRecipient} />
                </Table.Td>
              </Table.Tr>
            ))}
          </Table.Tbody>
        </Table>
      </Table.ScrollContainer>
    </Stack>
  )
}

// What each Wait until on a date let go on at once in the period instead of waiting, by why: its
// moment had passed, the Contact held no date, or the moment lay more than 366 days ahead (ADR
// 0126). Named by its place in the live version; renders nothing while none let anyone go on.
function WaitUntilFigures({
  report,
  liveSteps,
}: {
  report: AutomationReport
  liveSteps: AutomationStep[]
}) {
  const { t } = useTranslation()
  const { formatNumber } = useFormat()

  if (report.waitUntilSteps.length === 0) {
    return null
  }

  return (
    <Stack gap="xs">
      <Title order={5}>{t(($) => $.automations.waitUntilFigures.title)}</Title>
      <Text size="sm" c="dimmed">
        {t(($) => $.automations.waitUntilFigures.hint)}
      </Text>
      <Table.ScrollContainer minWidth={320}>
        <Table withTableBorder>
          <Table.Thead>
            <Table.Tr>
              <Table.Th>{t(($) => $.automations.waitUntilFigures.step)}</Table.Th>
              <Table.Th>{t(($) => $.automations.waitUntilFigures.past)}</Table.Th>
              <Table.Th>{t(($) => $.automations.waitUntilFigures.noDate)}</Table.Th>
              <Table.Th>{t(($) => $.automations.waitUntilFigures.beyondBound)}</Table.Th>
            </Table.Tr>
          </Table.Thead>
          <Table.Tbody>
            {report.waitUntilSteps.map((figures) => (
              <Table.Tr key={figures.stepId}>
                <Table.Td>{reportedStepLabel(t, liveSteps, figures.stepId)}</Table.Td>
                <Table.Td>{formatNumber(figures.past)}</Table.Td>
                <Table.Td>{formatNumber(figures.noDate)}</Table.Td>
                <Table.Td>{formatNumber(figures.beyondBound)}</Table.Td>
              </Table.Tr>
            ))}
          </Table.Tbody>
        </Table>
      </Table.ScrollContainer>
    </Stack>
  )
}

// The unsubscribes recorded through an Automation, with a link per Channel any were recorded on to
// the people who unsubscribed there (ADR 0213).
function UnsubscribedCard({
  workspaceId,
  automationId,
  report,
}: {
  workspaceId: string
  automationId: string
  report: AutomationReport
}) {
  const { t } = useTranslation()
  const { formatNumber } = useFormat()
  const counts = report.unsubscribed
  const channels = zBroadcastChannel.options.filter((channel) => counts[channel] > 0)
  return (
    <StatCard
      label={t(($) => $.automations.unsubscribed)}
      value={sumBy(channels, (channel) => counts[channel])}
    >
      {channels.map((channel) => (
        <Text key={channel} size="xs">
          <UnsubscribesLink workspaceId={workspaceId} channel={channel} send={{ automationId }}>
            {t(($) => $.automations.unsubscribedOn, {
              channel: t(($) => $.broadcasts.channels[channel]),
              n: formatNumber(counts[channel]),
            })}
          </UnsubscribesLink>
        </Text>
      ))}
    </StatCard>
  )
}

// How the messages of an Automation were delivered and engaged with over its whole history.
function Engagement({
  workspaceId,
  automationId,
  report,
}: {
  workspaceId: string
  automationId: string
  report: AutomationReport
}) {
  const { t } = useTranslation()
  const { locale } = useFormat()
  const revenue = formatMessageRevenue(report.revenue, locale)
  return (
    <Stack gap="xs">
      <Text size="sm" c="dimmed">
        {t(($) => $.automations.engagementHint)}
      </Text>
      <SimpleGrid cols={{ base: 2, sm: 3 }}>
        <StatCard label={t(($) => $.automations.opens)} value={report.opens}>
          <MachineOpensLine
            figure={report.machineOpens}
            eventsRetentionDays={report.eventsRetentionDays}
          />
        </StatCard>
        <StatCard label={t(($) => $.automations.clicks)} value={report.clicks} />
        <StatCard label={t(($) => $.automations.delivered)} value={report.delivered} />
        <StatCard label={t(($) => $.automations.bounced)} value={report.bounced} />
        <StatCard label={t(($) => $.automations.complained)} value={report.complained} />
        <StatCard label={t(($) => $.automations.captured)} value={report.captured} />
        <UnsubscribedCard workspaceId={workspaceId} automationId={automationId} report={report} />
        {revenue !== null && (
          <>
            <StatCard label={t(($) => $.messageRevenue.orders)} value={report.revenue.orders} />
            <StatCard label={t(($) => $.messageRevenue.revenue)} value={revenue} />
            <RevenuePerRecipientCard figure={report.revenuePerRecipient} />
          </>
        )}
      </SimpleGrid>
    </Stack>
  )
}

/**
 * An Automation's report, laid out as the Broadcast report is (ADR 0210): the period control, the
 * key figures of the period picked and every one of them in a table, then tabs for its send Steps,
 * the engagement of its messages over its whole history, its clicked links, its Enrollments and
 * its live version (`enrollments` and `liveVersion`, which the page builds). Steps are named by the
 * live version's (`liveSteps`). The report on screen stays while the one of another period loads;
 * until one is picked, the request names none and the contract's default is the one the answer
 * reports.
 */
export function AutomationReport({
  workspaceId,
  automationId,
  liveSteps,
  hasGoal,
  enrollments,
  liveVersion,
}: {
  workspaceId: string
  automationId: string
  liveSteps: AutomationStep[]
  hasGoal: boolean
  enrollments: ReactNode
  liveVersion: ReactNode
}) {
  const { t } = useTranslation()
  const [picked, setPicked] = useState<AutomationReportPeriod>()
  const reportOptions = siteAutomationReportsGetOptions({
    path: { workspaceId, automationId },
    ...(picked === undefined ? {} : { query: { period: picked } }),
  })

  return (
    <QueryBoundary
      fallback={<BlockSkeleton />}
      errorTitle={t(($) => $.automations.results.loadError)}
    >
      <ReportView
        workspaceId={workspaceId}
        automationId={automationId}
        liveSteps={liveSteps}
        hasGoal={hasGoal}
        options={reportOptions}
        picked={picked}
        // A transition, so the report of the period on screen stays while the next one loads.
        onPick={(period) => startTransition(() => setPicked(period))}
        enrollments={enrollments}
        liveVersion={liveVersion}
      />
    </QueryBoundary>
  )
}

function ReportView({
  workspaceId,
  automationId,
  liveSteps,
  hasGoal,
  options,
  picked,
  onPick,
  enrollments,
  liveVersion,
}: {
  workspaceId: string
  automationId: string
  liveSteps: AutomationStep[]
  hasGoal: boolean
  options: ReturnType<typeof siteAutomationReportsGetOptions>
  picked: AutomationReportPeriod | undefined
  onPick: (period: AutomationReportPeriod | undefined) => void
  enrollments: ReactNode
  liveVersion: ReactNode
}) {
  const { t } = useTranslation()
  const { formatDate } = useFormat()
  const reportQuery = useSuspenseQuery(options)
  const report = reportQuery.data
  const { current } = report.results

  return (
    <Stack>
      <Group justify="space-between" wrap="wrap">
        <Text size="sm" c="dimmed">
          {t(($) => $.automations.report.range, {
            from: formatDate(current.from),
            to: formatDate(current.to),
            period: t(($) => $.automations.results.periods[report.results.period]),
          })}
        </Text>
        <Group gap="xs" wrap="nowrap">
          {/* The size of the header's controls, so the two rows line up. */}
          <SegmentedControl
            size="sm"
            value={picked ?? report.results.period}
            onChange={(value) => onPick(PERIODS.find((p) => p === value))}
            data={PERIODS.map((p) => ({
              value: p,
              label: t(($) => $.automations.results.periods[p]),
            }))}
          />
          <TableRefresh queryKey={options.queryKey} />
        </Group>
      </Group>
      {/* A failed refresh keeps the figures under the alert; a failed first load is the
          boundary's. */}
      {reportQuery.isError && (
        <ApiErrorAlert
          error={reportQuery.error}
          title={t(($) => $.automations.results.loadError)}
        />
      )}
      <ResultsFigures
        workspaceId={workspaceId}
        automationId={automationId}
        report={report}
        hasGoal={hasGoal}
        show="cards"
      />
      <Tabs defaultValue="figures">
        <Tabs.List>
          <Tabs.Tab value="figures">{t(($) => $.automations.report.allFigures)}</Tabs.Tab>
          <Tabs.Tab value="steps">{t(($) => $.automations.stepsLabel)}</Tabs.Tab>
          <Tabs.Tab value="engagement">{t(($) => $.automations.report.tabs.engagement)}</Tabs.Tab>
          <Tabs.Tab value="links">{t(($) => $.linkClicks.title)}</Tabs.Tab>
          <Tabs.Tab value="enrollments">{t(($) => $.automations.enrollmentsTitle)}</Tabs.Tab>
          <Tabs.Tab value="live">{t(($) => $.automations.report.tabs.liveVersion)}</Tabs.Tab>
        </Tabs.List>
        <Tabs.Panel value="figures" pt="md">
          <ResultsFigures
            workspaceId={workspaceId}
            automationId={automationId}
            report={report}
            hasGoal={hasGoal}
            show="table"
          />
        </Tabs.Panel>
        <Tabs.Panel value="steps" pt="md">
          {report.steps.length === 0 && report.waitUntilSteps.length === 0 ? (
            <Text size="sm" c="dimmed">
              {t(($) => $.automations.report.noSends)}
            </Text>
          ) : (
            <Stack gap="lg">
              <StepFigures report={report} liveSteps={liveSteps} />
              <WaitUntilFigures report={report} liveSteps={liveSteps} />
            </Stack>
          )}
        </Tabs.Panel>
        <Tabs.Panel value="engagement" pt="md">
          <Engagement workspaceId={workspaceId} automationId={automationId} report={report} />
        </Tabs.Panel>
        <Tabs.Panel value="links" pt="md">
          {report.links.length === 0 ? (
            <Text size="sm" c="dimmed">
              {t(($) => $.automations.report.noClicks)}
            </Text>
          ) : (
            <LinkClickTable links={report.links} withTitle={false} />
          )}
        </Tabs.Panel>
        <Tabs.Panel value="enrollments" pt="md">
          {enrollments}
        </Tabs.Panel>
        <Tabs.Panel value="live" pt="md">
          {liveVersion}
        </Tabs.Panel>
      </Tabs>
    </Stack>
  )
}

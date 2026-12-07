import { Group, SegmentedControl, SimpleGrid, Stack, Table, Text, Title } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { sumBy } from 'es-toolkit'
import { startTransition, useState } from 'react'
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
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import { StatCard } from '../../components/StatCard.tsx'
import { TableRefresh } from '../../components/TableRefresh.tsx'
import { UnsubscribesLink } from '../../components/UnsubscribesLink.tsx'
import { siteAutomationReportsGetOptions } from '../../generated/site/@tanstack/react-query.gen.ts'
import type {
  AutomationReport,
  AutomationReportPeriod,
  AutomationResults,
  AutomationStep,
  DeferralCauseCount,
} from '../../generated/site/types.gen.ts'
import { zAutomationReportPeriod, zBroadcastChannel } from '../../generated/site/zod.gen.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { formatMessageRevenue } from '../../utils/messageRevenue.ts'
import { SkippedEntriesLink } from './SkippedEntries.tsx'
import { reportedStepLabel } from './stepLabel.ts'

const PERIODS = zAutomationReportPeriod.options

// How many Enrollments wait at a Step now, whatever the cause.
function waitingTotal(waitingByCause: DeferralCauseCount[]): number {
  return sumBy(waitingByCause, ({ count }) => count)
}

// What an Automation's Enrollments did over the period, each figure with the period before it: the
// line under a figure is its value then and the change since.
function ResultsFigures({ results }: { results: AutomationResults }) {
  const { t } = useTranslation()
  const { formatChange, formatDate, formatDuration, locale } = useFormat()
  const { current, previous } = results
  const label = t(($) => $.automations.results.previous, {
    period: t(($) => $.automations.results.periods[results.period]),
  })
  const count = (name: string, now: number, before: number) => (
    <StatCard
      label={name}
      value={now}
      comparison={{ label, value: before, change: formatChange(now, before) }}
    />
  )

  const duration = current.averageDurationSeconds
  const durationBefore = previous.averageDurationSeconds
  const revenue = formatMessageRevenue(current.revenue, locale)
  const revenueBefore = formatMessageRevenue(previous.revenue, locale)

  return (
    <>
      <Text size="sm" c="dimmed">
        {t(($) => $.automations.results.hint, {
          from: formatDate(current.from),
          to: formatDate(current.to),
        })}
      </Text>
      <SimpleGrid cols={{ base: 2, sm: 3 }}>
        {count(
          t(($) => $.automations.results.entered),
          current.entered,
          previous.entered,
        )}
        {count(
          t(($) => $.automations.results.contacts),
          current.contacts,
          previous.contacts,
        )}
        {count(
          t(($) => $.automations.results.completed),
          current.completed,
          previous.completed,
        )}
        {count(
          t(($) => $.automations.results.goalReached),
          current.goalReached,
          previous.goalReached,
        )}
        {count(
          t(($) => $.automations.results.exited),
          current.exited,
          previous.exited,
        )}
        {count(
          t(($) => $.automations.results.failed),
          current.failed,
          previous.failed,
        )}
        {count(
          t(($) => $.automations.results.skippedCycle),
          current.skipped.cycle,
          previous.skipped.cycle,
        )}
        {count(
          t(($) => $.automations.results.skippedActiveEnrollment),
          current.skipped.activeEnrollment,
          previous.skipped.activeEnrollment,
        )}
        {count(
          t(($) => $.automations.results.skippedOnce),
          current.skipped.once,
          previous.skipped.once,
        )}
        {count(
          t(($) => $.automations.results.skippedCooldown),
          current.skipped.cooldown,
          previous.skipped.cooldown,
        )}
        {count(
          t(($) => $.automations.results.skippedNoEnrollmentKey),
          current.skipped.noEnrollmentKey,
          previous.skipped.noEnrollmentKey,
        )}
        {count(
          t(($) => $.automations.results.skippedEnrollmentCeiling),
          current.skipped.enrollmentCeiling,
          previous.skipped.enrollmentCeiling,
        )}
        {count(
          t(($) => $.automations.results.skippedMissed),
          current.skipped.missed,
          previous.skipped.missed,
        )}
        {count(
          t(($) => $.automations.results.skippedSendLocked),
          current.skipped.sendLocked,
          previous.skipped.sendLocked,
        )}
        <StatCard
          label={t(($) => $.automations.results.averageDuration)}
          value={duration === null ? '–' : formatDuration(duration)}
          comparison={{
            label,
            value: durationBefore === null ? '–' : formatDuration(durationBefore),
            change:
              duration === null || durationBefore === null
                ? null
                : formatChange(duration, durationBefore),
          }}
        />
        {revenue !== null && revenueBefore !== null && (
          <>
            {count(
              t(($) => $.automations.results.orders),
              current.revenue.orders,
              previous.revenue.orders,
            )}
            <StatCard
              label={t(($) => $.automations.results.revenue)}
              value={revenue}
              comparison={{
                label,
                value: revenueBefore,
                change: formatChange(current.revenue.amount, previous.revenue.amount),
              }}
            />
            <RevenuePerRecipientCard
              label={t(($) => $.automations.results.perRecipient)}
              figure={current.revenuePerRecipient}
              comparison={{ label, figure: previous.revenuePerRecipient }}
            />
          </>
        )}
      </SimpleGrid>
    </>
  )
}

// What each send Step sent and skipped, by its id over every version, named by its place in the live
// version; and, once more than one version sent, each version's share. A skipped send moves the
// Enrollment on (ADR 0081), so this is where a Step that missed people shows, with why, and where
// Enrollments wait now for a send of theirs to go, with what for (ADR 0178). Renders nothing before
// any send or wait.
function StepFigures({
  report,
  liveSteps,
}: {
  report: AutomationReport
  liveSteps: AutomationStep[]
}) {
  const { t } = useTranslation()
  const { formatNumber } = useFormat()

  if (report.steps.length === 0) {
    return null
  }
  const versions = new Set(report.versionSteps.map((figures) => figures.version))

  return (
    <Stack gap="xs">
      <Title order={5}>{t(($) => $.automations.stepFigures.title)}</Title>
      <Text size="sm" c="dimmed">
        {t(($) => $.automations.stepFigures.hint)}
      </Text>
      <Table.ScrollContainer minWidth={320}>
        <Table>
          <Table.Thead>
            <Table.Tr>
              <Table.Th>{t(($) => $.automations.stepFigures.step)}</Table.Th>
              <Table.Th>{t(($) => $.automations.stepFigures.sent)}</Table.Th>
              <Table.Th>{t(($) => $.automations.stepFigures.skipped)}</Table.Th>
              <Table.Th>{t(($) => $.automations.stepFigures.waiting)}</Table.Th>
              <Table.Th>{t(($) => $.messageRevenue.perRecipient)}</Table.Th>
            </Table.Tr>
          </Table.Thead>
          <Table.Tbody>
            {report.steps.map((figures) => (
              <Table.Tr key={figures.stepId}>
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
      {versions.size > 1 && (
        <Table.ScrollContainer minWidth={320}>
          <Table>
            <Table.Thead>
              <Table.Tr>
                <Table.Th>{t(($) => $.automations.stepFigures.version)}</Table.Th>
                <Table.Th>{t(($) => $.automations.stepFigures.step)}</Table.Th>
                <Table.Th>{t(($) => $.automations.stepFigures.sent)}</Table.Th>
                <Table.Th>{t(($) => $.automations.stepFigures.skipped)}</Table.Th>
                <Table.Th>{t(($) => $.automations.stepFigures.waiting)}</Table.Th>
                <Table.Th>{t(($) => $.messageRevenue.perRecipient)}</Table.Th>
              </Table.Tr>
            </Table.Thead>
            <Table.Tbody>
              {report.versionSteps.map((figures) => (
                <Table.Tr key={`${figures.version}:${figures.stepId}`}>
                  <Table.Td>{figures.version}</Table.Td>
                  <Table.Td>{reportedStepLabel(t, liveSteps, figures.stepId)}</Table.Td>
                  <Table.Td>{formatNumber(figures.sent)}</Table.Td>
                  <Table.Td>{formatNumber(figures.skipped)}</Table.Td>
                  <Table.Td>{formatNumber(waitingTotal(figures.waitingByCause))}</Table.Td>
                  <Table.Td>
                    <RevenuePerRecipientFigure figure={figures.revenuePerRecipient} />
                  </Table.Td>
                </Table.Tr>
              ))}
            </Table.Tbody>
          </Table>
        </Table.ScrollContainer>
      )}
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
        <Table>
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

// How the messages of an Automation were engaged with over its whole history.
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
      <Title order={5}>{t(($) => $.automations.engagementTitle)}</Title>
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
      <LinkClickTable links={report.links} />
    </Stack>
  )
}

/**
 * The results of an Automation over the period picked, what its send Steps sent, named by the live
 * version's Steps (liveSteps), and the engagement of its emails. The report on screen stays while
 * the one of another period loads; until one is picked, the request names none and the contract's
 * default is the one the answer reports.
 */
export function AutomationReport({
  workspaceId,
  automationId,
  liveSteps,
}: {
  workspaceId: string
  automationId: string
  liveSteps: AutomationStep[]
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
      <ReportFigures
        workspaceId={workspaceId}
        automationId={automationId}
        liveSteps={liveSteps}
        options={reportOptions}
        picked={picked}
        // A transition, so the report of the period on screen stays while the next one loads.
        onPick={(period) => startTransition(() => setPicked(period))}
      />
    </QueryBoundary>
  )
}

// The report of the period picked, under its period control.
function ReportFigures({
  workspaceId,
  automationId,
  liveSteps,
  options,
  picked,
  onPick,
}: {
  workspaceId: string
  automationId: string
  liveSteps: AutomationStep[]
  options: ReturnType<typeof siteAutomationReportsGetOptions>
  picked: AutomationReportPeriod | undefined
  onPick: (period: AutomationReportPeriod | undefined) => void
}) {
  const { t } = useTranslation()
  const reportQuery = useSuspenseQuery(options)
  const report = reportQuery.data

  return (
    <Stack gap="lg">
      <Stack>
        <Group justify="space-between" wrap="wrap">
          <Title order={5}>{t(($) => $.automations.results.title)}</Title>
          <Group gap="xs">
            <SkippedEntriesLink workspaceId={workspaceId} automationId={automationId} />
            <SegmentedControl
              size="xs"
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
        <ResultsFigures results={report.results} />
      </Stack>
      <WaitUntilFigures report={report} liveSteps={liveSteps} />
      <StepFigures report={report} liveSteps={liveSteps} />
      <Engagement workspaceId={workspaceId} automationId={automationId} report={report} />
    </Stack>
  )
}

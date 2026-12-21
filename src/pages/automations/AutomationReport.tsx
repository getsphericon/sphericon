import { Group, SegmentedControl, SimpleGrid, Stack, Table, Tabs, Text, Title } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { sumBy } from 'es-toolkit'
import type { TFunction } from 'i18next'
import { startTransition, useState } from 'react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { ApiErrorAlert } from '../../components/ApiErrorAlert.tsx'
import { LinkClickTable } from '../../components/LinkClickTable.tsx'
import { MachineOpensLine } from '../../components/openFigure/MachineOpensLine.tsx'
import { OpenFigure } from '../../components/openFigure/OpenFigure.tsx'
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
import { AutomationReportPeriod as zAutomationReportPeriod } from '../../generated/site-orval/forms.ts'
import type {
  AutomationChannelFigures,
  AutomationReport,
  AutomationReportPeriod,
  AutomationStep,
  DeferralCauseCount,
  OpenCount,
} from '../../generated/site-orval/models.ts'
import { getSiteAutomationReportsGetSuspenseQueryOptions } from '../../generated/site-orval/site-automations/site-automations.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { formatMessageRevenue } from '../../utils/messageRevenue.ts'
import { isOneOf } from '../../utils/oneOf.ts'
import { effectSteps, skippedReasons } from './effectFigures.ts'
import { ResultsCards, ResultsTable } from './ResultsFigures.tsx'
import { SplitComparisons } from './SplitComparisons.tsx'
import { useReportedStepLabel } from './stepLabel.ts'

const PERIODS = zAutomationReportPeriod.options
const stepFiguresViews = ['step', 'version'] as const
type StepFiguresView = (typeof stepFiguresViews)[number]

// How many Enrollments wait at a Step now, whatever the cause.
function waitingTotal(waitingByCause: DeferralCauseCount[]): number {
  return sumBy(waitingByCause, ({ count }) => count)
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
  const stepLabel = useReportedStepLabel(liveSteps)
  const [view, setView] = useState<StepFiguresView>('step')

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
            onChange={(next) => {
              if (isOneOf(stepFiguresViews, next)) {
                setView(next)
              }
            }}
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
              <Table.Th>{t(($) => $.automations.stepFigures.unconfirmed)}</Table.Th>
              <Table.Th>{t(($) => $.automations.stepFigures.skipped)}</Table.Th>
              <Table.Th>{t(($) => $.automations.stepFigures.waiting)}</Table.Th>
              <Table.Th>{t(($) => $.messageRevenue.perRecipient)}</Table.Th>
              <Table.Th>{t(($) => $.automations.stepFigures.engagement)}</Table.Th>
            </Table.Tr>
          </Table.Thead>
          <Table.Tbody>
            {rows.map((figures) => (
              <Table.Tr
                key={`${figures.version ?? ''}:${figures.stepId}:${figures.figures.channel}`}
              >
                {figures.version !== null && <Table.Td>{figures.version}</Table.Td>}
                <Table.Td>
                  {stepLabel(figures.stepId, figures.figures.channel)}
                  <Text size="sm">{t(($) => $.broadcasts.channels[figures.figures.channel])}</Text>
                </Table.Td>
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
                <Table.Td>{formatNumber(figures.unconfirmed)}</Table.Td>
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
                <Table.Td>
                  <StepEngagement figures={figures.figures} />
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
  const stepLabel = useReportedStepLabel(liveSteps)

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
                <Table.Td>{stepLabel(figures.stepId)}</Table.Td>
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

// What each Step that sends nothing did in the period and skipped, by reason: a Set field, a Notify,
// an Enroll and a Record opt-out, named by its place in the live version. A skipped Step moves the
// Enrollment on, so this is where one that missed people shows, with why. Renders nothing while
// none of them ran.
function EffectFigures({
  report,
  liveSteps,
}: {
  report: AutomationReport
  liveSteps: AutomationStep[]
}) {
  const { t } = useTranslation()
  const { formatNumber } = useFormat()
  const stepLabel = useReportedStepLabel(liveSteps)
  const steps = effectSteps(report)

  if (steps.length === 0) {
    return null
  }

  return (
    <Stack gap="xs">
      <Title order={5}>{t(($) => $.automations.effectFigures.title)}</Title>
      <Text size="sm" c="dimmed">
        {t(($) => $.automations.effectFigures.hint)}
      </Text>
      <Table.ScrollContainer minWidth={320}>
        <Table withTableBorder>
          <Table.Thead>
            <Table.Tr>
              <Table.Th>{t(($) => $.automations.effectFigures.step)}</Table.Th>
              <Table.Th>{t(($) => $.automations.effectFigures.done)}</Table.Th>
              <Table.Th>{t(($) => $.automations.effectFigures.skipped)}</Table.Th>
            </Table.Tr>
          </Table.Thead>
          <Table.Tbody>
            {steps.map((step) => (
              <Table.Tr key={step.stepId}>
                <Table.Td>{stepLabel(step.stepId)}</Table.Td>
                <Table.Td>{formatNumber(step.done)}</Table.Td>
                <Table.Td>
                  {formatNumber(step.skippedTotal)}
                  {skippedReasons(t, step)
                    .filter(({ count }) => count > 0)
                    .map(({ label, count }) => (
                      <Text key={label} size="xs" c="dimmed">
                        {label}: {formatNumber(count)}
                      </Text>
                    ))}
                </Table.Td>
              </Table.Tr>
            ))}
          </Table.Tbody>
        </Table>
      </Table.ScrollContainer>
    </Stack>
  )
}

interface EngagementMetrics {
  counts: { label: string; value: number }[]
  opens?: { human: OpenCount; machine: OpenCount }
}

function engagementMetrics(t: TFunction, figures: AutomationChannelFigures): EngagementMetrics {
  switch (figures.channel) {
    case 'email':
      return {
        counts: [
          { label: t(($) => $.automations.delivered), value: figures.delivered },
          { label: t(($) => $.automations.bounced), value: figures.bounced },
          { label: t(($) => $.automations.complained), value: figures.complained },
          { label: t(($) => $.automations.captured), value: figures.captured },
        ],
        opens: { human: figures.opens, machine: figures.machineOpens },
      }
    case 'sms':
      return {
        counts: [
          { label: t(($) => $.automations.delivered), value: figures.delivered },
          { label: t(($) => $.analytics.sms.undelivered), value: figures.undelivered },
        ],
      }
    case 'telegram':
      return { counts: [] }
  }
  throw new Error('Unexpected channel figures', { cause: figures satisfies never })
}

function StepEngagement({ figures }: { figures: AutomationChannelFigures }) {
  const { t } = useTranslation()
  const { formatNumber } = useFormat()
  const { counts, opens } = engagementMetrics(t, figures)
  return (
    <Stack gap={2}>
      {counts.map(({ label, value }) => (
        <Text key={label} size="sm">
          {label} {formatNumber(value)}
        </Text>
      ))}
      {opens !== undefined && (
        <>
          <Text size="sm">
            {t(($) => $.automations.opens)} <OpenFigure figure={opens.human} compact />
          </Text>
          <Text size="sm">
            {t(($) => $.openFigure.machineOpens)} <OpenFigure figure={opens.machine} compact />
          </Text>
        </>
      )}
      <Text size="sm">
        {t(($) => $.automations.clicks)} {formatNumber(figures.clicks)}
      </Text>
      <Text size="sm">
        {t(($) => $.automations.unsubscribed)} {formatNumber(figures.unsubscribed)}
      </Text>
    </Stack>
  )
}

function ChannelEngagement({
  workspaceId,
  automationId,
  figures,
}: {
  workspaceId: string
  automationId: string
  figures: AutomationChannelFigures
}) {
  const { t } = useTranslation()
  const { formatNumber } = useFormat()
  const channel = figures.channel
  const { counts, opens } = engagementMetrics(t, figures)
  const channelLabel = t(($) => $.broadcasts.channels[channel])
  return (
    <Stack gap="xs" component="section" aria-label={channelLabel}>
      <Title order={5}>{channelLabel}</Title>
      <SimpleGrid cols={{ base: 2, sm: 3 }}>
        {opens !== undefined && (
          <StatCard label={t(($) => $.automations.opens)} value={opens.human}>
            <MachineOpensLine figure={opens.machine} />
          </StatCard>
        )}
        {counts.map(({ label, value }) => (
          <StatCard key={label} label={label} value={value} />
        ))}
        <StatCard label={t(($) => $.automations.clicks)} value={figures.clicks} />
        <StatCard label={t(($) => $.automations.unsubscribed)} value={figures.unsubscribed}>
          {figures.unsubscribed > 0 && (
            <Text size="xs">
              <UnsubscribesLink workspaceId={workspaceId} channel={channel} send={{ automationId }}>
                {t(($) => $.automations.unsubscribedOn, {
                  channel: channelLabel,
                  n: formatNumber(figures.unsubscribed),
                })}
              </UnsubscribesLink>
            </Text>
          )}
        </StatCard>
      </SimpleGrid>
    </Stack>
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
    <Stack gap="lg">
      {report.channels.length === 0 ? (
        <Text size="sm" c="dimmed">
          {t(($) => $.automations.report.noSends)}
        </Text>
      ) : (
        <Text size="sm" c="dimmed">
          {t(($) => $.automations.engagementHint)}
        </Text>
      )}
      {report.channels.map((figures) => (
        <ChannelEngagement
          key={figures.channel}
          workspaceId={workspaceId}
          automationId={automationId}
          figures={figures}
        />
      ))}
      {revenue !== null && (
        <SimpleGrid cols={{ base: 2, sm: 3 }}>
          <StatCard label={t(($) => $.messageRevenue.orders)} value={report.revenue.orders} />
          <StatCard label={t(($) => $.messageRevenue.revenue)} value={revenue} />
          <RevenuePerRecipientCard figure={report.revenuePerRecipient} />
        </SimpleGrid>
      )}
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
  liveNumber,
  enrollments,
  liveVersion,
}: {
  workspaceId: string
  automationId: string
  liveSteps: AutomationStep[]
  hasGoal: boolean
  liveNumber: number | undefined
  enrollments: ReactNode
  liveVersion: ReactNode
}) {
  const { t } = useTranslation()
  const [picked, setPicked] = useState<AutomationReportPeriod>()
  const reportOptions = getSiteAutomationReportsGetSuspenseQueryOptions(
    workspaceId,
    automationId,
    {
      path: { workspaceId, automationId },
      ...(picked === undefined ? {} : { query: { period: picked } }),
    }.query,
  )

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
        liveNumber={liveNumber}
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
  liveNumber,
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
  liveNumber: number | undefined
  options: ReturnType<typeof getSiteAutomationReportsGetSuspenseQueryOptions<AutomationReport>>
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
      <ResultsCards
        workspaceId={workspaceId}
        automationId={automationId}
        report={report}
        hasGoal={hasGoal}
      />
      <Tabs defaultValue="figures">
        <Tabs.List>
          <Tabs.Tab value="figures">{t(($) => $.automations.report.allFigures)}</Tabs.Tab>
          <Tabs.Tab value="steps">{t(($) => $.automations.stepsLabel)}</Tabs.Tab>
          <Tabs.Tab value="splits">{t(($) => $.automations.report.tabs.splits)}</Tabs.Tab>
          <Tabs.Tab value="engagement">{t(($) => $.automations.report.tabs.engagement)}</Tabs.Tab>
          <Tabs.Tab value="links">{t(($) => $.linkClicks.title)}</Tabs.Tab>
          <Tabs.Tab value="enrollments">{t(($) => $.automations.enrollmentsTitle)}</Tabs.Tab>
          <Tabs.Tab value="live">{t(($) => $.automations.report.tabs.liveVersion)}</Tabs.Tab>
        </Tabs.List>
        <Tabs.Panel value="figures" pt="md">
          <ResultsTable
            workspaceId={workspaceId}
            automationId={automationId}
            report={report}
            hasGoal={hasGoal}
          />
        </Tabs.Panel>
        <Tabs.Panel value="steps" pt="md">
          {report.steps.length === 0 &&
          report.waitUntilSteps.length === 0 &&
          effectSteps(report).length === 0 ? (
            <Text size="sm" c="dimmed">
              {t(($) => $.automations.report.noSends)}
            </Text>
          ) : (
            <Stack gap="lg">
              <StepFigures report={report} liveSteps={liveSteps} />
              <WaitUntilFigures report={report} liveSteps={liveSteps} />
              <EffectFigures report={report} liveSteps={liveSteps} />
            </Stack>
          )}
        </Tabs.Panel>
        <Tabs.Panel value="splits" pt="md">
          <SplitComparisons
            workspaceId={workspaceId}
            automationId={automationId}
            report={report}
            liveNumber={liveNumber}
          />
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

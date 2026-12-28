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
import { CountLines, OutcomeLines } from '../../components/OutcomeCounts.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { ReportPeriodInput } from '../../components/ReportPeriodInput.tsx'
import { AddResultInvitation } from '../../components/results/AddResultInvitation.tsx'
import { ResultCreditNote } from '../../components/results/ResultCreditNote.tsx'
import { ResultPicker } from '../../components/results/ResultPicker.tsx'
import { whileCounting } from '../../components/results/whileCounting.ts'
import {
  RevenuePerRecipientCard,
  RevenuePerRecipientFigure,
} from '../../components/RevenuePerRecipientFigure.tsx'
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import { StatCard } from '../../components/StatCard.tsx'
import { TableRefresh } from '../../components/TableRefresh.tsx'
import { UnsubscribesLink } from '../../components/UnsubscribesLink.tsx'
import type {
  AutomationChannelFigures,
  AutomationReport,
  AutomationStep,
  AutomationWorkspaceResult,
  DeferralCauseCount,
  OpenCount,
} from '../../generated/site-orval/models.ts'
import { getSiteAutomationReportsGetSuspenseQueryOptions } from '../../generated/site-orval/site-automations/site-automations.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { daysBetween } from '../../utils/datetime.ts'
import { formatMessageRevenue } from '../../utils/messageRevenue.ts'
import { isOneOf } from '../../utils/oneOf.ts'
import { pickedResult } from '../../utils/pickedResult.ts'
import { DEFAULT_AUTOMATION_PERIOD } from '../../utils/reportPeriod.ts'
import type { ReportPeriod } from '../../utils/reportPeriod.ts'
import { shareOf } from '../../utils/shareOf.ts'
import { effectSteps, skippedReasons } from './effectFigures.ts'
import { StepResult } from './resultAfterClick.tsx'
import { ResultsCards, ResultsTable } from './ResultsFigures.tsx'
import { SplitComparisons } from './SplitComparisons.tsx'
import { useReportedStepLabel } from './stepLabel.ts'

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
  picked,
}: {
  report: AutomationReport
  liveSteps: AutomationStep[]
  picked: AutomationWorkspaceResult | undefined
}) {
  const { t } = useTranslation()
  const { formatNumber } = useFormat()
  const stepLabel = useReportedStepLabel(liveSteps)
  const [view, setView] = useState<StepFiguresView>('step')

  if (report.steps.length === 0) {
    return null
  }
  const byVersion = new Set(report.versionSteps.map((figures) => figures.version)).size > 1
  const showVersions = byVersion && view === 'version'
  const rows = showVersions
    ? report.versionSteps
    : report.steps.map((figures) => ({ ...figures, version: null }))

  return (
    <Stack gap="xs">
      <Group justify="space-between" wrap="nowrap" align="flex-start">
        <Stack gap={4}>
          <Title order={2}>{t(($) => $.automations.stepFigures.title)}</Title>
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
              {showVersions && <Table.Th>{t(($) => $.automations.stepFigures.version)}</Table.Th>}
              <Table.Th>{t(($) => $.automations.stepFigures.step)}</Table.Th>
              <Table.Th>{t(($) => $.automations.stepFigures.sent)}</Table.Th>
              {picked && (
                <>
                  <Table.Th>{t(($) => $.automations.report.result.clicked)}</Table.Th>
                  <Table.Th>
                    {t(($) => $.automations.report.result.afterClick, { name: picked.name })}
                  </Table.Th>
                </>
              )}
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
                {picked && (
                  <>
                    <Table.Td>
                      <StepClicked
                        clicked={figures.clicked}
                        tracked={figures.revenuePerRecipient.trackedMessages}
                      />
                    </Table.Td>
                    <Table.Td>
                      <StepResult
                        figure={figures.workspaceResults.find(
                          ({ resultId }) => resultId === picked.resultId,
                        )}
                      />
                    </Table.Td>
                  </>
                )}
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

// The Step's tracked messages a person clicked, and their share: what a Result's share is read
// beside.
function StepClicked({ clicked, tracked }: { clicked: number; tracked: number }) {
  const { t } = useTranslation()
  const { formatNumber, formatRate } = useFormat()
  return (
    <>
      {formatNumber(clicked)}
      <Text size="xs" c="dimmed">
        {t(($) => $.automations.report.result.share, {
          share: formatRate(shareOf(clicked, tracked)),
        })}
      </Text>
    </>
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
      <Title order={2}>{t(($) => $.automations.waitUntilFigures.title)}</Title>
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
      <Title order={2}>{t(($) => $.automations.effectFigures.title)}</Title>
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
                  <CountLines counts={skippedReasons(t, step)} />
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
    case 'whatsapp':
      return {
        counts: [
          { label: t(($) => $.automations.delivered), value: figures.delivered },
          { label: t(($) => $.analytics.whatsapp.read), value: figures.read },
          { label: t(($) => $.analytics.whatsapp.undelivered), value: figures.undelivered },
        ],
      }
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
  picked,
}: {
  workspaceId: string
  automationId: string
  figures: AutomationChannelFigures
  picked: AutomationWorkspaceResult | undefined
}) {
  const { t } = useTranslation()
  const { formatNumber, formatRate } = useFormat()
  const channel = figures.channel
  const { counts, opens } = engagementMetrics(t, figures)
  const channelLabel = t(($) => $.broadcasts.channels[channel])
  const result = picked?.channels.find((of) => of.channel === channel)
  return (
    <Stack gap="xs" component="section" aria-label={channelLabel}>
      <Title order={2}>{channelLabel}</Title>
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
        {picked && result && (
          <StatCard
            label={t(($) => $.automations.report.result.afterClick, { name: picked.name })}
            value={result.count}
          >
            <Text size="xs" c="dimmed">
              {t(($) => $.automations.report.result.share, { share: formatRate(result.rate) })}
            </Text>
          </StatCard>
        )}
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
  picked,
}: {
  workspaceId: string
  automationId: string
  report: AutomationReport
  picked: AutomationWorkspaceResult | undefined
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
          picked={picked}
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
 * live version's (`liveSteps`). The report on screen stays while the one of another period loads.
 */
export function AutomationReport({
  workspaceId,
  automationId,
  liveSteps,
  hasGoal,
  chosenResult,
  onPickResult,
  liveNumber,
  enrollments,
  liveVersion,
}: {
  workspaceId: string
  automationId: string
  liveSteps: AutomationStep[]
  hasGoal: boolean
  chosenResult: string | undefined
  onPickResult: (id: string) => void
  liveNumber: number | undefined
  enrollments: ReactNode
  liveVersion: ReactNode
}) {
  const { t } = useTranslation()
  const [period, setPeriod] = useState(DEFAULT_AUTOMATION_PERIOD)
  // A transition, so the report of the period on screen stays while the next one loads.
  const pick = (next: ReportPeriod) => startTransition(() => setPeriod(next))
  return (
    <QueryBoundary
      resetKeys={[period]}
      fallback={<BlockSkeleton />}
      errorTitle={t(($) => $.automations.results.loadError)}
      errorControl={
        <ReportPeriodInput workspaceId={workspaceId} size="sm" value={period} onChange={pick} />
      }
    >
      <ReportView
        workspaceId={workspaceId}
        automationId={automationId}
        liveSteps={liveSteps}
        hasGoal={hasGoal}
        chosenResult={chosenResult}
        onPickResult={onPickResult}
        liveNumber={liveNumber}
        period={period}
        onPick={pick}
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
  chosenResult,
  onPickResult,
  liveNumber,
  period,
  onPick,
  enrollments,
  liveVersion,
}: {
  workspaceId: string
  automationId: string
  liveSteps: AutomationStep[]
  hasGoal: boolean
  chosenResult: string | undefined
  onPickResult: (id: string) => void
  liveNumber: number | undefined
  period: ReportPeriod
  onPick: (next: ReportPeriod) => void
  enrollments: ReactNode
  liveVersion: ReactNode
}) {
  const { t } = useTranslation()
  const { formatDate } = useFormat()
  const options = getSiteAutomationReportsGetSuspenseQueryOptions(workspaceId, automationId, period)
  const reportQuery = useSuspenseQuery({
    ...options,
    refetchInterval: (query) => whileCounting(query.state.data?.workspaceResults),
  })
  const report = reportQuery.data
  const { current } = report.results
  const results = report.workspaceResults.map((result) => ({ ...result, id: result.resultId }))
  const picked = pickedResult(results, chosenResult, report.goalResultId ?? undefined)

  return (
    <Stack>
      <Group justify="space-between" wrap="wrap">
        <Text size="sm" c="dimmed">
          {t(($) => $.automations.report.range, {
            from: formatDate(current.from),
            to: formatDate(current.to),
            count: daysBetween(current.from, current.to),
          })}
        </Text>
        <Group gap="xs" wrap="nowrap">
          {/* The size of the header's controls, so the two rows line up. */}
          <ReportPeriodInput workspaceId={workspaceId} size="sm" value={period} onChange={onPick} />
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
      {picked && <ResultPicker results={results} value={picked.id} onChange={onPickResult} />}
      <ResultsCards
        workspaceId={workspaceId}
        automationId={automationId}
        report={report}
        hasGoal={hasGoal}
        picked={picked}
      />
      {picked ? <ResultCreditNote /> : <AddResultInvitation workspaceId={workspaceId} />}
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
            picked={picked}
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
              <StepFigures report={report} liveSteps={liveSteps} picked={picked} />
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
            resultId={picked?.id}
          />
        </Tabs.Panel>
        <Tabs.Panel value="engagement" pt="md">
          <Engagement
            workspaceId={workspaceId}
            automationId={automationId}
            report={report}
            picked={picked}
          />
        </Tabs.Panel>
        <Tabs.Panel value="links" pt="md">
          {report.links.length === 0 ? (
            <Text size="sm" c="dimmed">
              {t(($) => $.automations.report.noClicks)}
            </Text>
          ) : (
            <LinkClickTable links={report.links} />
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

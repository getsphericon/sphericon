import { SimpleGrid, Text } from '@mantine/core'
import { sumBy } from 'es-toolkit'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { FigureTable } from '../../components/figures/FigureTable.tsx'
import type { FigureRow } from '../../components/figures/FigureTable.tsx'
import { HeadlineCard } from '../../components/figures/HeadlineCard.tsx'
import { RevenuePerRecipientFigure } from '../../components/RevenuePerRecipientFigure.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import type { AutomationPeriodResults, AutomationReport } from '../../generated/site/types.gen.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { Route as skippedEntriesRoute } from '../../routes/workspaces/$workspaceId/automations/$automationId/skipped-entries.tsx'
import { formatMessageRevenue } from '../../utils/messageRevenue.ts'
import { shareOf } from '../../utils/shareOf.ts'

// The enrollments that ended in a period, whatever their outcome: what an outcome's share is over.
// Those that entered in it are another cohort (an enrollment counts as entered on the day it began
// and under its outcome on the day it ended), so a share of them would mix the two.
function endedIn(results: AutomationPeriodResults): number {
  return results.completed + results.goalReached + results.exited + results.failed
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

interface ResultsProps {
  workspaceId: string
  automationId: string
  report: AutomationReport
  hasGoal: boolean
}

// What the cards and the table of a period's results both read: the enrollments that ended, the
// refused entries, the revenue, and whether Goal reached is shown. An outcome's share is over the
// enrollments that ended in the period, and the change of a share is in percentage points.
function useResults({ workspaceId, automationId, report, hasGoal }: ResultsProps) {
  const { formatPointChange, locale } = useFormat()
  const { t } = useTranslation()
  const refusedReasons = useRefusedReasons()
  const { current, previous } = report.results
  const ended = endedIn(current)
  const endedBefore = endedIn(previous)
  const refusedNow = refusedReasons(current.skipped)
  const refusedBefore = refusedReasons(previous.skipped)
  return {
    current,
    previous,
    ended,
    endedBefore,
    refusedNow,
    refusedBefore,
    refused: sumBy(refusedNow, ({ count }) => count),
    refusedEarlier: sumBy(refusedBefore, ({ count }) => count),
    revenue: formatMessageRevenue(current.revenue, locale),
    revenueBefore: formatMessageRevenue(previous.revenue, locale),
    skippedLink: { to: skippedEntriesRoute.to, params: { workspaceId, automationId } },
    // Goal reached is shown while the live version names a goal, or while either period counts one.
    showGoal: hasGoal || current.goalReached > 0 || previous.goalReached > 0,
    pointChange: (now: number, before: number) => {
      const rate = shareOf(now, ended)
      const rateBefore = shareOf(before, endedBefore)
      return rate === null || rateBefore === null
        ? null
        : t(($) => $.automations.report.pointChange, {
            change: formatPointChange(rate, rateBefore),
          })
    },
  }
}

function of(text: ReactNode) {
  return (
    <Text component="div" size="sm" c="dimmed">
      {text}
    </Text>
  )
}

// The key figures of the period against the period before as cards, above the tabs.
export function ResultsCards(props: ResultsProps) {
  const { t } = useTranslation()
  const { formatChange, formatNumber, formatRate } = useFormat()
  const { current, previous, ended, refused, revenue, skippedLink, showGoal, pointChange } =
    useResults(props)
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

  return (
    <SimpleGrid cols={{ base: 2, md: revenue === null ? 3 : 4 }}>
      <HeadlineCard
        label={t(($) => $.automations.results.entered)}
        value={formatNumber(current.entered)}
        change={formatChange(current.entered, previous.entered)}
      >
        {of(
          <>
            {t(($) => $.automations.report.enrolledContacts, { count: current.contacts })}
            {' · '}
            <AnchorLink {...skippedLink} size="sm">
              {t(($) => $.automations.report.refusedCount, { count: refused })}
            </AnchorLink>
          </>,
        )}
      </HeadlineCard>
      <HeadlineCard
        label={settled.label}
        value={formatRate(shareOf(settled.now, ended))}
        change={pointChange(settled.now, settled.before)}
      >
        {of(t(($) => $.automations.report.ofEnded, { part: settled.now, whole: ended }))}
      </HeadlineCard>
      <HeadlineCard
        label={t(($) => $.automations.report.exitedOrFailed)}
        value={formatRate(shareOf(exitedOrFailed, ended))}
        change={pointChange(exitedOrFailed, exitedOrFailedBefore)}
        adverse
      >
        {of(t(($) => $.automations.report.ofEnded, { part: exitedOrFailed, whole: ended }))}
      </HeadlineCard>
      {revenue === null ? null : (
        <HeadlineCard
          label={t(($) => $.automations.results.revenue)}
          value={revenue}
          change={formatChange(current.revenue.amount, previous.revenue.amount)}
        >
          {of(t(($) => $.automations.report.orders, { count: current.revenue.orders }))}
        </HeadlineCard>
      )}
    </SimpleGrid>
  )
}

// Every figure of the period in one table grouped by stage, as the Broadcast report's: a row's
// count, its share and what the share is over, and the period before with the change since.
export function ResultsTable(props: ResultsProps) {
  const { t } = useTranslation()
  const { formatChange, formatDuration, formatNumber, formatRate } = useFormat()
  const {
    current,
    previous,
    ended,
    endedBefore,
    refusedNow,
    refusedBefore,
    refused,
    refusedEarlier,
    revenue,
    revenueBefore,
    skippedLink,
    showGoal,
  } = useResults(props)

  const outcome = (label: string, [now, before]: [number, number], adverse = false): FigureRow => ({
    label,
    count: formatNumber(now),
    rate: shareOf(now, ended),
    base: t(($) => $.automations.report.base.ended),
    adverse,
    previous: `${formatNumber(before)} · ${formatRate(shareOf(before, endedBefore))}`,
    change: formatChange(now, before),
  })
  const count = (label: string, now: number, before: number): FigureRow => ({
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
      ] satisfies FigureRow[],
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
      ] satisfies FigureRow[],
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
            ] satisfies FigureRow[],
          },
        ]),
  ]

  return (
    <FigureTable
      groups={groups}
      previousLabel={t(($) => $.automations.results.previous, {
        period: t(($) => $.automations.results.periods[props.report.results.period]),
      })}
    />
  )
}

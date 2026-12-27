import { Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { HeadlineCard } from '../../components/figures/HeadlineCard.tsx'
import { StillCounting } from '../../components/results/StillCounting.tsx'
import type {
  AutomationWorkspaceResult,
  WorkspaceResultNamedFigure,
} from '../../generated/site-orval/models.ts'
import { useFormat } from '../../hooks/useFormat.ts'

// The picked Result's figures of an Automation's report (ADR 0404). Each covers the Automation's
// whole history, so that its Steps and Channels add up to the main figure, whatever the period the
// report's other key figures are read over.

// The main figure: the Results after a click of any message of the Automation, and how many of them
// came after the Enrollment that sent the clicked message ended.
export function ResultCard({ result }: { result: AutomationWorkspaceResult }) {
  const { t } = useTranslation()
  const { formatNumber, formatRate } = useFormat()
  return (
    <HeadlineCard
      label={t(($) => $.automations.report.result.afterClick, { name: result.name })}
      value={formatNumber(result.count)}
    >
      <Text size="sm" c="dimmed">
        {t(($) => $.automations.report.result.afterEnd, { part: result.afterEnd })}
      </Text>
      <Text size="sm" c="dimmed">
        {t(($) => $.automations.report.result.share, { share: formatRate(result.rate) })}
      </Text>
      <Text size="xs" c="dimmed">
        {t(($) => $.automations.report.result.wholeHistory)}
      </Text>
      <StillCounting counting={result.counting} />
    </HeadlineCard>
  )
}

// A Step's figure of the Result: its count, and the share of the Step's tracked messages with one.
export function StepResult({ figure }: { figure: WorkspaceResultNamedFigure | undefined }) {
  const { t } = useTranslation()
  const { formatNumber, formatRate } = useFormat()
  if (!figure) {
    return null
  }
  return (
    <>
      {formatNumber(figure.count)}
      <Text size="xs" c="dimmed">
        {t(($) => $.automations.report.result.share, { share: formatRate(figure.rate) })}
      </Text>
      <StillCounting counting={figure.counting} />
    </>
  )
}

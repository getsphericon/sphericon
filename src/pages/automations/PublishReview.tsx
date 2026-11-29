import { Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { LintWarnings } from '../../components/LintWarnings.tsx'
import { PublishConfirmation } from '../../components/PublishConfirmation.tsx'
import { ReviewBlock } from '../../components/ReviewBlock.tsx'
import { siteAutomationsReviewOptions } from '../../generated/site/@tanstack/react-query.gen.ts'
import type { AutomationStepWarnings } from '../../generated/site/types.gen.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { allSteps } from './definition.ts'
import type { Flow } from './definition.ts'
import { useStepInfo } from './stepKinds.ts'
import { namedStepWarnings } from './stepWarnings.ts'

// PublishReview is what an Automation's Publish confirms: the review of its draft, and the
// warnings of the email steps it arms, each step's under its name, when there are any.
export function PublishReview({
  automationId,
  checks,
  onCancel,
  onConfirm,
}: {
  automationId: string
  checks?: { flow: Flow; warnings: AutomationStepWarnings[] }
  onCancel: () => void
  onConfirm: () => void
}) {
  const { t } = useTranslation()
  return (
    <PublishConfirmation
      consequence={t(($) => $.automations.publishReview.consequence)}
      review={<Review automationId={automationId} />}
      onCancel={onCancel}
      onConfirm={onConfirm}
    >
      {checks !== undefined && checks.warnings.length > 0 && (
        <ContentChecks flow={checks.flow} warnings={checks.warnings} />
      )}
    </PublishConfirmation>
  )
}

// The review of the stored draft, read each time the confirmation opens: gcTime 0 drops it once
// the confirmation closes, so the next Publish never shows an earlier one.
function Review({ automationId }: { automationId: string }) {
  const { workspaceId } = workspaceRoute.useParams()
  const { data } = useSuspenseQuery({
    ...siteAutomationsReviewOptions({ path: { workspaceId, id: automationId } }),
    gcTime: 0,
  })
  return <ReviewBlock authors={data.authors} hosts={data.hosts} />
}

function ContentChecks({ flow, warnings }: { flow: Flow; warnings: AutomationStepWarnings[] }) {
  const { t } = useTranslation()
  const info = useStepInfo()
  const named = namedStepWarnings(allSteps(flow.path), warnings, {
    kind: (step) => info(step).label,
    fallback: t(($) => $.automations.stepEmail),
  })
  return (
    <>
      <Text size="sm">{t(($) => $.automations.publishReview.description)}</Text>
      {named.map((entry) => (
        <LintWarnings key={entry.stepId} title={entry.label} warnings={entry.warnings} />
      ))}
    </>
  )
}

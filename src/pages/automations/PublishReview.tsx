import { Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { LintWarnings } from '../../components/LintWarnings.tsx'
import { ReviewBlock } from '../../components/ReviewBlock.tsx'
import { ReviewConfirmation } from '../../components/ReviewConfirmation.tsx'
import type {
  AutomationStepWarnings,
  SiteAutomationDraftReview,
} from '../../generated/site-orval/models.ts'
import { getSiteAutomationsGetSuspenseQueryOptions } from '../../generated/site-orval/site-automations/site-automations.ts'
import { useSiteTopicsGet } from '../../generated/site-orval/site-topics/site-topics.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import {
  offersPublication,
  publicationLabel,
  publicationUnavailable,
} from '../../utils/publicationDecision.ts'
import { allSteps } from './definition.ts'
import type { FlowStep } from './definition.ts'
import { useStepInfo } from './stepKinds.ts'
import { namedStepWarnings } from './stepWarnings.ts'
import { StructuralWarnings } from './StructuralWarnings.tsx'
import { editedFlow } from './submission.ts'

// PublishReview is what an Automation's Publish confirms: the review of its draft, and the
// warnings of the email steps it arms, each step's under its name, when there are any.
export function PublishReview({
  automationId,
  snapshot,
  onCancel,
  onConfirm,
}: {
  automationId: string
  snapshot: SiteAutomationDraftReview
  onCancel: () => void
  onConfirm: () => void
}) {
  const { t } = useTranslation()
  const decision = snapshot.publicationDecision
  return (
    <ReviewConfirmation
      consequence={
        publicationUnavailable(t, decision) ??
        (decision === 'resume'
          ? t(($) => $.automations.publishReview.resumeConsequence)
          : t(($) => $.automations.publishReview.consequence))
      }
      review={<Review automationId={automationId} data={snapshot} />}
      confirmLabel={publicationLabel(t, decision)}
      confirmDisabled={!offersPublication(decision)}
      onCancel={onCancel}
      onConfirm={onConfirm}
    />
  )
}

// The review of the stored draft, read afresh just before the confirmation opens, with the warnings
// of the stored version Publish arms: the Automation as read with the review (usePublishReview).
function Review({ automationId, data }: { automationId: string; data: SiteAutomationDraftReview }) {
  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  const { data: automation } = useSuspenseQuery(
    getSiteAutomationsGetSuspenseQueryOptions(workspaceId, automationId),
  )
  const steps = allSteps(editedFlow(automation).path)
  const { data: topic } = useSiteTopicsGet(workspaceId, automation.topicId ?? '', {
    query: { enabled: automation.topicId !== null },
  })
  return (
    <>
      {/* The Topic is fixed once a marketing message was sent (ADR 0276): told before it is armed. */}
      {topic !== undefined && (
        <Text size="sm">
          {t(($) => $.automations.publishReview.topicFixed, { name: topic.name })}
        </Text>
      )}
      <ReviewBlock authors={data.authors} hosts={data.hosts} />
      <StructuralWarnings warnings={data.structuralWarnings} steps={steps} />
      <ContentChecks steps={steps} warnings={automation.warnings ?? []} />
    </>
  )
}

// The Content checks (ADR 0188) of the email steps, each under its step's name; nothing when there
// are none.
function ContentChecks({
  steps,
  warnings,
}: {
  steps: FlowStep[]
  warnings: AutomationStepWarnings[]
}) {
  const { t } = useTranslation()
  const info = useStepInfo()
  if (warnings.length === 0) {
    return null
  }
  const named = namedStepWarnings(steps, warnings, {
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

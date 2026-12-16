import { Skeleton, Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { LintWarnings } from '../../components/LintWarnings.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { ReviewBlock } from '../../components/ReviewBlock.tsx'
import { ReviewConfirmation } from '../../components/ReviewConfirmation.tsx'
import {
  siteAutomationsGetOptions,
  siteAutomationsReviewOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { AutomationStepWarnings } from '../../generated/site/types.gen.ts'
import { useTopicOptions } from '../../hooks/useTopicOptions.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { allSteps } from './definition.ts'
import type { Flow } from './definition.ts'
import { useStepInfo } from './stepKinds.ts'
import { namedStepWarnings } from './stepWarnings.ts'
import { StructuralWarnings } from './StructuralWarnings.tsx'
import { editedFlow } from './submission.ts'

// PublishReview is what an Automation's Publish confirms: the review of its draft, and the
// warnings of the email steps it arms, each step's under its name, when there are any. A page that
// holds the version (the detail page, the builder) passes its `checks`; without them (a list row
// holds no warnings) they are the Automation's as read with the review (usePublishReview), under a
// boundary of its own.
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
    <ReviewConfirmation
      consequence={t(($) => $.automations.publishReview.consequence)}
      review={<Review automationId={automationId} flow={checks?.flow} />}
      confirmLabel={t(($) => $.draft.publish)}
      onCancel={onCancel}
      onConfirm={onConfirm}
    >
      {checks === undefined ? (
        <QueryBoundary
          fallback={<Skeleton height={40} />}
          errorTitle={t(($) => $.automations.publishReview.checksError)}
        >
          <StoredChecks automationId={automationId} />
        </QueryBoundary>
      ) : (
        <ContentChecks flow={checks.flow} warnings={checks.warnings} />
      )}
    </ReviewConfirmation>
  )
}

// The review of the stored draft, read afresh just before the confirmation opens.
function Review({ automationId, flow }: { automationId: string; flow?: Flow | undefined }) {
  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  const { data } = useSuspenseQuery(
    siteAutomationsReviewOptions({ path: { workspaceId, id: automationId } }),
  )
  const { data: automation } = useSuspenseQuery(
    siteAutomationsGetOptions({ path: { workspaceId, id: automationId } }),
  )
  const version = flow ?? editedFlow(automation)
  const topics = useTopicOptions(workspaceId)
  const topic = topics.find((option) => option.value === automation.topicId)
  return (
    <>
      {/* The Topic is fixed once a marketing message was sent (ADR 0276): told before it is armed. */}
      {topic !== undefined && (
        <Text size="sm">
          {t(($) => $.automations.publishReview.topicFixed, { name: topic.label })}
        </Text>
      )}
      <ReviewBlock authors={data.authors} hosts={data.hosts} />
      <StructuralWarnings warnings={data.structuralWarnings} steps={allSteps(version.path)} />
    </>
  )
}

// The warnings of the stored version Publish arms, read with the review before the confirmation
// opened.
function StoredChecks({ automationId }: { automationId: string }) {
  const { workspaceId } = workspaceRoute.useParams()
  const { data } = useSuspenseQuery(
    siteAutomationsGetOptions({ path: { workspaceId, id: automationId } }),
  )
  return <ContentChecks flow={editedFlow(data)} warnings={data.warnings ?? []} />
}

// The Content checks (ADR 0188) of the email steps, each under its step's name; nothing when there
// are none.
function ContentChecks({ flow, warnings }: { flow: Flow; warnings: AutomationStepWarnings[] }) {
  const { t } = useTranslation()
  const info = useStepInfo()
  if (warnings.length === 0) {
    return null
  }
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

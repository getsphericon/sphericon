import { Group, Stack, Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { compact } from 'es-toolkit'
import { useTranslation } from 'react-i18next'

import { ContactProfileLink } from '../../components/ContactProfileLink.tsx'
import { EventActionName } from '../../components/EventActionName.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { ReportLink } from '../../components/ResourceLinks.tsx'
import { PageSkeleton } from '../../components/Skeletons.tsx'
import { getSiteEnrollmentsGetSuspenseQueryOptions } from '../../generated/site-orval/site-automations/site-automations.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { Route as enrollmentRoute } from '../../routes/workspaces/$workspaceId/automations/$automationId/enrollments/$enrollmentId.tsx'
import { Route as reportRoute } from '../../routes/workspaces/$workspaceId/automations/$automationId/report.tsx'
import { PathSteps } from './PathSteps.tsx'
import { StepEffects } from './StepEffects.tsx'

export function EnrollmentPage() {
  const { t } = useTranslation()
  return (
    <QueryBoundary fallback={<PageSkeleton />} errorTitle={t(($) => $.alerts.loadErrorTitle)}>
      <Enrollment />
    </QueryBoundary>
  )
}

function Enrollment() {
  const { t } = useTranslation()
  const { formatDateTime } = useFormat()
  const path = enrollmentRoute.useParams()
  const { workspaceId, automationId } = path
  const { data: enrollment } = useSuspenseQuery(
    getSiteEnrollmentsGetSuspenseQueryOptions(workspaceId, path.enrollmentId),
  )
  const { exitReason, failure, decidingAction } = enrollment
  return (
    <Stack>
      <PageHeader title={t(($) => $.automations.enrollmentTimeline)}>
        <ReportLink target={{ to: reportRoute.to, params: { workspaceId, automationId } }} />
      </PageHeader>
      <Group>
        <ContactProfileLink workspaceId={workspaceId} contactId={enrollment.contactId}>
          {enrollment.contactId}
        </ContactProfileLink>
        <Text>{t(($) => $.automations.enrollmentStatus[enrollment.progressState])}</Text>
        {enrollment.endedAt ? <Text>{formatDateTime(enrollment.endedAt)}</Text> : null}
      </Group>
      {exitReason ? <Text size="sm">{t(($) => $.automations.exitReason[exitReason])}</Text> : null}
      {failure ? (
        <Text size="sm">
          {t(($) => $.automations.failureKind[failure.kind], { status: Number(failure.status) })}
        </Text>
      ) : null}
      {decidingAction ? <EventActionName action={decidingAction} /> : null}
      {enrollment.keyValue !== undefined ? (
        <Text size="sm">{t(($) => $.automations.timelineKey, { value: enrollment.keyValue })}</Text>
      ) : null}
      {enrollment.segmentEntry && (
        <Text size="sm">
          {t(($) => $.automations.segment.entry, {
            version: enrollment.segmentEntry.version,
            at: formatDateTime(enrollment.segmentEntry.observedAt),
          })}
        </Text>
      )}
      <PathSteps
        steps={enrollment.timeline}
        details={(step) => (
          <>
            {step.leftAt ? (
              <Text size="sm">
                {t(($) => $.automations.timelineLeft, { at: formatDateTime(step.leftAt) })}
              </Text>
            ) : null}
            {step.outcome ||
            step.messageState ||
            step.skipReason ||
            step.failure ||
            step.httpFailure ? (
              <Text size="sm">
                {compact([
                  step.outcome,
                  step.messageState,
                  step.skipReason,
                  step.httpFailure,
                  step.failure,
                ]).join(' · ')}
              </Text>
            ) : null}
            {step.httpStatus ? <Text size="sm">{`HTTP ${step.httpStatus}`}</Text> : null}
            {step.deferredSince ? (
              <Text size="sm">
                {t(($) => $.automations.timelineDeferred, {
                  at: formatDateTime(step.deferredSince),
                  reason: step.deferralCause ?? '',
                })}
              </Text>
            ) : null}
            <StepEffects step={step} />
            {step.retryAt ? (
              <Text size="sm">
                {t(($) => $.automations.waitingUntil)} {formatDateTime(step.retryAt)}
              </Text>
            ) : null}
          </>
        )}
      />
    </Stack>
  )
}

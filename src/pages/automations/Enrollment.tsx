import { Group, Stack, Text } from '@mantine/core'
import { useSuspenseQueries } from '@tanstack/react-query'
import { compact } from 'es-toolkit'
import { useTranslation } from 'react-i18next'

import { ContactProfileLink } from '../../components/ContactProfileLink.tsx'
import { EventActionName } from '../../components/EventActionName.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { PageSkeleton } from '../../components/Skeletons.tsx'
import {
  getSiteAutomationsGetSuspenseQueryOptions,
  getSiteEnrollmentsGetSuspenseQueryOptions,
} from '../../generated/site-orval/site-automations/site-automations.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { Route as automationsRoute } from '../../routes/workspaces/$workspaceId/automations.tsx'
import { Route as enrollmentRoute } from '../../routes/workspaces/$workspaceId/automations_/$automationId/enrollments/$enrollmentId.tsx'
import { Route as reportRoute } from '../../routes/workspaces/$workspaceId/automations_/$automationId/report.tsx'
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
  const [{ data: enrollment }, { data: automation }] = useSuspenseQueries({
    queries: [
      getSiteEnrollmentsGetSuspenseQueryOptions(workspaceId, path.enrollmentId),
      getSiteAutomationsGetSuspenseQueryOptions(workspaceId, automationId),
    ],
  })
  const { exitReason, failure, decidingAction } = enrollment
  return (
    <Stack>
      <PageHeader
        description="enrollments"
        trail={[
          <AnchorLink key="list" to={automationsRoute.to} params={{ workspaceId }}>
            {t(($) => $.nav.automations)}
          </AnchorLink>,
          <AnchorLink
            key="automation"
            truncate
            maw={{ base: 200, sm: 400 }}
            to={reportRoute.to}
            params={{ workspaceId, automationId }}
          >
            {automation.name}
          </AnchorLink>,
        ]}
        title={t(($) => $.automations.enrollmentTimeline)}
      />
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

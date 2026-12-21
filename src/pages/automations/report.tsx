import { Badge, Group, Stack, Text } from '@mantine/core'
import { DataGrid } from '@mantine/data-grid'
import { useQuery, useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { ContactProfileLink } from '../../components/ContactProfileLink.tsx'
import { DraftActions } from '../../components/DraftControls.tsx'
import { EventActionBadge } from '../../components/EventActionName.tsx'
import { MarketingEmailNotices } from '../../components/MarketingEmailNotices.tsx'
import { PagedTable } from '../../components/PagedTable.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { EditLink } from '../../components/ResourceLinks.tsx'
import { SegmentName } from '../../components/segments/SegmentName.tsx'
import { PageSkeleton } from '../../components/Skeletons.tsx'
import type { AutomationVersion } from '../../generated/site-orval/models.ts'
import {
  useSiteAutomationsPublish,
  useSiteAutomationsRevert,
  getSiteAutomationsGetSuspenseQueryOptions,
  getSiteEnrollmentsListSuspenseQueryOptions,
} from '../../generated/site-orval/site-automations/site-automations.ts'
import { getSiteIntegrationsGetQueryOptions } from '../../generated/site-orval/site-integrations/site-integrations.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as automationsEditRoute } from '../../routes/workspaces/$workspaceId/automations/$automationId/edit.tsx'
import { Route as enrollmentRoute } from '../../routes/workspaces/$workspaceId/automations/$automationId/enrollments/$enrollmentId.tsx'
import { Route as automationsReportRoute } from '../../routes/workspaces/$workspaceId/automations/$automationId/report.tsx'
import { withPage } from '../../searchSchemas.ts'
import { enrollmentsListParams } from '../../utils/listParams.ts'
import { AutomationActionsMenu } from './AutomationActionsMenu.tsx'
import { AutomationHeader } from './AutomationHeader.tsx'
import { AutomationReport } from './AutomationReport.tsx'
import { storedSteps } from './definition.ts'
import { useStepLabel } from './stepLabel.ts'
import { usePublishRefusal } from './usePublishRefusal.tsx'
import { usePublishReview } from './usePublishReview.tsx'

// The Integration a send step sends through, by name (its id until the name loads), and said to
// be deleted when it is: a deleted one stays readable by id for what names it.
function IntegrationName({ workspaceId, id }: { workspaceId: string; id: string }) {
  const { t } = useTranslation()
  const query = useQuery(getSiteIntegrationsGetQueryOptions(workspaceId, id))
  const integration = query.data
  if (!integration) {
    return id
  }
  return integration.discardedAt
    ? t(($) => $.automations.integrationDeleted, { name: integration.name })
    : integration.name
}

// What the live version does: its Trigger, its exit and goal events and its steps in
// order, a send step with the Integration it names (none: its Channel's default). The editor shows the draft when there is one, so this is where the live
// version is read (ADR 0065).
function AutomationVersionSummary({
  workspaceId,
  version,
}: {
  workspaceId: string
  version: AutomationVersion
}) {
  const { t } = useTranslation()
  const stepLabel = useStepLabel()
  return (
    <Stack gap="xs">
      <Group gap="xs">
        <Text size="sm" c="dimmed">
          {t(($) => $.automations.triggerColumn)}
        </Text>
        {version.trigger.kind === 'event' ? (
          <>
            <EventActionBadge action={version.trigger.selection.action} color="gray" />
            {version.trigger.filter ? (
              <Text size="sm">{t(($) => $.automations.triggerFiltered)}</Text>
            ) : null}
          </>
        ) : null}
        {version.trigger.kind === 'segment' && <SegmentName segment={version.trigger.segment} />}
        {version.trigger.kind === 'date' && (
          <Text size="sm">{t(($) => $.automations.triggerOnDate)}</Text>
        )}
      </Group>
      <Group gap="xs">
        <Text size="sm" c="dimmed">
          {t(($) => $.automations.exitEventsLabel)}
        </Text>
        {version.exitEvents.length === 0 ? (
          <Text size="sm">{t(($) => $.automations.noEndEvent)}</Text>
        ) : (
          // The server keeps one of each matcher, so its JSON is a key of its own.
          version.exitEvents.map((exit) => (
            <Group key={JSON.stringify(exit)} gap={4}>
              <EventActionBadge action={exit.selection.action} color="gray" />
              {exit.coversAutomationEmail ? (
                <Text size="sm">{t(($) => $.automations.exitCoversAutomationEmail)}</Text>
              ) : null}
              {exit.filter ? (
                <Text size="sm">{t(($) => $.automations.triggerFiltered)}</Text>
              ) : null}
            </Group>
          ))
        )}
      </Group>
      <Group gap="xs">
        <Text size="sm" c="dimmed">
          {t(($) => $.automations.goalEventLabel)}
        </Text>
        {version.goalEvent === null ? (
          <Text size="sm">{t(($) => $.automations.noEndEvent)}</Text>
        ) : (
          <>
            <EventActionBadge action={version.goalEvent.selection.action} color="teal" />
            {version.goalEvent.filter ? (
              <Text size="sm">{t(($) => $.automations.triggerFiltered)}</Text>
            ) : null}
          </>
        )}
      </Group>
      <Group gap="xs">
        <Text size="sm" c="dimmed">
          {t(($) => $.automations.stepsLabel)}
        </Text>
        {storedSteps(version.steps).map((step) => (
          <Badge key={step.id} variant="light">
            {stepLabel(step)}
            {'integrationId' in step && step.integrationId ? (
              <>
                {' · '}
                <IntegrationName workspaceId={workspaceId} id={step.integrationId} />
              </>
            ) : null}
          </Badge>
        ))}
      </Group>
    </Stack>
  )
}

export function AutomationReportPage() {
  const { t } = useTranslation()
  return (
    <QueryBoundary
      fallback={<PageSkeleton />}
      errorTitle={t(($) => $.alerts.automationLoadErrorTitle)}
    >
      <AutomationReportContent />
    </QueryBoundary>
  )
}

function AutomationReportContent() {
  const { formatDateTime } = useFormat()
  const search = automationsReportRoute.useSearch()
  const pageNavigate = automationsReportRoute.useNavigate()
  const { t } = useTranslation()
  const { workspaceId, automationId } = automationsReportRoute.useParams()
  const automation = useSuspenseQuery(
    getSiteAutomationsGetSuspenseQueryOptions(workspaceId, automationId),
  ).data
  // The version Publish arms: the draft, else the live version made active again (ADR 0156).
  const armed = automation.draft ?? automation.live
  const sendsEmail = armed && storedSteps(armed.steps).some((step) => step.type === 'email')
  // Publish asks first, with the review of the draft (ADR 0132) and the lint's warnings of the
  // armed version's email steps (ADR 0188).
  const publishReview = usePublishReview()
  const publishRefusal = usePublishRefusal(workspaceId)
  const actionFeedback = useMutationFeedback()
  const publishDraft = useSiteAutomationsPublish({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.notifications.automationPublished)),
      onError: (error) => {
        if (publishRefusal(error)) {
          return
        }
        actionFeedback.error(
          error,
          t(($) => $.alerts.automationStatusErrorTitle),
        )
      },
    },
  })
  const revertDraft = useSiteAutomationsRevert({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.notifications.automationReverted)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.alerts.automationStatusErrorTitle),
        ),
    },
  })
  const enrollments = (
    <PagedTable
      onPageChange={(next) => void pageNavigate({ search: withPage(next) })}
      search={search}
      pageHeader={{
        order: 4,
        search: (
          <DataGrid.GlobalFilter
            placeholder={t(($) => $.automations.skippedEntriesContactFilter)}
          />
        ),
      }}
      options={getSiteEnrollmentsListSuspenseQueryOptions(
        workspaceId,
        automationId,
        enrollmentsListParams(search),
      )}
      loadErrorTitle={t(($) => $.alerts.loadErrorTitle)}
      collection={t(($) => $.automations.enrollmentsTitle)}
      empty={{ title: t(($) => $.automations.noEnrollments) }}
      columns={[
        {
          accessorKey: 'contactId',
          header: t(($) => $.automations.failedEnrollmentContact),
          cell: ({ row: { original: record } }) => (
            <ContactProfileLink workspaceId={workspaceId} contactId={record.contactId}>
              {record.contactId}
            </ContactProfileLink>
          ),
        },
        {
          accessorKey: 'progressState',
          header: t(($) => $.automations.statusLabel),
          cell: ({ row: { original: record } }) =>
            t(($) => $.automations.enrollmentStatus[record.progressState]),
        },
        {
          accessorKey: 'createdAt',
          header: t(($) => $.automations.enrolledAt),
          cell: ({ row: { original: record } }) => formatDateTime(record.createdAt),
        },
        {
          // The due moment of the wait the Enrollment stands on (ADR 0124); empty elsewhere.
          accessorKey: 'resumeAt',
          header: t(($) => $.automations.waitingUntil),
          cell: ({ row: { original: record } }) =>
            record.resumeAt ? formatDateTime(record.resumeAt) : null,
        },
      ]}
      rowClick={{
        link: (record) => ({
          to: enrollmentRoute.to,
          params: { workspaceId, automationId, enrollmentId: record.id },
        }),
      }}
    />
  )

  return (
    <Stack>
      {publishReview.modal}
      <AutomationHeader automation={automation}>
        {/* An archived automation is read-only until it is unarchived (ADR 0100): its menu's
            Restore is the one action left. */}
        {automation.archivedAt ? (
          <AutomationActionsMenu workspaceId={workspaceId} automation={automation} />
        ) : (
          <DraftActions
            pending={automation.live !== null && automation.draft !== null}
            decision={automation.publicationDecision}
            publishing={publishDraft.isPending || publishReview.reading}
            reverting={revertDraft.isPending}
            onPublish={() =>
              publishReview.review({
                automationId,
                publish: (revision) =>
                  publishDraft.mutate({ workspaceId, automationId, data: { revision } }),
              })
            }
            onRevert={() => revertDraft.mutate({ workspaceId, automationId })}
          >
            <EditLink
              target={{ to: automationsEditRoute.to, params: { workspaceId, automationId } }}
            />
            <AutomationActionsMenu workspaceId={workspaceId} automation={automation} />
          </DraftActions>
        )}
      </AutomationHeader>

      {sendsEmail && !automation.archivedAt ? (
        <MarketingEmailNotices workspaceId={workspaceId} />
      ) : null}

      <AutomationReport
        workspaceId={workspaceId}
        automationId={automationId}
        liveSteps={automation.live ? storedSteps(automation.live.steps) : []}
        hasGoal={Boolean(automation.live?.goalEvent)}
        liveNumber={automation.live?.number}
        enrollments={enrollments}
        liveVersion={
          automation.live ? (
            <AutomationVersionSummary workspaceId={workspaceId} version={automation.live} />
          ) : null
        }
      />
    </Stack>
  )
}

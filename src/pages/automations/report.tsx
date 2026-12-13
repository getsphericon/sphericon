import { Badge, Group, Stack, Text } from '@mantine/core'
import { DataGrid } from '@mantine/data-grid'
import { useQuery, useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { ContactProfileLink } from '../../components/ContactProfileLink.tsx'
import { DraftControls } from '../../components/DraftControls.tsx'
import { EventActionBadge, EventActionName } from '../../components/EventActionName.tsx'
import { PagedTable } from '../../components/PagedTable.tsx'
import { PostalAddressNotice } from '../../components/PostalAddressNotice.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { EditLink } from '../../components/ResourceLinks.tsx'
import { PageSkeleton } from '../../components/Skeletons.tsx'
import {
  siteAutomationsGetOptions,
  siteIntegrationsGetOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { AutomationVersion } from '../../generated/site/types.gen.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { Route as automationsEditRoute } from '../../routes/workspaces/$workspaceId/automations/$automationId/edit.tsx'
import { Route as automationsReportRoute } from '../../routes/workspaces/$workspaceId/automations/$automationId/report.tsx'
import { withPage } from '../../searchSchemas.ts'
import { contactProfile } from '../../utils/contactProfile.ts'
import { enrollmentsListQuery } from '../../utils/listQueries.ts'
import { AutomationActionsMenu } from './AutomationActionsMenu.tsx'
import { AutomationHeader } from './AutomationHeader.tsx'
import { AutomationReport } from './AutomationReport.tsx'
import { automationDraftActions } from './draftActions.ts'
import { stepLabel } from './stepLabel.ts'
import { editedFlow } from './submission.ts'
import { usePublishRefusal } from './usePublishRefusal.tsx'
import { usePublishReview } from './usePublishReview.tsx'

// The Integration a send step sends through, by name (its id until the name loads), and said to
// be deleted when it is: a deleted one stays readable by id for what names it.
function IntegrationName({ workspaceId, id }: { workspaceId: string; id: string }) {
  const { t } = useTranslation()
  const query = useQuery(siteIntegrationsGetOptions({ path: { workspaceId, id } }))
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
  return (
    <Stack gap="xs">
      <Group gap="xs">
        <Text size="sm" c="dimmed">
          {t(($) => $.automations.triggerColumn)}
        </Text>
        {version.trigger.kind === 'event' ? (
          <>
            <EventActionBadge action={version.trigger.action} color="gray" />
            {version.trigger.filter ? (
              <Text size="sm">{t(($) => $.automations.triggerFiltered)}</Text>
            ) : null}
          </>
        ) : (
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
              <EventActionBadge action={exit.action} color="gray" />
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
            <EventActionBadge action={version.goalEvent.action} color="teal" />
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
        {version.steps.steps.map((step) => (
          <Badge key={step.id} variant="light">
            {stepLabel(t, step)}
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

// An event on the status line, in the text's colour among the dimmed words around it.
function LineEvent({ action }: { action: string }) {
  return (
    <Text span size="sm" c="var(--mantine-color-text)" fw={500}>
      <EventActionName action={action} />
    </Text>
  )
}

// The live version on the status line, in words: its number, what enrolls a contact and its goal,
// the events by name rather than as badges.
function LiveVersionLine({ version }: { version: AutomationVersion }) {
  const { t } = useTranslation()
  return (
    <>
      <Text size="sm">{t(($) => $.automations.liveVersion, { number: version.number })}</Text>
      {version.trigger.kind === 'event' ? (
        <Text size="sm">
          {t(($) => $.automations.report.enrollsOn)} <LineEvent action={version.trigger.action} />
        </Text>
      ) : (
        <Text size="sm">{t(($) => $.automations.report.enrollsOnDate)}</Text>
      )}
      {version.goalEvent === null ? null : (
        <Text size="sm">
          {t(($) => $.automations.report.goal)} <LineEvent action={version.goalEvent.action} />
        </Text>
      )}
    </>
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
    siteAutomationsGetOptions({ path: { workspaceId, id: automationId } }),
  ).data
  // The version Publish arms: the draft, else the live version made active again (ADR 0156).
  const armed = automation.draft ?? automation.live
  const sendsEmail = armed?.steps.steps.some((step) => step.type === 'email')
  // Publish asks first, with the review of the draft (ADR 0132) and the lint's warnings of the
  // armed version's email steps (ADR 0188).
  const publishReview = usePublishReview()
  const publishRefusal = usePublishRefusal(workspaceId)
  const flow = editedFlow(automation)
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
      options={enrollmentsListQuery(workspaceId, automationId, search)}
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
      rowClick={{ link: (record) => contactProfile(workspaceId, record.contactId) }}
    />
  )

  return (
    <Stack>
      {publishReview.modal}
      <AutomationHeader
        automation={automation}
        details={automation.live ? <LiveVersionLine version={automation.live} /> : null}
      >
        {/* An archived automation is read-only until it is unarchived (ADR 0100): its menu's
            Restore is the one action left. */}
        {automation.archivedAt ? (
          <AutomationActionsMenu workspaceId={workspaceId} automation={automation} />
        ) : (
          <DraftControls
            workspaceId={workspaceId}
            resource={automation}
            {...automationDraftActions(t)}
            handlePublishError={publishRefusal}
            beforePublish={(publish) =>
              publishReview.review({
                automationId,
                checks: { flow, warnings: automation.warnings ?? [] },
                publish,
              })
            }
            reviewing={publishReview.reading}
          >
            <EditLink
              target={{ to: automationsEditRoute.to, params: { workspaceId, automationId } }}
            />
            <AutomationActionsMenu workspaceId={workspaceId} automation={automation} />
          </DraftControls>
        )}
      </AutomationHeader>

      {sendsEmail && !automation.archivedAt ? (
        <PostalAddressNotice workspaceId={workspaceId} />
      ) : null}

      <AutomationReport
        workspaceId={workspaceId}
        automationId={automationId}
        liveSteps={automation.live?.steps.steps ?? []}
        hasGoal={Boolean(automation.live?.goalEvent)}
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

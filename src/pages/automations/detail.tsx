import { Badge, Group, Stack, Text, Title } from '@mantine/core'
import { useQuery, useSuspenseQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { ContactProfileLink } from '../../components/ContactProfileLink.tsx'
import { DraftControls } from '../../components/DraftControls.tsx'
import { EventActionBadge } from '../../components/EventActionName.tsx'
import { PagedTable } from '../../components/PagedTable.tsx'
import { PostalAddressNotice } from '../../components/PostalAddressNotice.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { ButtonLink } from '../../components/RouterLink.tsx'
import { PageSkeleton } from '../../components/Skeletons.tsx'
import {
  siteAutomationsGetOptions,
  siteEnrollmentsListOptions,
  siteIntegrationsGetOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { AutomationVersion } from '../../generated/site/types.gen.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { Route as automationsEditRoute } from '../../routes/workspaces/$workspaceId/automations/$automationId/edit.tsx'
import { Route as automationsDetailRoute } from '../../routes/workspaces/$workspaceId/automations/$automationId/index.tsx'
import { Route as automationsRoute } from '../../routes/workspaces/$workspaceId/automations/index.tsx'
import { Route as contactsDetailRoute } from '../../routes/workspaces/$workspaceId/contacts/$contactId/index.tsx'
import { withPage } from '../../searchSchemas.ts'
import { AutomationReport } from './AutomationReport.tsx'
import { AutomationStatusBadge } from './AutomationStatusBadge.tsx'
import { automationDraftActions } from './draftActions.ts'
import { editedFlow } from './editorSession.ts'
import { stepLabel } from './stepLabel.ts'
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

// What the live version does: its number, its Trigger, its exit and goal events and its steps in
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
      <Title order={5}>{t(($) => $.automations.liveVersion, { number: version.number })}</Title>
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

export function AutomationDetailPage() {
  const { t } = useTranslation()
  return (
    <QueryBoundary
      fallback={<PageSkeleton />}
      errorTitle={t(($) => $.alerts.automationLoadErrorTitle)}
    >
      <AutomationDetail />
    </QueryBoundary>
  )
}

function AutomationDetail() {
  const { formatDateTime } = useFormat()
  const { page } = automationsDetailRoute.useSearch()
  const pageNavigate = automationsDetailRoute.useNavigate()
  const { t } = useTranslation()
  const { workspaceId, automationId } = automationsDetailRoute.useParams()
  const navigate = useNavigate()
  const automation = useSuspenseQuery(
    siteAutomationsGetOptions({ path: { workspaceId, id: automationId } }),
  ).data
  // The version Publish arms: the draft, else the live version made active again (ADR 0156).
  const armed = automation.draft ?? automation.live
  const sendsEmail = armed?.steps.steps.some((step) => step.type === 'email')
  // Publish asks first, with the review of the draft (ADR 0132) and the lint's warnings of the
  // armed version's email steps (ADR 0188).
  const publishReview = usePublishReview()
  const flow = editedFlow(automation)

  return (
    <Stack>
      {publishReview.modal}
      <Group justify="space-between" align="flex-start" wrap="wrap">
        <Group gap="sm">
          <Title order={1}>{automation.name}</Title>
          <AutomationStatusBadge automation={automation} />
        </Group>
        <Group gap="xs">
          {/* An archived automation is read-only until it is unarchived (ADR 0100). */}
          {automation.archivedAt ? null : (
            <>
              <DraftControls
                workspaceId={workspaceId}
                resource={automation}
                {...automationDraftActions(t)}
                beforePublish={(publish) =>
                  publishReview.review({
                    automationId,
                    checks: { flow, warnings: automation.warnings ?? [] },
                    publish,
                  })
                }
              />
              <ButtonLink
                variant="default"
                to={automationsEditRoute.to}
                params={{ workspaceId, automationId }}
              >
                {t(($) => $.actions.edit)}
              </ButtonLink>
            </>
          )}
          <ButtonLink variant="subtle" to={automationsRoute.to} params={{ workspaceId }}>
            {t(($) => $.actions.back)}
          </ButtonLink>
        </Group>
      </Group>

      {sendsEmail && !automation.archivedAt ? (
        <PostalAddressNotice workspaceId={workspaceId} />
      ) : null}

      {automation.live ? (
        <AutomationVersionSummary workspaceId={workspaceId} version={automation.live} />
      ) : null}

      <AutomationReport
        workspaceId={workspaceId}
        automationId={automationId}
        liveSteps={automation.live?.steps.steps ?? []}
      />

      <PagedTable
        page={page}
        onPageChange={(next) =>
          void pageNavigate({ search: withPage(next), viewTransition: false })
        }
        options={(query) =>
          siteEnrollmentsListOptions({ path: { workspaceId, automationId }, query })
        }
        loadErrorTitle={t(($) => $.alerts.loadErrorTitle)}
        collection={t(($) => $.automations.enrollmentsTitle)}
        empty={{ title: t(($) => $.automations.noEnrollments) }}
        columns={[
          {
            accessor: 'contactId',
            title: t(($) => $.automations.failedEnrollmentContact),
            render: (record) => (
              <ContactProfileLink workspaceId={workspaceId} contactId={record.contactId}>
                {record.contactId}
              </ContactProfileLink>
            ),
          },
          {
            accessor: 'status',
            title: t(($) => $.automations.statusLabel),
            render: (record) => t(($) => $.automations.enrollmentStatus[record.status]),
          },
          {
            accessor: 'createdAt',
            title: t(($) => $.automations.enrolledAt),
            render: (record) => formatDateTime(record.createdAt),
          },
          {
            // The due moment of the wait the Enrollment stands on (ADR 0124); empty elsewhere.
            accessor: 'resumeAt',
            title: t(($) => $.automations.waitingUntil),
            render: (record) => (record.resumeAt ? formatDateTime(record.resumeAt) : null),
          },
        ]}
        onRowClick={(record) =>
          void navigate({
            to: contactsDetailRoute.to,
            params: { workspaceId, contactId: record.contactId },
          })
        }
      />
    </Stack>
  )
}

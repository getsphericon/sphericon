import { Badge, Group, Menu, Stack, Text, Title } from '@mantine/core'
import { DataGrid, selectFilterFn } from '@mantine/data-grid'
import { IconPlayerPause, IconTrash } from '@tabler/icons-react'
import { useQuery, useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { ContactProfileLink } from '../../components/ContactProfileLink.tsx'
import { DetailsBadge } from '../../components/DetailsBadge.tsx'
import { DraftControls } from '../../components/DraftControls.tsx'
import { EventActionBadge, EventActionCell } from '../../components/EventActionName.tsx'
import { PagedTable } from '../../components/PagedTable.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { ResourceActionsChevron } from '../../components/ResourceActionsChevron.tsx'
import { useResourceKind } from '../../components/resourceKind.tsx'
import { EditLink } from '../../components/ResourceLinks.tsx'
import { PageSkeleton } from '../../components/Skeletons.tsx'
import {
  siteEventsActionsOptions,
  siteRulesDeactivateMutation,
  siteRulesDeleteMutation,
  siteRulesGetOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import { RuleActionStatus } from '../../generated/site/types.gen.ts'
import type { SiteRuleVersion } from '../../generated/site/types.gen.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useDeleteResource } from '../../hooks/useDeleteResource.ts'
import { useEventActionLabel } from '../../hooks/useEventActionLabel.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { Route as rulesEditRoute } from '../../routes/workspaces/$workspaceId/rules/$ruleId/edit.tsx'
import { Route as rulesDetailRoute } from '../../routes/workspaces/$workspaceId/rules/$ruleId/index.tsx'
import { withPage } from '../../searchSchemas.ts'
import { contactProfile } from '../../utils/contactProfile.ts'
import { ruleFiringsListQuery } from '../../utils/listQueries.ts'
import { ruleDraftActions } from './draftActions.ts'
import { RuleActivityStateBadge } from './RuleActivityStateBadge.tsx'
import { usePublishReview } from './usePublishReview.tsx'

const resultColor = {
  [RuleActionStatus.SUCCEEDED]: 'teal',
  [RuleActionStatus.FAILED]: 'red',
  [RuleActionStatus.SKIPPED]: 'gray',
  [RuleActionStatus.PENDING]: 'blue',
}

// What the live version does: its number, its Trigger events and its Actions in order.
function RuleVersionSummary({ version }: { version: SiteRuleVersion }) {
  const { t } = useTranslation()
  return (
    <Stack gap="xs">
      <Title order={5}>{t(($) => $.rules.liveVersion, { number: version.number })}</Title>
      <Group gap="xs">
        <Text size="sm" c="dimmed">
          {t(($) => $.rules.triggerEventsLabel)}
        </Text>
        {version.triggerEvents.map((event) => (
          <EventActionBadge key={event} action={event} color="gray" />
        ))}
      </Group>
      <Group gap="xs">
        <Text size="sm" c="dimmed">
          {t(($) => $.rules.actionsLabel)}
        </Text>
        {version.actions.map((action, index) => (
          // oxlint-disable-next-line react/no-array-index-key -- a version's actions are only read, in their order, and two may be alike
          <Badge key={index} variant="light">
            {action.tag
              ? `${t(($) => $.rules.actionType[action.type])}: ${action.tag}`
              : t(($) => $.rules.actionType[action.type])}
          </Badge>
        ))}
      </Group>
    </Stack>
  )
}

// The Rule with its live version and its Firings: each Event that fired it, the Contact and what
// every Action did. Its draft is published or reverted here (ADR 0065).
export function RuleDetailPage() {
  const { t } = useTranslation()
  return (
    <QueryBoundary fallback={<PageSkeleton />} errorTitle={t(($) => $.alerts.ruleLoadErrorTitle)}>
      <RuleDetail />
    </QueryBoundary>
  )
}

function RuleDetail() {
  const { formatDateTime } = useFormat()
  const search = rulesDetailRoute.useSearch()
  const pageNavigate = rulesDetailRoute.useNavigate()
  const { t } = useTranslation()
  const { workspaceId, ruleId } = rulesDetailRoute.useParams()
  const { data: rule } = useSuspenseQuery(
    siteRulesGetOptions({ path: { workspaceId, id: ruleId } }),
  )
  const kind = useResourceKind('rule')
  const labelOf = useEventActionLabel()
  const events = useQuery(siteEventsActionsOptions({ path: { workspaceId } }))
  const eventNames = new Set([
    ...(rule.live?.triggerEvents ?? []),
    ...(events.data?.actions ?? []),
    ...(search.action ? [search.action] : []),
  ])
  const eventOptions = Array.from(eventNames, (name) => ({ value: name, label: labelOf(name) }))

  const confirm = useConfirmation()
  const deactivate = useResourceMutation({
    mutation: siteRulesDeactivateMutation(),
    successMessage: t(($) => $.notifications.ruleDeactivated),
    errorTitle: t(($) => $.alerts.ruleStatusErrorTitle),
  })
  // A deleted Rule stays on this page, shown as deleted with its Firings (ADR 0098).
  const deleteRule = useDeleteResource({
    mutation: siteRulesDeleteMutation(),
    workspaceId,
    successMessage: t(($) => $.notifications.ruleDeleted),
    errorTitle: t(($) => $.alerts.ruleDeleteErrorTitle),
    consequence: t(($) => $.confirmations.deleteRule),
  })

  const path = { workspaceId, id: ruleId }
  // Publish asks first, with the review of the draft (ADR 0132).
  const publishReview = usePublishReview()

  return (
    <Stack>
      {publishReview.modal}
      <PageHeader title={rule.name} kind={kind}>
        {/* A deleted Rule is kept for its Firings and changes no more (ADR 0098). */}
        {rule.discardedAt ? null : (
          <DraftControls
            workspaceId={workspaceId}
            resource={rule}
            {...ruleDraftActions(t)}
            beforePublish={(publish) => publishReview.review({ ruleId, publish })}
            reviewing={publishReview.reading}
          >
            <EditLink target={{ to: rulesEditRoute.to, params: { workspaceId, ruleId } }} />
            {/* Deactivate asks first, as a stop that Publish does not undo (what arrives meanwhile
                is not acted on later); it is in the menu like a Broadcast's Cancel, and Delete,
                destructive, is last and red behind a divider (docs/standards/ui.md, "Page header"). */}
            <ResourceActionsChevron label={t(($) => $.rules.actions)}>
              {rule.activityState === 'active' ? (
                <>
                  <Menu.Item
                    leftSection={<IconPlayerPause size={16} />}
                    disabled={deactivate.isPending}
                    onClick={() =>
                      confirm({
                        title: t(($) => $.rules.deactivateTitle),
                        description: t(($) => $.rules.deactivateDescription),
                        confirmLabel: t(($) => $.rules.deactivate),
                        onConfirm: () => deactivate.mutate({ path }),
                      })
                    }
                  >
                    {t(($) => $.rules.deactivate)}
                  </Menu.Item>
                  <Menu.Divider />
                </>
              ) : null}
              <Menu.Item
                color="red"
                leftSection={<IconTrash size={16} />}
                onClick={() => deleteRule(ruleId)}
              >
                {t(($) => $.actions.delete)}
              </Menu.Item>
            </ResourceActionsChevron>
          </DraftControls>
        )}
      </PageHeader>
      {/* Its status leads the line under the header (docs/standards/ui.md, "Page header"). */}
      <Group>
        {rule.discardedAt ? (
          <Badge variant="light" color="red">
            {t(($) => $.rules.statusDeleted)}
          </Badge>
        ) : (
          <RuleActivityStateBadge rule={rule} />
        )}
      </Group>

      {rule.live ? <RuleVersionSummary version={rule.live} /> : null}

      <PagedTable
        onPageChange={(next) => void pageNavigate({ search: withPage(next) })}
        options={ruleFiringsListQuery(workspaceId, ruleId, search)}
        loadErrorTitle={t(($) => $.alerts.firingsLoadErrorTitle)}
        collection={t(($) => $.rules.firingsTitle)}
        search={search}
        pageHeader={{
          order: 4,
          search: <DataGrid.GlobalFilter placeholder={t(($) => $.rules.searchActions)} />,
          toolbar: (
            <DataGrid.SelectFilter
              column="action"
              multiple={false}
              searchable
              data={eventOptions}
            />
          ),
        }}
        empty={{ title: t(($) => $.rules.noFirings) }}
        rowClick={{ link: (record) => contactProfile(workspaceId, record.contactId) }}
        columns={[
          {
            accessorKey: 'createdAt',
            header: t(($) => $.rules.firingFired),
            cell: ({ row: { original: record } }) => formatDateTime(record.createdAt),
          },
          {
            accessorKey: 'action',
            filterFn: selectFilterFn,
            header: t(($) => $.rules.firingAction),
            cell: ({ row: { original: record } }) => <EventActionCell action={record.action} />,
          },
          {
            accessorKey: 'contactId',
            header: t(($) => $.rules.firingContact),
            cell: ({ row: { original: record } }) => (
              <ContactProfileLink workspaceId={workspaceId} contactId={record.contactId}>
                {record.contactId}
              </ContactProfileLink>
            ),
          },
          {
            accessorKey: 'results',
            header: t(($) => $.rules.firingActions),
            cell: ({ row: { original: record } }) => (
              <Stack gap={4}>
                {record.results.map((result, index) => (
                  // oxlint-disable-next-line react/no-array-index-key -- a firing's results are only read, in their order, and two may be alike
                  <Group key={index} gap="xs">
                    <Text size="sm">{t(($) => $.rules.actionType[result.type])}</Text>
                    <DetailsBadge
                      variant="light"
                      color={resultColor[result.status]}
                      details={[result.detail]}
                    >
                      {t(($) => $.rules.firingStatus[result.status])}
                    </DetailsBadge>
                  </Group>
                ))}
                {record.completedAt ? null : (
                  <Badge variant="outline" color="gray">
                    {t(($) => $.rules.firingInProgress)}
                  </Badge>
                )}
              </Stack>
            ),
          },
        ]}
      />
    </Stack>
  )
}

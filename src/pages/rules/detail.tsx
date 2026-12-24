import { Group, Menu, Stack, Text } from '@mantine/core'
import { DataGrid, selectFilterFn } from '@mantine/data-grid'
import { IconPlayerPause, IconTrash } from '@tabler/icons-react'
import { useQuery, useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { ContactProfileLink } from '../../components/ContactProfileLink.tsx'
import { DraftActions } from '../../components/DraftControls.tsx'
import { EventActionCell } from '../../components/EventActionName.tsx'
import { Icon } from '../../components/Icon.tsx'
import { PagedTable } from '../../components/PagedTable.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { ResourceActionsChevron } from '../../components/ResourceActionsChevron.tsx'
import { EditLink } from '../../components/ResourceLinks.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { PageSkeleton } from '../../components/Skeletons.tsx'
import { StatusIndicator } from '../../components/StatusIndicator.tsx'
import type { StatusType } from '../../components/StatusIndicator.tsx'
import { RuleActionStatus } from '../../generated/site-orval/models.ts'
import { getSiteEventsActionsQueryOptions } from '../../generated/site-orval/site-events/site-events.ts'
import {
  useSiteRulesPublish,
  useSiteRulesRevert,
  getSiteRulesGetSuspenseQueryOptions,
  useSiteRulesDeactivate,
  useSiteRulesDelete,
  getSiteRuleFiringsListSuspenseQueryOptions,
} from '../../generated/site-orval/site-rules/site-rules.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useDeleteResource } from '../../hooks/useDeleteResource.ts'
import { useSortedEventActions } from '../../hooks/useEventActionLabel.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as rulesEditRoute } from '../../routes/workspaces/$workspaceId/rules/$ruleId/edit.tsx'
import { Route as rulesDetailRoute } from '../../routes/workspaces/$workspaceId/rules/$ruleId/index.tsx'
import { Route as rulesRoute } from '../../routes/workspaces/$workspaceId/rules/index.tsx'
import { withPage } from '../../searchSchemas.ts'
import { contactProfile } from '../../utils/contactProfile.ts'
import { ruleFiringsListParams } from '../../utils/listParams.ts'
import { RuleFacts } from './RuleFacts.tsx'
import { RuleStatus } from './RuleStatus.tsx'
import { usePublishReview } from './usePublishReview.tsx'

const RESULT_TYPES: Record<RuleActionStatus, StatusType> = {
  [RuleActionStatus.succeeded]: 'success',
  [RuleActionStatus.failed]: 'error',
  [RuleActionStatus.skipped]: 'stopped',
  [RuleActionStatus.pending]: 'pending',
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
  const actionFeedback = useMutationFeedback()

  const { formatDateTime } = useFormat()
  const search = rulesDetailRoute.useSearch()
  const pageNavigate = rulesDetailRoute.useNavigate()
  const { t } = useTranslation()
  const { workspaceId, ruleId } = rulesDetailRoute.useParams()
  const { data: rule } = useSuspenseQuery(getSiteRulesGetSuspenseQueryOptions(workspaceId, ruleId))
  const sortedEvents = useSortedEventActions()
  const events = useQuery(getSiteEventsActionsQueryOptions(workspaceId))
  const eventNames = new Set([
    ...(rule.live?.triggerEvents.map(({ selection }) => selection.action) ?? []),
    ...(events.data?.actions ?? []),
    ...(search.action ? [search.action] : []),
  ])
  const eventOptions = sortedEvents(eventNames)

  const statusFailed = (error: unknown) =>
    actionFeedback.error(
      error,
      t(($) => $.alerts.ruleStatusErrorTitle),
    )
  const confirm = useConfirmation()
  const deactivate = useSiteRulesDeactivate({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.notifications.ruleDeactivated)),
      onError: statusFailed,
    },
  })
  // A deleted Rule stays on this page, shown as deleted with its Firings (ADR 0098).
  const deleteRuleMutation = useSiteRulesDelete({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.notifications.ruleDeleted)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.alerts.ruleDeleteErrorTitle),
        ),
    },
  })
  const deleteRule = useDeleteResource({
    title: t(($) => $.confirmations.deleteRuleTitle),
    consequence: t(($) => $.confirmations.deleteRule),
    remove: (id) => deleteRuleMutation.mutate({ workspaceId, ruleId: id }),
  })

  // Publish asks first, with the review of the draft (ADR 0132).
  const publishReview = usePublishReview()
  const publishDraft = useSiteRulesPublish({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.notifications.rulePublished)),
      onError: statusFailed,
    },
  })
  const revertDraft = useSiteRulesRevert({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.notifications.ruleReverted)),
      onError: statusFailed,
    },
  })

  return (
    <Stack>
      {publishReview.modal}
      <PageHeader
        rightSection={
          rule.discardedAt ? (
            <StatusIndicator type="stopped">{t(($) => $.rules.statusDeleted)}</StatusIndicator>
          ) : (
            <RuleStatus rule={rule} />
          )
        }
        title={rule.name}
        description="rules"
        trail={
          <AnchorLink to={rulesRoute.to} params={{ workspaceId }}>
            {t(($) => $.nav.rules)}
          </AnchorLink>
        }
      >
        {/* A deleted Rule is kept for its Firings and changes no more (ADR 0098). */}
        {rule.discardedAt ? null : (
          <DraftActions
            revertTitle={t(($) => $.rules.revertTitle)}
            name={rule.name}
            pending={rule.live !== null && rule.draft !== null}
            decision={rule.publicationDecision}
            publishing={publishDraft.isPending || publishReview.reading}
            reverting={revertDraft.isPending}
            onPublish={() =>
              publishReview.review({
                ruleId,
                publish: (revision) =>
                  publishDraft.mutate({ workspaceId, ruleId, data: { revision } }),
              })
            }
            onRevert={() => revertDraft.mutate({ workspaceId, ruleId })}
          >
            <EditLink target={{ to: rulesEditRoute.to, params: { workspaceId, ruleId } }} />
            {/* Deactivate asks first, as a stop that Publish does not undo (what arrives meanwhile
                is not acted on later); it is in the menu like a Broadcast's Cancel, and Delete,
                destructive, is last behind a divider (docs/standards/ui.md, "Page header"). */}
            <ResourceActionsChevron label={t(($) => $.rules.actions)}>
              {rule.activityState === 'active' ? (
                <>
                  <Menu.Item
                    leftSection={<Icon icon={IconPlayerPause} />}
                    disabled={deactivate.isPending}
                    onClick={() =>
                      confirm({
                        title: t(($) => $.rules.deactivateTitle),
                        name: rule.name,
                        description: t(($) => $.rules.deactivateDescription),
                        confirmLabel: t(($) => $.rules.deactivate),
                        onConfirm: () => deactivate.mutate({ workspaceId, ruleId }),
                      })
                    }
                  >
                    {t(($) => $.rules.deactivate)}
                  </Menu.Item>
                  <Menu.Divider />
                </>
              ) : null}
              <Menu.Item
                leftSection={<Icon icon={IconTrash} />}
                onClick={() => deleteRule(ruleId, { name: rule.name })}
              >
                {t(($) => $.actions.delete)}
              </Menu.Item>
            </ResourceActionsChevron>
          </DraftActions>
        )}
      </PageHeader>
      {rule.live ? <RuleFacts version={rule.live} /> : null}

      <PagedTable
        onPageChange={(next) => void pageNavigate({ search: withPage(next) })}
        options={getSiteRuleFiringsListSuspenseQueryOptions(
          workspaceId,
          ruleId,
          ruleFiringsListParams(search),
        )}
        loadErrorTitle={t(($) => $.alerts.firingsLoadErrorTitle)}
        collection={t(($) => $.rules.firingsTitle)}
        search={search}
        pageHeader={{
          order: 2,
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
                    <StatusIndicator type={RESULT_TYPES[result.status]} details={[result.detail]}>
                      {t(($) => $.rules.firingStatus[result.status])}
                    </StatusIndicator>
                  </Group>
                ))}
                {record.completedAt ? null : (
                  <StatusIndicator type="inProgress">
                    {t(($) => $.rules.firingInProgress)}
                  </StatusIndicator>
                )}
              </Stack>
            ),
          },
        ]}
      />
    </Stack>
  )
}

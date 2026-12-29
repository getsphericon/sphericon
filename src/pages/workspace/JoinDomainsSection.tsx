import {
  Box,
  Button,
  Checkbox,
  EmptyState,
  Group,
  Menu,
  Stack,
  Switch,
  Text,
  createSafeContext,
} from '@mantine/core'
import { IconRefresh, IconTrash } from '@tabler/icons-react'
import { useQuery, useSuspenseQuery } from '@tanstack/react-query'
import { Outlet } from '@tanstack/react-router'
import type { ExpandedState, OnChangeFn } from '@tanstack/react-table'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../components/DataTable.tsx'
import { DnsRecordFields } from '../../components/DnsRecordFields.tsx'
import { Icon } from '../../components/Icon.tsx'
import { AddButtonLink, EmptyAddLink, PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { RoutedDialog } from '../../components/RoutedDialog.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { TableSkeleton } from '../../components/Skeletons.tsx'
import { StatusIndicator } from '../../components/StatusIndicator.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import { SiteAddJoinDomainInput as zSiteAddJoinDomainInput } from '../../generated/site-orval/forms.ts'
import type {
  SiteAddJoinDomainInput,
  SiteJoinDomainResource,
} from '../../generated/site-orval/models.ts'
import {
  getSiteJoinDomainsListSuspenseQueryOptions,
  getSiteDomainJoinGetQueryOptions,
  useSiteDomainJoinSet,
  useSiteJoinDomainsVerify,
  useSiteJoinDomainsRemove,
  useSiteJoinDomainsCreate,
} from '../../generated/site-orval/site-join-domains/site-join-domains.ts'
import { useActionModal } from '../../hooks/useActionModal.tsx'
import { useDeleteResource } from '../../hooks/useDeleteResource.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as listRoute } from '../../routes/workspaces/$workspaceId/settings/team/access.tsx'
import { Route as newRoute } from '../../routes/workspaces/$workspaceId/settings/team/access/join-domains/new.tsx'
import { can } from '../../utils/permissions.ts'
import { workspaceOptions } from '../../utils/workspace.ts'

function JoinDomainStatus({ domain }: { domain: SiteJoinDomainResource }) {
  const { t } = useTranslation()
  return domain.verified ? (
    <StatusIndicator type="success">{t(($) => $.joinDomains.verified)}</StatusIndicator>
  ) : (
    <StatusIndicator type="pending">{t(($) => $.joinDomains.pending)}</StatusIndicator>
  )
}

// JoinDomainRecord is what a pending Join domain waits for, under its row: the TXT record to
// publish, each part in a field to copy, when it was last checked, and Verify.
function JoinDomainRecord({
  domain,
  verifying,
  onVerify,
}: {
  domain: SiteJoinDomainResource
  verifying: boolean
  onVerify: () => void
}) {
  const { t } = useTranslation()
  const { formatRelative } = useFormat()
  return (
    <Stack gap="sm">
      <Text variant="description" size="sm">
        {t(($) => $.joinDomains.recordHint)}
      </Text>
      <DnsRecordFields
        type={domain.record.type}
        host={domain.record.host}
        value={domain.record.value}
      />
      <Group justify="space-between">
        <Text size="xs" c="dimmed">
          {domain.lastCheckedAt
            ? t(($) => $.joinDomains.lastChecked, { when: formatRelative(domain.lastCheckedAt) })
            : t(($) => $.joinDomains.notChecked)}
        </Text>
        <Button variant="default" loading={verifying} onClick={onVerify}>
          {t(($) => $.joinDomains.verify)}
        </Button>
      </Group>
    </Stack>
  )
}

// JoinDomainsList is the table of the domains. A pending one opens its record under the row, so the
// table stays in view on the way to the DNS provider and back; a verified one has nothing left to do
// and opens nothing. The section's boundary shows the load and its failure.
function JoinDomainsList({
  workspaceId,
  expanded,
  onExpandedChange,
}: {
  workspaceId: string
  expanded: ExpandedState
  onExpandedChange: OnChangeFn<ExpandedState>
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const { formatDate } = useFormat()
  const listOptions = getSiteJoinDomainsListSuspenseQueryOptions(workspaceId)
  const domains = useSuspenseQuery(listOptions).data

  const verifyMutation = useSiteJoinDomainsVerify({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.joinDomains.verifiedToast)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.joinDomains.verifyError),
        ),
    },
  })
  const removeMutation = useSiteJoinDomainsRemove({
    mutation: {
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.joinDomains.removeError),
        ),
    },
  })
  const onVerify = (id: string) => verifyMutation.mutate({ workspaceId, joinDomainId: id })
  const onRemove = useDeleteResource({
    title: t(($) => $.joinDomains.removeConfirmTitle),
    consequence: t(($) => $.joinDomains.removeConfirmDescription),
    confirmLabel: t(($) => $.joinDomains.remove),
    remove: (id) => removeMutation.mutate({ workspaceId, joinDomainId: id }),
  })

  return (
    <DataTable
      data={domains}
      getRowId={(domain) => domain.id}
      refreshQueryKey={listOptions.queryKey}
      rowClick={{
        expand: {
          canExpand: (domain) => !domain.verified,
          content: (domain) => (
            <JoinDomainRecord
              domain={domain}
              verifying={
                verifyMutation.isPending && verifyMutation.variables.joinDomainId === domain.id
              }
              onVerify={() => onVerify(domain.id)}
            />
          ),
        },
      }}
      options={{
        // The grid keeps an open row open after canExpand refuses it: a domain verified meanwhile
        // would show its record with no chevron to close it.
        expanded: Object.fromEntries(
          domains
            .filter(({ id, verified }) => !verified && (expanded === true || expanded[id]))
            .map(({ id }) => [id, true]),
        ),
        onExpandedChange,
        // By default new rows close every open one: a domain just added would not open, and a
        // refresh would close the record being copied.
        tableOptions: { autoResetExpanded: false },
      }}
      emptyState={
        // Whoever sees the section may add: the page renders it for no one else.
        <EmptyState title={t(($) => $.joinDomains.empty)}>
          <EmptyState.Actions>
            <EmptyAddLink
              label={t(($) => $.joinDomains.add)}
              to={newRoute.to}
              params={{ workspaceId }}
              search
            />
          </EmptyState.Actions>
        </EmptyState>
      }
      columns={[
        {
          accessorKey: 'domain',
          header: t(($) => $.joinDomains.domainLabel),
        },
        {
          accessorKey: 'verified',
          header: t(($) => $.joinDomains.statusColumn),
          cell: ({ row: { original: domain } }) => <JoinDomainStatus domain={domain} />,
        },
        {
          accessorKey: 'verifiedAt',
          header: t(($) => $.joinDomains.verifiedColumn),
          cell: ({ row: { original: domain } }) =>
            domain.verifiedAt ? formatDate(domain.verifiedAt) : '-',
        },
        {
          id: 'actions',
          header: t(($) => $.table.actions),
          meta: { type: 'actions' },
          cell: ({ row: { original: domain } }) => (
            <RowActionsMenu>
              {domain.verified ? null : (
                <Menu.Item
                  leftSection={<Icon icon={IconRefresh} />}
                  disabled={verifyMutation.isPending}
                  onClick={() => onVerify(domain.id)}
                >
                  {t(($) => $.joinDomains.verify)}
                </Menu.Item>
              )}
              <Menu.Item
                leftSection={<Icon icon={IconTrash} />}
                onClick={() => onRemove(domain.id, { name: domain.domain })}
              >
                {t(($) => $.joinDomains.remove)}
              </Menu.Item>
            </RowActionsMenu>
          ),
        },
      ]}
    />
  )
}

// DomainJoinTurnOn is the body of the dialog that turns domain join on: whom it does not add, and
// "Tell me when someone joins", asked each time it is turned on, ticked by default (ADR 0317).
function DomainJoinTurnOn({
  pending,
  onTurnOn,
  onClose,
}: {
  pending: boolean
  onTurnOn: (notifyMe: boolean) => void
  onClose: () => void
}) {
  const { t } = useTranslation()
  const [notifyMe, setNotifyMe] = useState(true)
  return (
    <Stack>
      <Text size="sm">{t(($) => $.joinDomains.turnOnDescription)}</Text>
      <Checkbox
        label={t(($) => $.joinDomains.notifyMe)}
        description={t(($) => $.joinDomains.notifyMeDescription)}
        checked={notifyMe}
        onChange={(event) => setNotifyMe(event.currentTarget.checked)}
      />
      <Group justify="flex-end">
        <Button variant="default" onClick={onClose}>
          {t(($) => $.actions.cancel)}
        </Button>
        <Button loading={pending} onClick={() => onTurnOn(notifyMe)}>
          {t(($) => $.joinDomains.turnOn)}
        </Button>
      </Group>
    </Stack>
  )
}

// The tab's dialog of a new Join domain is a child route: the record of what it adds opens here.
const [ShowRecordContext, useShowRecord] = createSafeContext<(id: string) => void>(
  'the dialog of a new Join domain is mounted without its section',
)

// JoinDomainsSection is the "Domain access" panel: switch domain join on or off (a person who
// proves an address on a verified domain after that becomes a member), and the domains: add one,
// publish the TXT record it shows, Verify, remove. It needs join_domains:manage: the page does not
// render it for anyone else, and the API refuses them.
export function JoinDomainsSection({ workspaceId }: { workspaceId: string }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const joinQuery = useQuery(getSiteDomainJoinGetQueryOptions(workspaceId))
  const [expanded, setExpanded] = useState<ExpandedState>({})

  // The switch writes what it is turned to, and the last write wins (ADR 0205).
  const joinMutation = useSiteDomainJoinSet({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.joinDomains.switchSaved)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.joinDomains.switchError),
        ),
    },
  })
  const turnOn = useActionModal(
    t(($) => $.joinDomains.turnOnTitle),
    (close) => (
      <DomainJoinTurnOn
        pending={joinMutation.isPending}
        onTurnOn={(notifyMe) =>
          joinMutation.mutate(
            { workspaceId, data: { enabled: true, notifyMe } },
            { onSuccess: close },
          )
        }
        onClose={close}
      />
    ),
  )
  const join = joinQuery.data

  return (
    <Box>
      <PageHeader order={2} title={t(($) => $.joinDomains.title)}>
        <AddButtonLink
          variant="default"
          label={t(($) => $.joinDomains.add)}
          to={newRoute.to}
          params={{ workspaceId }}
          search
        />
      </PageHeader>
      {turnOn.modal}
      <Stack gap="md">
        <Switch
          label={t(($) => $.joinDomains.switchLabel)}
          // The choice the Workspace kept when it was turned on.
          description={
            join?.enabled && join.notifyMe ? t(($) => $.joinDomains.notifies) : undefined
          }
          checked={join?.enabled ?? false}
          disabled={!join || joinMutation.isPending}
          onChange={(event) => {
            if (event.currentTarget.checked) {
              turnOn.open()
            } else if (join) {
              joinMutation.mutate({
                workspaceId,
                data: { enabled: false, notifyMe: join.notifyMe },
              })
            }
          }}
        />
        <QueryBoundary fallback={<TableSkeleton />} errorTitle={t(($) => $.joinDomains.loadError)}>
          <JoinDomainsList
            workspaceId={workspaceId}
            expanded={expanded}
            onExpandedChange={setExpanded}
          />
        </QueryBoundary>
      </Stack>
      <ShowRecordContext
        value={(id) => setExpanded((open) => (open === true ? open : { ...open, [id]: true }))}
      >
        <Outlet />
      </ShowRecordContext>
    </Box>
  )
}

// NewJoinDomainModal is the form of a new Join domain over the Access tab, at an address of its
// own (ADR 0348).
export function NewJoinDomainModal() {
  const { t } = useTranslation()
  const { workspaceId } = newRoute.useParams()
  const { data: workspace } = useSuspenseQuery(workspaceOptions(workspaceId))
  return (
    <RoutedDialog
      list={listRoute.to}
      title={t(($) => $.joinDomains.add)}
      allowed={can(workspace, 'join_domains:manage')}
    >
      {(close) => (
        <JoinDomainAdd workspaceId={workspaceId} onDone={() => close({ replace: true })} />
      )}
    </RoutedDialog>
  )
}

// JoinDomainAdd claims a domain, sent as typed: the server trims and canonicalizes it (ADR 0206).
// The record to publish opens once it is added.
function JoinDomainAdd({ workspaceId, onDone }: { workspaceId: string; onDone: () => void }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const showRecord = useShowRecord()
  const form = useAppForm({
    defaultValues: { domain: '' },
    validators: {
      onDynamic: zSiteAddJoinDomainInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const mutation = useSiteJoinDomainsCreate({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.joinDomains.added)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.joinDomains.addError),
          form,
        ),
    },
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(body: SiteAddJoinDomainInput) {
    // Not run once the dialog is gone (docs/architecture/frontend.md, "A routed dialog").
    await mutation.mutateAsync(
      { workspaceId, data: body },
      {
        onSuccess: (created) => {
          onDone()
          showRecord(created.id)
        },
      },
    )
  }

  return (
    <SaveForm form={form} pending={mutation.isPending}>
      <Stack>
        <form.AppField name="domain">
          {(field) => (
            <field.TextField
              label={t(($) => $.joinDomains.domainLabel)}
              placeholder="acme.com"
              withAsterisk
              data-autofocus
            />
          )}
        </form.AppField>
        <Button type="submit" loading={mutation.isPending}>
          {t(($) => $.joinDomains.add)}
        </Button>
      </Stack>
      <form.AppForm>
        <form.LeaveGuard message={t(($) => $.leave.message)} pending={mutation.isPending} />
      </form.AppForm>
    </SaveForm>
  )
}

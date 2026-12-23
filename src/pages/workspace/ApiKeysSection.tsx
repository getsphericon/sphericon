import { Box, EmptyState, Button, Menu, Modal, Stack, Text } from '@mantine/core'
import { IconBan, IconPencil } from '@tabler/icons-react'
import { useIsMutating, useSuspenseQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../components/DataTable.tsx'
import { Icon } from '../../components/Icon.tsx'
import { AddButtonLink, EmptyAddLink, PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { RoutedDialog } from '../../components/RoutedDialog.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { ScopesBadge } from '../../components/ScopesBadge.tsx'
import { TableSkeleton } from '../../components/Skeletons.tsx'
import { StatusIndicator } from '../../components/StatusIndicator.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  ApiTokenScope as zApiTokenScope,
  SiteCreateTokenInput as zSiteCreateTokenInput,
  SiteUpdateTokenInput as zSiteUpdateTokenInput,
} from '../../generated/site-orval/forms.ts'
import type {
  SiteCreateTokenInput,
  SiteUpdateTokenInput,
} from '../../generated/site-orval/models.ts'
import {
  getSiteTokensListSuspenseQueryOptions,
  useSiteTokensUpdate,
  getSiteTokensCreateMutationKey,
  useSiteTokensCreate,
  useSiteTokensDelete,
} from '../../generated/site-orval/site-tokens/site-tokens.ts'
import { useDeleteResource } from '../../hooks/useDeleteResource.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as listRoute } from '../../routes/workspaces/$workspaceId/settings/api-keys.tsx'
import { Route as newRoute } from '../../routes/workspaces/$workspaceId/settings/api-keys/api-tokens/new.tsx'
import { can } from '../../utils/permissions.ts'
import { workspaceOptions } from '../../utils/workspace.ts'
import { OneTimeSecret } from './OneTimeSecret.tsx'
import { ScopePickerField } from './ScopePicker.tsx'

// Scopes offered in the UI: the contract's ApiTokenScope vocabulary.
const SCOPE_OPTIONS = zApiTokenScope.options

// ApiKeysTable lists the tokens; the section's boundary shows the load and its failure.
function ApiKeysTable({
  workspaceId,
  canManage,
  onRename,
  onRevoke,
}: {
  workspaceId: string
  canManage: boolean
  onRename: (record: { id: string; name: string }) => void
  onRevoke: (record: { id: string; name: string }) => void
}) {
  const { formatDate } = useFormat()
  const { t } = useTranslation()
  const listOptions = getSiteTokensListSuspenseQueryOptions(workspaceId)
  const records = useSuspenseQuery(listOptions).data

  return (
    <DataTable
      searchPlaceholder={t(($) => $.table.searchName)}
      refreshQueryKey={listOptions.queryKey}
      rowClick="none"
      data={records}
      columns={[
        { accessorKey: 'name', header: t(($) => $.settings.tokens.nameLabel) },
        {
          accessorKey: 'scopes',
          header: t(($) => $.settings.tokens.scopesLabel),
          cell: ({ row: { original: record } }) => <ScopesBadge scopes={record.scopes} />,
        },
        {
          accessorKey: 'createdAt',
          header: t(($) => $.settings.tokens.created),
          cell: ({ row: { original: record } }) => formatDate(record.createdAt),
        },
        {
          accessorKey: 'expiresAt',
          header: t(($) => $.settings.tokens.expires),
          cell: ({ row: { original: record } }) =>
            record.expiresAt ? formatDate(record.expiresAt) : t(($) => $.settings.tokens.never),
        },
        {
          id: 'actions',
          header: '',
          // A revoked key shows its status here, wider than the grid's 80px actions column.
          meta: { align: 'end' },
          cell: ({ row: { original: record } }) => {
            if (record.revokedAt) {
              return (
                <StatusIndicator type="stopped">
                  {t(($) => $.settings.tokens.revoked)}
                </StatusIndicator>
              )
            }
            if (!canManage) {
              return null
            }
            return (
              <RowActionsMenu>
                <Menu.Item
                  leftSection={<Icon icon={IconPencil} />}
                  onClick={() => onRename(record)}
                >
                  {t(($) => $.settings.tokens.rename)}
                </Menu.Item>
                <Menu.Item leftSection={<Icon icon={IconBan} />} onClick={() => onRevoke(record)}>
                  {t(($) => $.settings.tokens.revoke)}
                </Menu.Item>
              </RowActionsMenu>
            )
          },
        },
      ]}
      emptyState={
        <EmptyState title={t(($) => $.settings.tokens.empty)}>
          {canManage && (
            <EmptyState.Actions>
              <EmptyAddLink
                label={t(($) => $.settings.tokens.add)}
                to={newRoute.to}
                params={{ workspaceId }}
                search
              />
            </EmptyState.Actions>
          )}
        </EmptyState>
      }
    />
  )
}

// TokenRename renames one token in its modal, starting from the name it has; the server trims the
// name typed (ADR 0206).
function TokenRename({
  workspaceId,
  token,
  onDone,
}: {
  workspaceId: string
  token: { id: string; name: string }
  onDone: () => void
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const form = useAppForm({
    defaultValues: { name: token.name },
    validators: {
      onDynamic: zSiteUpdateTokenInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const mutation = useSiteTokensUpdate({
    mutation: {
      onSuccess: onDone,
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.tokens.renameError),
          form,
        ),
    },
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(body: SiteUpdateTokenInput) {
    await mutation.mutateAsync({ workspaceId, tokenId: token.id, data: body })
  }

  return (
    <SaveForm form={form} pending={mutation.isPending}>
      <Stack>
        <form.AppField name="name">
          {(field) => (
            <field.TextField
              label={t(($) => $.settings.tokens.nameLabel)}
              withAsterisk
              data-autofocus
            />
          )}
        </form.AppField>
        <Button type="submit" loading={mutation.isPending}>
          {t(($) => $.actions.save)}
        </Button>
      </Stack>
    </SaveForm>
  )
}

// The console mints a token without an expiry.
const tokenCreate = zSiteCreateTokenInput.pick({ name: true, scopes: true })
type TokenValues = Pick<SiteCreateTokenInput, 'name' | 'scopes'>
const blankToken: TokenValues = { name: '', scopes: [] }

// TokenCreate mints a token with the scopes chosen and hands its secret on, shown once.
function TokenCreate({
  workspaceId,
  onCreated,
}: {
  workspaceId: string
  onCreated: (secret: string) => void
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const form = useAppForm({
    defaultValues: blankToken,
    validators: {
      onDynamic: tokenCreate,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const mutation = useSiteTokensCreate({
    mutation: {
      onSuccess: (data) => onCreated(data.token),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.tokens.createError),
          form,
        ),
    },
  })
  async function save(body: TokenValues) {
    await mutation.mutateAsync({ workspaceId, data: body })
  }

  return (
    <SaveForm form={form} pending={mutation.isPending}>
      <Stack>
        <form.AppField name="name">
          {(field) => (
            <field.TextField
              label={t(($) => $.settings.tokens.nameLabel)}
              withAsterisk
              data-autofocus
            />
          )}
        </form.AppField>
        <form.AppField name="scopes">
          {() => (
            <ScopePickerField
              label={t(($) => $.settings.tokens.scopesLabel)}
              options={SCOPE_OPTIONS}
            />
          )}
        </form.AppField>
        <Button type="submit" loading={mutation.isPending}>
          {t(($) => $.settings.tokens.create)}
        </Button>
      </Stack>
      <form.AppForm>
        <form.LeaveGuard message={t(($) => $.leave.message)} pending={mutation.isPending} />
      </form.AppForm>
    </SaveForm>
  )
}

// ApiKeysSection lists the API tokens to every member; creating, renaming and revoking one is
// offered only with `canManage` (tokens:manage), as the API refuses everyone else. Under its header
// a line says whose an API token is and when it ends (ADR 0220), as the Personal tokens' does.
export function ApiKeysSection({
  workspaceId,
  canManage,
}: {
  workspaceId: string
  canManage: boolean
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const [renaming, setRenaming] = useState<{ id: string; name: string } | null>(null)

  const revokeMutation = useSiteTokensDelete({
    mutation: {
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.tokens.revokeError),
        ),
    },
  })
  const revoke = useDeleteResource({
    title: t(($) => $.settings.tokens.revokeConfirmTitle),
    consequence: t(($) => $.settings.tokens.revokeConfirmDescription),
    remove: (id) => revokeMutation.mutate({ workspaceId, tokenId: id }),
  })
  const onRevoke = ({ id, name }: { id: string; name: string }) => revoke(id, name)

  return (
    <Box>
      <PageHeader order={2} title={t(($) => $.settings.tokens.title)}>
        {canManage ? (
          <AddButtonLink
            variant="default"
            label={t(($) => $.settings.tokens.add)}
            to={newRoute.to}
            params={{ workspaceId }}
            search
          />
        ) : null}
      </PageHeader>
      <Text variant="description" c="dimmed" size="sm" mb="sm">
        {t(($) => $.settings.tokens.whose)}
      </Text>

      <QueryBoundary
        fallback={<TableSkeleton />}
        errorTitle={t(($) => $.settings.tokens.loadError)}
      >
        <ApiKeysTable
          workspaceId={workspaceId}
          canManage={canManage}
          onRename={setRenaming}
          onRevoke={onRevoke}
        />
      </QueryBoundary>

      <Modal
        opened={renaming !== null}
        onClose={() => setRenaming(null)}
        title={t(($) => $.settings.tokens.rename)}
      >
        {renaming ? (
          <TokenRename
            key={renaming.id}
            workspaceId={workspaceId}
            token={renaming}
            onDone={() => setRenaming(null)}
          />
        ) : null}
      </Modal>
    </Box>
  )
}

// NewApiToken is the form of a new token, then its secret in the form's place.
function NewApiToken({
  workspaceId,
  secret,
  onCreated,
}: {
  workspaceId: string
  secret: string | null
  onCreated: (secret: string) => void
}) {
  const { t } = useTranslation()
  if (secret) {
    return <OneTimeSecret title={t(($) => $.settings.tokens.secretNotice)} value={secret} />
  }
  return <TokenCreate workspaceId={workspaceId} onCreated={onCreated} />
}

// NewApiTokenModal is the form of a new API token over the page, at an address of its own
// (ADR 0348). The secret is its own state, never the address or the history.
export function NewApiTokenModal() {
  const { t } = useTranslation()
  const { workspaceId } = newRoute.useParams()
  const { data: workspace } = useSuspenseQuery(workspaceOptions(workspaceId))
  const [secret, setSecret] = useState<string | null>(null)
  // The secret is shown once, so the dialog stays until the create is answered.
  const pending = useIsMutating({ mutationKey: getSiteTokensCreateMutationKey() }) > 0
  return (
    <RoutedDialog
      list={listRoute.to}
      title={t(($) => $.settings.tokens.create)}
      allowed={can(workspace, 'tokens:manage')}
      pending={pending}
      sent={secret !== null}
    >
      {() => <NewApiToken workspaceId={workspaceId} secret={secret} onCreated={setSecret} />}
    </RoutedDialog>
  )
}

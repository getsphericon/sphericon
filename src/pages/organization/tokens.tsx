import { Button, EmptyState, Menu, Stack, Text } from '@mantine/core'
import { IconBan } from '@tabler/icons-react'
import { useIsMutating, useSuspenseQuery } from '@tanstack/react-query'
import { Outlet } from '@tanstack/react-router'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import * as z from 'zod'

import { CopyField } from '../../components/CopyField.tsx'
import { DataTable } from '../../components/DataTable.tsx'
import { Icon } from '../../components/Icon.tsx'
import { OneTimeSecret } from '../../components/OneTimeSecret.tsx'
import { AgentConnections } from '../../components/OrganizationAgentConnections.tsx'
import { AddButtonLink, EmptyAddLink, PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { RoutedDialog } from '../../components/RoutedDialog.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { ScopePickerField } from '../../components/ScopePicker.tsx'
import { ScopesBadge } from '../../components/ScopesBadge.tsx'
import { TableSkeleton } from '../../components/Skeletons.tsx'
import { StatusIndicator } from '../../components/StatusIndicator.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  OrganizationTokenScope as zOrganizationTokenScope,
  SiteCreateOrganizationTokenInput as zSiteCreateOrganizationTokenInput,
} from '../../generated/site-orval/forms.ts'
import type { SiteCreateOrganizationTokenInput } from '../../generated/site-orval/models.ts'
import {
  getSiteOrganizationTokensCreateMutationKey,
  getSiteOrganizationTokensListSuspenseQueryOptions,
  useSiteOrganizationTokensCreate,
  useSiteOrganizationTokensRevoke,
} from '../../generated/site-orval/site-organizations/site-organizations.ts'
import { useDeleteResource } from '../../hooks/useDeleteResource.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as organizationRoute } from '../../routes/organizations/$organizationId/route.tsx'
import { Route as listRoute } from '../../routes/organizations/$organizationId/tokens.tsx'
import { Route as newRoute } from '../../routes/organizations/$organizationId/tokens/new.tsx'
import { browserTimeZone, nextDay, startOfDay } from '../../utils/datetime.ts'

function TokensTable({ organizationId }: { organizationId: string }) {
  const { t } = useTranslation()
  const { formatDate } = useFormat()
  const actionFeedback = useMutationFeedback()
  const listOptions = getSiteOrganizationTokensListSuspenseQueryOptions(organizationId)
  const { data: tokens } = useSuspenseQuery(listOptions)
  const revokeMutation = useSiteOrganizationTokensRevoke({
    mutation: {
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.organization.tokens.revokeError),
        ),
    },
  })
  const revoke = useDeleteResource({
    title: t(($) => $.organization.tokens.revokeConfirmTitle),
    consequence: t(($) => $.organization.tokens.revokeConfirmDescription),
    confirmLabel: t(($) => $.settings.tokens.revoke),
    remove: (tokenId) => revokeMutation.mutate({ organizationId, tokenId }),
  })

  return (
    <DataTable
      searchPlaceholder={t(($) => $.table.searchName)}
      refreshQueryKey={listOptions.queryKey}
      rowClick="none"
      data={tokens}
      getRowId={(token) => token.id}
      columns={[
        { accessorKey: 'name', header: t(($) => $.settings.tokens.nameLabel) },
        {
          accessorKey: 'scopes',
          header: t(($) => $.settings.tokens.scopesLabel),
          cell: ({ row: { original: token } }) => <ScopesBadge scopes={token.scopes} />,
        },
        {
          accessorKey: 'createdAt',
          header: t(($) => $.settings.tokens.created),
          cell: ({ row: { original: token } }) => formatDate(token.createdAt),
        },
        {
          accessorKey: 'expiresAt',
          header: t(($) => $.settings.tokens.expires),
          cell: ({ row: { original: token } }) =>
            token.expiresAt ? formatDate(token.expiresAt) : t(($) => $.settings.tokens.never),
        },
        {
          accessorKey: 'lastUsedAt',
          header: t(($) => $.organization.tokens.lastUsed),
          cell: ({ row: { original: token } }) =>
            token.lastUsedAt
              ? formatDate(token.lastUsedAt)
              : t(($) => $.organization.tokens.neverUsed),
        },
        {
          id: 'actions',
          header: '',
          // A revoked token shows its status here, wider than the grid's 80px actions column.
          meta: { align: 'end' },
          cell: ({ row: { original: token } }) =>
            token.revokedAt ? (
              <StatusIndicator type="stopped">
                {t(($) => $.settings.tokens.revoked)}
              </StatusIndicator>
            ) : (
              <RowActionsMenu>
                <Menu.Item
                  leftSection={<Icon icon={IconBan} />}
                  onClick={() => revoke(token.id, { typedName: token.name })}
                >
                  {t(($) => $.settings.tokens.revoke)}
                </Menu.Item>
              </RowActionsMenu>
            ),
        },
      ]}
      emptyState={
        <EmptyState title={t(($) => $.organization.tokens.empty)}>
          <EmptyState.Actions>
            <EmptyAddLink
              label={t(($) => $.organization.tokens.add)}
              to={newRoute.to}
              params={{ organizationId }}
              search
            />
          </EmptyState.Actions>
        </EmptyState>
      }
    />
  )
}

// The Organization's tokens (ADR 0412), for its Owners, with the Organization's id, which a script
// that uses one needs.
export function OrganizationTokensPage() {
  const { t } = useTranslation()
  const { organizationId } = organizationRoute.useParams()

  return (
    <Stack>
      <PageHeader title={t(($) => $.organization.tokens.title)}>
        <AddButtonLink
          label={t(($) => $.organization.tokens.add)}
          to={newRoute.to}
          params={{ organizationId }}
          search
        />
      </PageHeader>
      <Text variant="description" c="dimmed" size="sm">
        {t(($) => $.organization.tokens.description)}
      </Text>
      <CopyField
        label={t(($) => $.organization.tokens.organizationId)}
        value={organizationId}
        maw={320}
      />
      <QueryBoundary
        fallback={<TableSkeleton />}
        errorTitle={t(($) => $.organization.tokens.loadError)}
      >
        <TokensTable organizationId={organizationId} />
      </QueryBoundary>
      <AgentConnections organizationId={organizationId} />
      <Outlet />
    </Stack>
  )
}

interface TokenValues {
  name: string
  scopes: SiteCreateOrganizationTokenInput['scopes']
  // The last day the token works, on the browser's calendar; null for no expiry.
  expiresOn: string | null
}

const blankToken: TokenValues = { name: '', scopes: [], expiresOn: null }

const tokenCreate = zSiteCreateOrganizationTokenInput
  .pick({ name: true, scopes: true })
  .extend({ expiresOn: z.string().nullable() })

// TokenCreate mints a token with the values chosen and hands its secret on, shown once.
function TokenCreate({
  organizationId,
  onCreated,
}: {
  organizationId: string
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
  const mutation = useSiteOrganizationTokensCreate({
    mutation: {
      onSuccess: (data) => onCreated(data.token),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.organization.tokens.createError),
          form,
        ),
    },
  })
  async function save({ name, scopes, expiresOn }: TokenValues) {
    // The token works through the day picked, so it expires where the next one begins.
    const expiresAt = expiresOn ? startOfDay(nextDay(expiresOn), browserTimeZone()) : null
    await mutation.mutateAsync({ organizationId, data: { name, scopes, expiresAt } })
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
              options={zOrganizationTokenScope.options}
            />
          )}
        </form.AppField>
        <form.AppField name="expiresOn">
          {(field) => (
            <field.DateField
              label={t(($) => $.organization.tokens.expiresOn)}
              description={t(($) => $.organization.tokens.expiresOnDescription)}
              minDate={new Date()}
              clearable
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

// NewOrganizationTokenModal is the form of a new token over the list, then its secret in the form's
// place, at an address of its own (ADR 0348).
export function NewOrganizationTokenModal() {
  const { t } = useTranslation()
  const { organizationId } = newRoute.useParams()
  const [secret, setSecret] = useState<string | null>(null)
  // The secret is shown once, so the dialog stays until the create is answered.
  const pending = useIsMutating({ mutationKey: getSiteOrganizationTokensCreateMutationKey() }) > 0
  return (
    <RoutedDialog
      list={listRoute.to}
      title={t(($) => $.organization.tokens.add)}
      pending={pending}
      sent={secret !== null}
    >
      {() =>
        secret ? (
          <OneTimeSecret title={t(($) => $.organization.tokens.secretNotice)} value={secret} />
        ) : (
          <TokenCreate organizationId={organizationId} onCreated={setSecret} />
        )
      }
    </RoutedDialog>
  )
}

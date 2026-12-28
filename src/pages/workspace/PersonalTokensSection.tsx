import { Box, Button, EmptyState, Group, Modal, Radio, Stack, Text } from '@mantine/core'
import { useIsMutating, useQuery, useSuspenseQuery } from '@tanstack/react-query'
import { useLocation } from '@tanstack/react-router'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../components/DataTable.tsx'
import { OneTimeSecret } from '../../components/OneTimeSecret.tsx'
import { AddButtonLink, EmptyAddLink, PageHeader } from '../../components/PageHeader.tsx'
import { ProofGate, ProofPasswordField } from '../../components/ProofGate.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { RoutedDialog } from '../../components/RoutedDialog.tsx'
import { ScopePickerField } from '../../components/ScopePicker.tsx'
import { ScopesBadge } from '../../components/ScopesBadge.tsx'
import { TableSkeleton } from '../../components/Skeletons.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import { SiteCreatePersonalTokenInput as zSiteCreatePersonalTokenInput } from '../../generated/site-orval/forms.ts'
import type {
  SiteCreatePersonalTokenInput,
  SiteWorkspaceResource,
} from '../../generated/site-orval/models.ts'
import { getSitePasskeysListSuspenseQueryOptions } from '../../generated/site-orval/site-passkeys/site-passkeys.ts'
import {
  getSitePersonalTokensListSuspenseQueryOptions,
  getSitePersonalTokensGrantableScopesQueryOptions,
  getSitePersonalTokensCreateMutationKey,
  useSitePersonalTokensCreate,
  useSitePersonalTokensDelete,
} from '../../generated/site-orval/site-personal-tokens/site-personal-tokens.ts'
import { useDeleteResource } from '../../hooks/useDeleteResource.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as listRoute } from '../../routes/workspaces/$workspaceId/settings/api-keys.tsx'
import { Route as newRoute } from '../../routes/workspaces/$workspaceId/settings/api-keys/personal-tokens/new.tsx'
import { RevokeAllCredentials } from './RevokeAllCredentials.tsx'

// The lifetimes the mint form offers, in days; null mints a token that never expires.
const LIFETIMES = [null, 30, 90, 365] as const

// A radio group holds strings: an option's value is its lifetime written out, and 'never' is the
// null the contract takes for a token without an expiry.
const lifetimeOption = (days: number | null) => String(days ?? 'never')

// PersonalTokensTable lists the tokens; the section's boundary shows the load and its failure.
function PersonalTokensTable({
  workspaceId,
  onRevoke,
}: {
  workspaceId: string
  onRevoke: (id: string, name: string) => void
}) {
  const { formatDate } = useFormat()
  const { t } = useTranslation()
  const listOptions = getSitePersonalTokensListSuspenseQueryOptions(workspaceId)
  const records = useSuspenseQuery(listOptions).data

  return (
    <DataTable
      refreshQueryKey={listOptions.queryKey}
      rowClick="none"
      data={records}
      columns={[
        {
          accessorKey: 'name',
          header: t(($) => $.settings.personalTokens.nameLabel),
        },
        {
          id: 'userName',
          header: t(($) => $.settings.personalTokens.user),
          accessorFn: (record) => `${record.userName} (${record.userEmail})`,
        },
        {
          accessorKey: 'scopes',
          header: t(($) => $.settings.personalTokens.scopes),
          cell: ({ row: { original: record } }) => <ScopesBadge scopes={record.scopes} />,
        },
        {
          accessorKey: 'createdAt',
          header: t(($) => $.settings.personalTokens.created),
          cell: ({ row: { original: record } }) => formatDate(record.createdAt),
        },
        {
          accessorKey: 'expiresAt',
          header: t(($) => $.settings.personalTokens.expires),
          cell: ({ row: { original: record } }) =>
            record.expiresAt
              ? formatDate(record.expiresAt)
              : t(($) => $.settings.personalTokens.never),
        },
        {
          id: 'actions',
          header: '',
          // A text button, wider than the grid's 80px actions column.
          meta: { align: 'end' },
          cell: ({ row: { original: record } }) => (
            <Button
              size="compact-sm"
              variant="subtle"
              onClick={() => onRevoke(record.id, record.name)}
              aria-label={t(($) => $.settings.personalTokens.revokeLabel, { name: record.name })}
            >
              {t(($) => $.settings.personalTokens.revoke)}
            </Button>
          ),
        },
      ]}
      emptyState={
        <EmptyState title={t(($) => $.settings.personalTokens.empty)}>
          <EmptyState.Actions>
            <EmptyAddLink
              label={t(($) => $.settings.personalTokens.add)}
              to={newRoute.to}
              params={{ workspaceId }}
              search
            />
          </EmptyState.Actions>
        </EmptyState>
      }
    />
  )
}

const blankPersonalToken: SiteCreatePersonalTokenInput = {
  name: '',
  scopes: [],
  // A year, unless the User chooses otherwise; "never" stays a choice (ADR 0382).
  lifetimeDays: 365,
  currentPassword: '',
}

// PersonalTokenCreate mints a token of the caller's own with the values as chosen: the server
// trims the name and sets the expiry the lifetime gives (ADR 0206). It offers only the scopes the
// server says the caller's Role may grant.
function PersonalTokenCreate({
  passwordless,
  workspaceId,
  onCreated,
}: {
  passwordless: boolean
  workspaceId: string
  onCreated: (secret: string) => void
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const grantable = useQuery(getSitePersonalTokensGrantableScopesQueryOptions(workspaceId))
  const form = useAppForm({
    defaultValues: blankPersonalToken,
    validators: {
      onDynamic: zSiteCreatePersonalTokenInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const mutation = useSitePersonalTokensCreate({
    mutation: {
      onSuccess: (data) => onCreated(data.token),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.personalTokens.createError),
          form,
        ),
    },
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(body: SiteCreatePersonalTokenInput) {
    await mutation.mutateAsync({ workspaceId, data: body })
  }

  return (
    <SaveForm form={form} pending={mutation.isPending}>
      <Stack>
        <form.AppField name="name">
          {(field) => (
            <field.TextField
              label={t(($) => $.settings.personalTokens.nameLabel)}
              withAsterisk
              data-autofocus
            />
          )}
        </form.AppField>
        <form.AppField name="lifetimeDays">
          {(field) => (
            <field.RadioGroupOfField
              label={t(($) => $.settings.personalTokens.expires)}
              withBlockChildren
              toOption={lifetimeOption}
              fromOption={(option) =>
                LIFETIMES.find((days) => lifetimeOption(days) === option) ?? null
              }
            >
              <Stack gap="xs">
                {LIFETIMES.map((days) => (
                  <Radio
                    key={lifetimeOption(days)}
                    value={lifetimeOption(days)}
                    label={
                      days === null
                        ? t(($) => $.settings.personalTokens.never)
                        : t(($) => $.settings.personalTokens.inDays, { count: days })
                    }
                  />
                ))}
              </Stack>
            </field.RadioGroupOfField>
          )}
        </form.AppField>
        {grantable.isLoading ? <TableSkeleton /> : null}
        <form.AppField name="scopes">
          {() => (
            <ScopePickerField
              label={t(($) => $.settings.personalTokens.scopes)}
              options={grantable.data ?? []}
            />
          )}
        </form.AppField>
        <form.AppField name="currentPassword">
          {() => <ProofPasswordField passwordless={passwordless} />}
        </form.AppField>
        <Modal.Footer px={0} py="xs">
          <Button type="submit" loading={mutation.isPending} fullWidth>
            {t(($) => $.settings.personalTokens.create)}
          </Button>
        </Modal.Footer>
      </Stack>
      <form.AppForm>
        <form.LeaveGuard message={t(($) => $.leave.message)} pending={mutation.isPending} />
      </form.AppForm>
    </SaveForm>
  )
}

// PersonalTokensSection lists the Personal tokens the caller may see (their own, or everyone's with
// members:manage, which the server decides) and mints one of the caller's own (ADR 0061). Under its
// header a line says whose a Personal token is and when it ends (ADR 0220).
export function PersonalTokensSection({ workspace }: { workspace: SiteWorkspaceResource }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const workspaceId = workspace.id

  const revokeMutation = useSitePersonalTokensDelete({
    mutation: {
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.personalTokens.revokeError),
        ),
    },
  })
  const revoke = useDeleteResource({
    title: t(($) => $.settings.personalTokens.revokeConfirmTitle),
    consequence: t(($) => $.settings.personalTokens.revokeConfirmDescription),
    confirmLabel: t(($) => $.settings.personalTokens.revoke),
    remove: (id) => revokeMutation.mutate({ workspaceId, personalTokenId: id }),
  })

  return (
    <Box>
      <PageHeader order={2} title={t(($) => $.settings.personalTokens.title)}>
        <Group gap="xs">
          <RevokeAllCredentials />
          <AddButtonLink
            variant="default"
            label={t(($) => $.settings.personalTokens.add)}
            to={newRoute.to}
            params={{ workspaceId }}
            search
          />
        </Group>
      </PageHeader>
      <Text variant="description" c="dimmed" size="sm" mb="sm">
        {t(($) => $.settings.personalTokens.whose)}
      </Text>
      <QueryBoundary
        fallback={<TableSkeleton />}
        errorTitle={t(($) => $.settings.personalTokens.loadError)}
      >
        <PersonalTokensTable
          workspaceId={workspaceId}
          onRevoke={(id, name) => revoke(id, { typedName: name })}
        />
      </QueryBoundary>
    </Box>
  )
}

// ProvenPersonalTokenCreate is the form behind the proof of identity minting a token takes (ADR
// 0382), as adding a Passkey does: a provider sign-in lands back on this dialog.
function ProvenPersonalTokenCreate(props: {
  workspaceId: string
  onCreated: (secret: string) => void
}) {
  const { t } = useTranslation()
  const href = useLocation({ select: (location) => location.href })
  const standing = useSuspenseQuery(getSitePasskeysListSuspenseQueryOptions()).data

  return (
    <ProofGate
      standing={standing}
      hint={t(($) => $.settings.personalTokens.providerLoginHint)}
      returnTo={href}
    >
      {(passwordless) => <PersonalTokenCreate passwordless={passwordless} {...props} />}
    </ProofGate>
  )
}

// NewPersonalTokenModal is the form of a new Personal token over the page, at an address of its own
// (ADR 0348). Any member may mint one of their own, as its Add is offered to all, so it asks no
// Permission. The secret is its own state, never the address or the history.
export function NewPersonalTokenModal() {
  const { t } = useTranslation()
  const { workspaceId } = newRoute.useParams()
  const [secret, setSecret] = useState<string | null>(null)
  // The secret is shown once, so the dialog stays until the create is answered.
  const pending = useIsMutating({ mutationKey: getSitePersonalTokensCreateMutationKey() }) > 0
  return (
    <RoutedDialog
      list={listRoute.to}
      title={t(($) => $.settings.personalTokens.create)}
      pending={pending}
      sent={secret !== null}
    >
      {() =>
        secret ? (
          <OneTimeSecret title={t(($) => $.settings.personalTokens.secretNotice)} value={secret} />
        ) : (
          <QueryBoundary
            fallback={<TableSkeleton />}
            errorTitle={t(($) => $.settings.personalTokens.createError)}
          >
            <ProvenPersonalTokenCreate workspaceId={workspaceId} onCreated={setSecret} />
          </QueryBoundary>
        )
      }
    </RoutedDialog>
  )
}

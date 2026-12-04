import { Box, Button, EmptyState, Modal, Select, Stack } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { useQuery, useSuspenseQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../components/DataTable.tsx'
import { AddButton, PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { ScopesBadge } from '../../components/ScopesBadge.tsx'
import { TableSkeleton } from '../../components/Skeletons.tsx'
import { TableRefresh } from '../../components/TableRefresh.tsx'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { showFieldErrors } from '../../forms/showFieldErrors.ts'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  sitePersonalTokensCreateMutation,
  sitePersonalTokensDeleteMutation,
  sitePersonalTokensGrantableScopesOptions,
  sitePersonalTokensListOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type {
  SiteCreatePersonalTokenInput,
  SiteWorkspaceResource,
} from '../../generated/site/types.gen.ts'
import { zSiteCreatePersonalTokenInput } from '../../generated/site/zod.gen.ts'
import { useDeleteResource } from '../../hooks/useDeleteResource.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import type { FieldColumn } from '../../utils/tableColumns.ts'
import { OneTimeSecret } from './OneTimeSecret.tsx'
import { ScopePicker } from './ScopePicker.tsx'

// The lifetimes the mint form offers, in days; null mints a token that never expires.
const LIFETIMES = [null, 30, 90, 365] as const

// PersonalTokensTable lists the tokens; the section's boundary shows the load and its failure.
function PersonalTokensTable({
  workspaceId,
  onRevoke,
}: {
  workspaceId: string
  onRevoke: (record: { id: string; name: string }) => void
}) {
  const { formatDate } = useFormat()
  const { t } = useTranslation()
  const records = useSuspenseQuery(sitePersonalTokensListOptions({ path: { workspaceId } })).data

  return (
    <DataTable
      minHeight={records.length === 0 ? 160 : 0}
      withTableBorder
      records={records}
      idAccessor="id"
      columns={[
        {
          accessor: 'name',
          title: t(($) => $.settings.personalTokens.nameLabel),
        } satisfies FieldColumn<(typeof records)[number]>,
        {
          accessor: 'userName',
          title: t(($) => $.settings.personalTokens.user),
          render: (record) => `${record.userName} (${record.userEmail})`,
        },
        {
          accessor: 'scopes',
          title: t(($) => $.settings.personalTokens.scopes),
          render: (record) => <ScopesBadge scopes={record.scopes} />,
        },
        {
          accessor: 'createdAt',
          title: t(($) => $.settings.personalTokens.created),
          render: (record) => formatDate(record.createdAt),
        },
        {
          accessor: 'expiresAt',
          title: t(($) => $.settings.personalTokens.expires),
          render: (record) =>
            record.expiresAt
              ? formatDate(record.expiresAt)
              : t(($) => $.settings.personalTokens.never),
        },
        {
          accessor: 'actions',
          title: '',
          textAlign: 'right',
          render: (record) => (
            <Button
              size="xs"
              variant="subtle"
              color="red"
              onClick={() => onRevoke(record)}
              aria-label={t(($) => $.settings.personalTokens.revokeLabel, { name: record.name })}
            >
              {t(($) => $.settings.personalTokens.revoke)}
            </Button>
          ),
        },
      ]}
      emptyState={<EmptyState title={t(($) => $.settings.personalTokens.empty)} />}
    />
  )
}

const blankPersonalToken: SiteCreatePersonalTokenInput = {
  name: '',
  scopes: [],
  lifetimeDays: null,
}

// PersonalTokenCreate mints a token of the caller's own with the values as chosen: the server
// trims the name and sets the expiry the lifetime gives (ADR 0206). It offers only the scopes the
// server says the caller's Role may grant.
function PersonalTokenCreate({
  workspaceId,
  onCreated,
}: {
  workspaceId: string
  onCreated: (secret: string) => void
}) {
  const { t } = useTranslation()
  const grantable = useQuery(sitePersonalTokensGrantableScopesOptions({ path: { workspaceId } }))
  const form = useAppForm({
    defaultValues: blankPersonalToken,
    validators: { onChange: zSiteCreatePersonalTokenInput },
    onSubmit: ({ value }) => save(value),
  })
  const mutation = useResourceMutation({
    mutation: sitePersonalTokensCreateMutation(),
    errorTitle: t(($) => $.settings.personalTokens.createError),
    form: { showFieldErrors: (error) => showFieldErrors(form, error) },
    onDone: (data) => onCreated(data.token),
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  function save(body: SiteCreatePersonalTokenInput) {
    mutation.mutate({ path: { workspaceId }, body })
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
        <form.Field name="lifetimeDays">
          {(field) => (
            // Mantine's Select holds strings: an option's value is its lifetime written out, and
            // 'never' is the null the contract takes for a token without an expiry.
            <Select
              label={t(($) => $.settings.personalTokens.expires)}
              allowDeselect={false}
              data={LIFETIMES.map((days) => ({
                value: String(days ?? 'never'),
                label:
                  days === null
                    ? t(($) => $.settings.personalTokens.never)
                    : t(($) => $.settings.personalTokens.inDays, { count: days }),
              }))}
              value={String(field.state.value ?? 'never')}
              onChange={(value) =>
                field.handleChange(LIFETIMES.find((days) => String(days) === value) ?? null)
              }
            />
          )}
        </form.Field>
        {grantable.isLoading ? <TableSkeleton /> : null}
        <form.Field name="scopes">
          {(field) => (
            <ScopePicker
              label={t(($) => $.settings.personalTokens.scopes)}
              options={grantable.data ?? []}
              value={field.state.value}
              onChange={field.handleChange}
            />
          )}
        </form.Field>
        <Button type="submit" loading={mutation.isPending}>
          {t(($) => $.settings.personalTokens.create)}
        </Button>
      </Stack>
    </SaveForm>
  )
}

// PersonalTokensSection lists the Personal tokens the caller may see (their own, or everyone's with
// members:manage, which the server decides) and mints one of the caller's own (ADR 0061).
export function PersonalTokensSection({ workspace }: { workspace: SiteWorkspaceResource }) {
  const { t } = useTranslation()
  const workspaceId = workspace.id
  const [newSecret, setNewSecret] = useState<string | null>(null)
  const [createOpened, { open: openCreate, close }] = useDisclosure(false)
  const closeCreate = () => {
    close()
    setNewSecret(null)
  }

  const revoke = useDeleteResource({
    mutation: sitePersonalTokensDeleteMutation(),
    workspaceId,
    errorTitle: t(($) => $.settings.personalTokens.revokeError),
    title: t(($) => $.settings.personalTokens.revokeConfirmTitle),
    consequence: t(($) => $.settings.personalTokens.revokeConfirmDescription),
    confirmLabel: t(($) => $.settings.personalTokens.revoke),
  })
  const onRevoke = ({ id, name }: { id: string; name: string }) => revoke(id, name)

  return (
    <Box>
      <PageHeader order={4} title={t(($) => $.settings.personalTokens.title)}>
        <AddButton label={t(($) => $.settings.personalTokens.add)} onClick={openCreate} />
      </PageHeader>
      <Stack>
        <TableRefresh
          queryKey={sitePersonalTokensListOptions({ path: { workspaceId } }).queryKey}
        />
        <QueryBoundary
          fallback={<TableSkeleton />}
          errorTitle={t(($) => $.settings.personalTokens.loadError)}
        >
          <PersonalTokensTable workspaceId={workspaceId} onRevoke={onRevoke} />
        </QueryBoundary>
      </Stack>
      <Modal
        opened={createOpened}
        onClose={closeCreate}
        title={t(($) => $.settings.personalTokens.create)}
      >
        {newSecret ? (
          <OneTimeSecret
            title={t(($) => $.settings.personalTokens.secretNotice)}
            value={newSecret}
          />
        ) : (
          <PersonalTokenCreate workspaceId={workspaceId} onCreated={setNewSecret} />
        )}
      </Modal>
    </Box>
  )
}

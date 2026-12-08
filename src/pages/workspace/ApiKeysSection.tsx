import { Box, EmptyState, Badge, Button, Menu, Modal, Stack } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { IconBan, IconPencil } from '@tabler/icons-react'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../components/DataTable.tsx'
import { AddButton, PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { ScopesBadge } from '../../components/ScopesBadge.tsx'
import { TableSkeleton } from '../../components/Skeletons.tsx'
import { TableRefresh } from '../../components/TableRefresh.tsx'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  siteTokensCreateMutation,
  siteTokensDeleteMutation,
  siteTokensListOptions,
  siteTokensUpdateMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteCreateTokenInput, SiteUpdateTokenInput } from '../../generated/site/types.gen.ts'
import {
  zApiTokenScope,
  zSiteCreateTokenInput,
  zSiteUpdateTokenInput,
} from '../../generated/site/zod.gen.ts'
import { useDeleteResource } from '../../hooks/useDeleteResource.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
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
  const records = useSuspenseQuery(siteTokensListOptions({ path: { workspaceId } })).data

  return (
    <DataTable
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
          // A revoked key shows its badge here, wider than the grid's 80px actions column.
          meta: { align: 'end' },
          cell: ({ row: { original: record } }) => {
            if (record.revokedAt) {
              return (
                <Badge color="red" variant="light">
                  {t(($) => $.settings.tokens.revoked)}
                </Badge>
              )
            }
            if (!canManage) {
              return null
            }
            return (
              <RowActionsMenu>
                <Menu.Item leftSection={<IconPencil size={16} />} onClick={() => onRename(record)}>
                  {t(($) => $.settings.tokens.rename)}
                </Menu.Item>
                <Menu.Item
                  leftSection={<IconBan size={16} />}
                  color="red"
                  onClick={() => onRevoke(record)}
                >
                  {t(($) => $.settings.tokens.revoke)}
                </Menu.Item>
              </RowActionsMenu>
            )
          },
        },
      ]}
      emptyState={<EmptyState title={t(($) => $.settings.tokens.empty)} />}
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
  const { t } = useTranslation()
  const form = useAppForm({
    defaultValues: { name: token.name },
    validators: { onChange: zSiteUpdateTokenInput },
    onSubmit: ({ value }) => save(value),
  })
  const mutation = useResourceMutation({
    mutation: siteTokensUpdateMutation(),
    errorTitle: t(($) => $.settings.tokens.renameError),
    form,
    onDone,
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  function save(body: SiteUpdateTokenInput) {
    mutation.mutate({ path: { workspaceId, id: token.id }, body })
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
  const { t } = useTranslation()
  const form = useAppForm({
    defaultValues: blankToken,
    validators: { onChange: tokenCreate },
    onSubmit: ({ value }) => save(value),
  })
  const mutation = useResourceMutation({
    mutation: siteTokensCreateMutation(),
    errorTitle: t(($) => $.settings.tokens.createError),
    form,
    onDone: (data) => onCreated(data.token),
  })
  function save(body: TokenValues) {
    mutation.mutate({ path: { workspaceId }, body })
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
    </SaveForm>
  )
}

// ApiKeysSection lists the API tokens to every member; creating, renaming and revoking one is
// offered only with `canManage` (tokens:manage), as the API refuses everyone else. On a page that
// opens with this list (API access), the page's own header holds Add and opens the create modal
// through `create`; the section then draws no header of its own, so a second title does not sit
// under the page's (docs/standards/ui.md, "Page header").
export function ApiKeysSection({
  workspaceId,
  canManage,
  create,
}: {
  workspaceId: string
  canManage: boolean
  create?: { opened: boolean; close: () => void }
}) {
  const { t } = useTranslation()
  const [renaming, setRenaming] = useState<{ id: string; name: string } | null>(null)
  const [newSecret, setNewSecret] = useState<string | null>(null)
  const [ownOpened, { open: openCreate, close: closeOwn }] = useDisclosure(false)
  const { opened: createOpened, close } = create ?? { opened: ownOpened, close: closeOwn }
  const closeCreate = () => {
    close()
    setNewSecret(null)
  }

  const revoke = useDeleteResource({
    mutation: siteTokensDeleteMutation(),
    workspaceId,
    errorTitle: t(($) => $.settings.tokens.revokeError),
    title: t(($) => $.settings.tokens.revokeConfirmTitle),
    consequence: t(($) => $.settings.tokens.revokeConfirmDescription),
  })
  const onRevoke = ({ id, name }: { id: string; name: string }) => revoke(id, name)

  return (
    <Box>
      {create ? null : (
        <PageHeader order={4} title={t(($) => $.settings.tokens.title)}>
          {canManage ? (
            <AddButton label={t(($) => $.settings.tokens.add)} onClick={openCreate} />
          ) : null}
        </PageHeader>
      )}

      <Stack>
        <TableRefresh queryKey={siteTokensListOptions({ path: { workspaceId } }).queryKey} />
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
      </Stack>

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
      <Modal opened={createOpened} onClose={closeCreate} title={t(($) => $.settings.tokens.create)}>
        {newSecret ? (
          <OneTimeSecret title={t(($) => $.settings.tokens.secretNotice)} value={newSecret} />
        ) : (
          <TokenCreate workspaceId={workspaceId} onCreated={setNewSecret} />
        )}
      </Modal>
    </Box>
  )
}

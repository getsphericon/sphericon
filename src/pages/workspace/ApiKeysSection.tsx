import {
  Box,
  EmptyState,
  Alert,
  Badge,
  Button,
  Code,
  Group,
  Menu,
  Modal,
  Stack,
  TextInput,
} from '@mantine/core'
import { useForm } from '@mantine/form'
import { useDisclosure } from '@mantine/hooks'
import { IconBan, IconPencil } from '@tabler/icons-react'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { CopyTextButton } from '../../components/CopyTextButton.tsx'
import { DataTable } from '../../components/DataTable.tsx'
import { AddButton, PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { ScopesBadge } from '../../components/ScopesBadge.tsx'
import { TableSkeleton } from '../../components/Skeletons.tsx'
import { TableRefresh } from '../../components/TableRefresh.tsx'
import {
  siteTokensCreateMutation,
  siteTokensDeleteMutation,
  siteTokensListOptions,
  siteTokensUpdateMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteCreateTokenInput } from '../../generated/site/types.gen.ts'
import { zApiTokenScope } from '../../generated/site/zod.gen.ts'
import { useDeleteResource } from '../../hooks/useDeleteResource.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import type { FieldColumn } from '../../utils/tableColumns.ts'
import { ScopePicker } from './ScopePicker.tsx'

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
      minHeight={records.length === 0 ? 200 : 0}
      withTableBorder
      records={records}
      idAccessor="id"
      columns={[
        { accessor: 'name' } satisfies FieldColumn<(typeof records)[number]>,
        {
          accessor: 'scopes',
          title: t(($) => $.settings.tokens.scopesLabel),
          render: (record) => <ScopesBadge scopes={record.scopes} />,
        },
        {
          accessor: 'createdAt',
          title: t(($) => $.settings.tokens.created),
          render: (record) => formatDate(record.createdAt),
        },
        {
          accessor: 'expiresAt',
          title: t(($) => $.settings.tokens.expires),
          render: (record) =>
            record.expiresAt ? formatDate(record.expiresAt) : t(($) => $.settings.tokens.never),
        },
        {
          accessor: 'actions',
          title: '',
          render: (record) => {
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
              <Group justify="flex-end">
                <RowActionsMenu>
                  <Menu.Item
                    leftSection={<IconPencil size={16} />}
                    onClick={() => onRename(record)}
                  >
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
              </Group>
            )
          },
        },
      ]}
      emptyState={<EmptyState title={t(($) => $.settings.tokens.empty)} />}
    />
  )
}

// ApiKeysSection lists the API tokens to every member; creating, renaming and revoking one is
// offered only with `canManage` (tokens:manage), as the API refuses everyone else.
export function ApiKeysSection({
  workspaceId,
  canManage,
}: {
  workspaceId: string
  canManage: boolean
}) {
  const { t } = useTranslation()
  const [renaming, setRenaming] = useState<{ id: string; name: string } | null>(null)
  const [newSecret, setNewSecret] = useState<string | null>(null)
  const [createOpened, { open: openCreate, close }] = useDisclosure(false)
  const closeCreate = () => {
    close()
    setNewSecret(null)
  }

  const renameForm = useForm({ initialValues: { name: '' } })
  const openRename = (record: { id: string; name: string }) => {
    renameForm.setValues({ name: record.name })
    setRenaming(record)
  }

  const form = useForm<Pick<SiteCreateTokenInput, 'name' | 'scopes'>>({
    initialValues: { name: '', scopes: [] },
  })

  const createMutation = useResourceMutation({
    mutation: siteTokensCreateMutation(),
    errorTitle: t(($) => $.settings.tokens.createError),
    forbiddenMessage: t(($) => $.settings.tokens.forbidden),
    onDone: (data) => {
      setNewSecret(data.token)
      form.reset()
    },
  })

  const renameMutation = useResourceMutation({
    mutation: siteTokensUpdateMutation(),
    errorTitle: t(($) => $.settings.tokens.renameError),
    forbiddenMessage: t(($) => $.settings.tokens.forbidden),
    onDone: () => setRenaming(null),
  })

  const revoke = useDeleteResource({
    mutation: siteTokensDeleteMutation(),
    workspaceId,
    errorTitle: t(($) => $.settings.tokens.revokeError),
    forbiddenMessage: t(($) => $.settings.tokens.forbidden),
    title: t(($) => $.settings.tokens.revokeConfirmTitle),
    consequence: t(($) => $.settings.tokens.revokeConfirmDescription),
  })
  const onRevoke = ({ id, name }: { id: string; name: string }) => revoke(id, name)

  return (
    <Box>
      <PageHeader
        order={4}
        title={t(($) => $.settings.tokens.title)}
        add={
          canManage ? (
            <AddButton label={t(($) => $.settings.tokens.add)} onClick={openCreate} />
          ) : null
        }
      />

      <Stack>
        <TableRefresh queryKey={siteTokensListOptions({ path: { workspaceId } }).queryKey} />
        <QueryBoundary
          fallback={<TableSkeleton />}
          errorTitle={t(($) => $.settings.tokens.loadError)}
        >
          <ApiKeysTable
            workspaceId={workspaceId}
            canManage={canManage}
            onRename={openRename}
            onRevoke={onRevoke}
          />
        </QueryBoundary>
      </Stack>

      <Modal
        opened={renaming !== null}
        onClose={() => setRenaming(null)}
        title={t(($) => $.settings.tokens.rename)}
      >
        <form
          onSubmit={renameForm.onSubmit((values) => {
            if (renaming) {
              renameMutation.mutate({
                path: { workspaceId, id: renaming.id },
                body: { name: values.name.trim() },
              })
            }
          })}
        >
          <Stack>
            <TextInput
              label={t(($) => $.settings.tokens.nameLabel)}
              required
              data-autofocus
              {...renameForm.getInputProps('name')}
            />
            <Button type="submit" loading={renameMutation.isPending}>
              {t(($) => $.actions.save)}
            </Button>
          </Stack>
        </form>
      </Modal>
      <Modal opened={createOpened} onClose={closeCreate} title={t(($) => $.settings.tokens.create)}>
        {newSecret ? (
          <Alert color="yellow" title={t(($) => $.settings.tokens.secretNotice)}>
            <Group align="center" gap="sm" wrap="nowrap">
              <Code>{newSecret}</Code>
              <CopyTextButton value={newSecret} size="compact-xs" />
            </Group>
          </Alert>
        ) : (
          <form
            onSubmit={form.onSubmit((values) =>
              createMutation.mutate({
                path: { workspaceId },
                body: { name: values.name.trim(), scopes: values.scopes },
              }),
            )}
          >
            <Stack>
              <TextInput
                label={t(($) => $.settings.tokens.nameLabel)}
                required
                data-autofocus
                {...form.getInputProps('name')}
              />
              <ScopePicker
                label={t(($) => $.settings.tokens.scopesLabel)}
                options={SCOPE_OPTIONS}
                value={form.values.scopes}
                onChange={(scopes) => form.setFieldValue('scopes', scopes)}
              />
              <Button type="submit" loading={createMutation.isPending}>
                {t(($) => $.settings.tokens.create)}
              </Button>
            </Stack>
          </form>
        )}
      </Modal>
    </Box>
  )
}

import { EmptyState, Button, Menu, Modal, Stack } from '@mantine/core'
import { DataGrid } from '@mantine/data-grid'
import { IconListDetails, IconRefresh, IconTrash } from '@tabler/icons-react'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../components/DataTable.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { RowButton } from '../../components/RowLink.tsx'
import { TableSkeleton } from '../../components/Skeletons.tsx'
import { useRouteGridQuery } from '../../components/useGridQuery.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  siteSendingDomainsCreateMutation,
  siteSendingDomainsDeleteMutation,
  siteSendingDomainsListOptions,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type {
  CreateSendingDomainInput,
  SendingDomainResource,
} from '../../generated/site/types.gen.ts'
import { zCreateSendingDomainInput } from '../../generated/site/zod.gen.ts'
import { useDeleteResource } from '../../hooks/useDeleteResource.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { useVerifySendingDomain } from '../../hooks/useVerifySendingDomain.ts'
import { Route as listRoute } from '../../routes/workspaces/$workspaceId/settings/domains.tsx'
import { serverPage } from '../../utils/serverPage.ts'
import { SendingDomainRecordsModal } from './SendingDomainRecordsModal.tsx'
import { SendingDomainStatus } from './SendingDomainStatus.tsx'

// SendingDomainsTable lists the domains with the records of the one opened; the section's boundary
// shows the load and its failure. A deleted domain is not listed.
function SendingDomainsTable({
  workspaceId,
  canEdit,
  selected,
  onShowRecords,
  onCloseRecords,
  onVerified,
  verifying,
  onVerify,
  onDelete,
}: {
  workspaceId: string
  canEdit: boolean
  selected: SendingDomainResource | null
  onShowRecords: (record: SendingDomainResource) => void
  onCloseRecords: () => void
  onVerified: (domain: SendingDomainResource) => void
  verifying: boolean
  onVerify: (id: string) => void
  onDelete: (record: SendingDomainResource) => void
}) {
  const { t } = useTranslation()
  const grid = useRouteGridQuery(listRoute.useSearch())
  const list = siteSendingDomainsListOptions({
    path: { workspaceId },
    ...(Object.keys(grid.query).length > 0 && { query: grid.query }),
  })
  const page = useSuspenseQuery(list).data
  const records = page.items
  const recordsDomain =
    records.find((record) => record.id === selected?.id) ?? selected ?? undefined

  return (
    <>
      <DataTable
        searchPlaceholder={t(($) => $.table.searchDomain)}
        refreshQueryKey={list.queryKey}
        options={{ ...grid.options, ...serverPage(page, grid.setPage) }}
        striped
        withColumnBorders
        tableLayout="auto"
        textOverflow="wrap"
        attributes={{ table: { 'aria-label': t(($) => $.settings.sendingDomains.title) } }}
        rowClick={{ open: (record) => onShowRecords(record) }}
        data={records}
        emptyState={<EmptyState title={t(($) => $.settings.sendingDomains.empty)} />}
        columns={[
          {
            accessorKey: 'domain',
            header: t(($) => $.settings.sendingDomains.domainLabel),
            cell: ({ row: { original: record } }) => (
              <RowButton onClick={() => onShowRecords(record)}>{record.domain}</RowButton>
            ),
          },
          {
            accessorKey: 'verified',
            header: t(($) => $.settings.sendingDomains.statusColumn),
            cell: ({ row: { original: record } }) => <SendingDomainStatus record={record} />,
          },
          {
            id: 'actions',
            header: '',
            meta: { type: 'actions' },
            cell: ({ row: { original: record } }) => {
              if (!canEdit) {
                return null
              }
              return (
                <RowActionsMenu>
                  <Menu.Item
                    leftSection={<IconListDetails size={16} />}
                    onClick={() => onShowRecords(record)}
                  >
                    {t(($) => $.settings.sendingDomains.showRecords)}
                  </Menu.Item>
                  <Menu.Item
                    leftSection={<IconRefresh size={16} />}
                    disabled={verifying}
                    onClick={() => onVerify(record.id)}
                  >
                    {t(($) => $.settings.sendingDomains.verify)}
                  </Menu.Item>
                  <Menu.Item
                    leftSection={<IconTrash size={16} />}
                    color="red"
                    onClick={() => onDelete(record)}
                  >
                    {t(($) => $.actions.delete)}
                  </Menu.Item>
                </RowActionsMenu>
              )
            },
          },
        ]}
      >
        {page.totalPages > 1 && <DataGrid.Footer withPageSize={false} />}
      </DataTable>

      <SendingDomainRecordsModal
        workspaceId={workspaceId}
        record={recordsDomain}
        onClose={onCloseRecords}
        canVerify={canEdit}
        onVerified={onVerified}
      />
    </>
  )
}

export function SendingDomainsSection({
  workspaceId,
  canEdit,
  create,
}: {
  workspaceId: string
  canEdit: boolean
  create: { opened: boolean; close: () => void }
}) {
  const { t } = useTranslation()
  const [selected, setSelected] = useState<SendingDomainResource | null>(null)

  const verifyMutation = useVerifySendingDomain()

  // A deleted domain is never restored: the person types the domain to confirm.
  const deleteDomain = useDeleteResource({
    mutation: siteSendingDomainsDeleteMutation(),
    workspaceId,
    successMessage: t(($) => $.settings.sendingDomains.deleted),
    errorTitle: t(($) => $.settings.sendingDomains.deleteError),
    consequence: t(($) => $.settings.sendingDomains.deleteConsequence),
  })

  return (
    <>
      <QueryBoundary
        fallback={<TableSkeleton />}
        errorTitle={t(($) => $.settings.sendingDomains.loadError)}
      >
        <SendingDomainsTable
          workspaceId={workspaceId}
          canEdit={canEdit}
          selected={selected}
          onShowRecords={setSelected}
          onCloseRecords={() => setSelected(null)}
          onVerified={(updated) =>
            setSelected((current) => (current?.id === updated.id ? updated : current))
          }
          verifying={verifyMutation.isPending}
          onVerify={(id) => verifyMutation.mutate({ path: { workspaceId, id } })}
          onDelete={(record) => deleteDomain(record.id, record.domain)}
        />
      </QueryBoundary>

      <Modal
        opened={create.opened}
        onClose={create.close}
        title={t(($) => $.settings.sendingDomains.create)}
      >
        <SendingDomainAdd
          workspaceId={workspaceId}
          onCreated={(created) => {
            create.close()
            setSelected(created)
          }}
        />
      </Modal>
    </>
  )
}

// SendingDomainAdd adds a domain, sent as typed: the server trims and canonicalizes it (ADR 0206).
// The records to publish open once it is added.
function SendingDomainAdd({
  workspaceId,
  onCreated,
}: {
  workspaceId: string
  onCreated: (created: SendingDomainResource) => void
}) {
  const { t } = useTranslation()
  const form = useAppForm({
    defaultValues: { domain: '' },
    validators: { onChange: zCreateSendingDomainInput },
    onSubmit: ({ value }) => save(value),
  })
  const mutation = useResourceMutation({
    mutation: siteSendingDomainsCreateMutation(),
    successMessage: t(($) => $.settings.sendingDomains.saved),
    errorTitle: t(($) => $.settings.sendingDomains.createError),
    form,
    onDone: onCreated,
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  function save(body: CreateSendingDomainInput) {
    mutation.mutate({ path: { workspaceId }, body })
  }

  return (
    <SaveForm form={form} pending={mutation.isPending}>
      <Stack>
        <form.AppField name="domain">
          {(field) => (
            <field.TextField
              label={t(($) => $.settings.sendingDomains.domainLabel)}
              placeholder="mail.example.com"
              withAsterisk
              data-autofocus
            />
          )}
        </form.AppField>
        <Button type="submit" loading={mutation.isPending}>
          {t(($) => $.settings.sendingDomains.create)}
        </Button>
      </Stack>
    </SaveForm>
  )
}

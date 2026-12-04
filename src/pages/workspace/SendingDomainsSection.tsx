import { Box, EmptyState, Button, Group, Menu, Modal, Stack } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { IconListDetails, IconRefresh, IconTrash } from '@tabler/icons-react'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { DataTable } from '../../components/DataTable.tsx'
import { AddButton, PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { TableSkeleton } from '../../components/Skeletons.tsx'
import { TableRefresh } from '../../components/TableRefresh.tsx'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { showFieldErrors } from '../../forms/showFieldErrors.ts'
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
import type { FieldColumn } from '../../utils/tableColumns.ts'
import { SendingDomainRecordsModal } from './SendingDomainRecordsModal.tsx'
import { SendingDomainStatus } from './SendingDomainStatus.tsx'

// SendingDomainsTable lists the domains with the records of the one opened; the section's boundary
// shows the load and its failure. A deleted domain is not listed.
function SendingDomainsTable({
  workspaceId,
  canEdit,
  recordsId,
  onShowRecords,
  onCloseRecords,
  verifying,
  onVerify,
  onDelete,
}: {
  workspaceId: string
  canEdit: boolean
  recordsId: string | null
  onShowRecords: (id: string) => void
  onCloseRecords: () => void
  verifying: boolean
  onVerify: (id: string) => void
  onDelete: (record: SendingDomainResource) => void
}) {
  const { t } = useTranslation()
  const records = useSuspenseQuery(siteSendingDomainsListOptions({ path: { workspaceId } })).data
    .items
  const recordsDomain = records.find((record) => record.id === recordsId)

  return (
    <>
      <DataTable
        minHeight={records.length === 0 ? 200 : 0}
        withTableBorder
        highlightOnHover
        onRowClick={({ record }) => onShowRecords(record.id)}
        records={records}
        idAccessor="id"
        emptyState={<EmptyState title={t(($) => $.settings.sendingDomains.empty)} />}
        columns={[
          { accessor: 'domain' } satisfies FieldColumn<(typeof records)[number]>,
          {
            accessor: 'verified',
            title: t(($) => $.settings.sendingDomains.statusColumn),
            render: (record) => <SendingDomainStatus record={record} />,
          },
          {
            accessor: 'actions',
            title: '',
            textAlign: 'right',
            render: (record) => {
              if (!canEdit) {
                return null
              }
              return (
                <Group justify="flex-end">
                  <RowActionsMenu>
                    <Menu.Item
                      leftSection={<IconListDetails size={16} />}
                      onClick={() => onShowRecords(record.id)}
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
                </Group>
              )
            },
          },
        ]}
      />

      <SendingDomainRecordsModal
        workspaceId={workspaceId}
        record={recordsDomain}
        onClose={onCloseRecords}
        canVerify={canEdit}
      />
    </>
  )
}

export function SendingDomainsSection({
  workspaceId,
  canEdit,
}: {
  workspaceId: string
  canEdit: boolean
}) {
  const { t } = useTranslation()
  const [addOpened, { open: openAdd, close: closeAdd }] = useDisclosure(false)
  const [recordsId, setRecordsId] = useState<string | null>(null)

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
    <Box>
      <PageHeader order={4} title={t(($) => $.settings.sendingDomains.title)}>
        {canEdit ? (
          <AddButton label={t(($) => $.settings.sendingDomains.create)} onClick={openAdd} />
        ) : null}
      </PageHeader>

      <Stack>
        <TableRefresh
          queryKey={siteSendingDomainsListOptions({ path: { workspaceId } }).queryKey}
        />
        <QueryBoundary
          fallback={<TableSkeleton />}
          errorTitle={t(($) => $.settings.sendingDomains.loadError)}
        >
          <SendingDomainsTable
            workspaceId={workspaceId}
            canEdit={canEdit}
            recordsId={recordsId}
            onShowRecords={setRecordsId}
            onCloseRecords={() => setRecordsId(null)}
            verifying={verifyMutation.isPending}
            onVerify={(id) => verifyMutation.mutate({ path: { workspaceId, id } })}
            onDelete={(record) => deleteDomain(record.id, record.domain)}
          />
        </QueryBoundary>
      </Stack>

      <Modal
        opened={addOpened}
        onClose={closeAdd}
        title={t(($) => $.settings.sendingDomains.create)}
      >
        <SendingDomainAdd
          workspaceId={workspaceId}
          onCreated={(created) => {
            closeAdd()
            setRecordsId(created.id)
          }}
        />
      </Modal>
    </Box>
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
    form: { showFieldErrors: (error) => showFieldErrors(form, error) },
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

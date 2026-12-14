import { Button, Menu, Modal, Stack } from '@mantine/core'
import { DataGrid } from '@mantine/data-grid'
import { IconListDetails, IconMailForward, IconRefresh, IconTrash } from '@tabler/icons-react'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { PagedTable } from '../../components/PagedTable.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { RowButton } from '../../components/RowLink.tsx'
import { TableSkeleton } from '../../components/Skeletons.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  siteSendingDomainsCreateMutation,
  siteSendingDomainsDeleteMutation,
  siteSendingDomainsUpdateMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type {
  CreateSendingDomainInput,
  SendingDomainResource,
  UpdateSiteSendingDomainInput,
} from '../../generated/site/types.gen.ts'
import {
  zCreateSendingDomainInput,
  zUpdateSiteSendingDomainInput,
} from '../../generated/site/zod.gen.ts'
import { useDeleteResource } from '../../hooks/useDeleteResource.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { useVerifySendingDomain } from '../../hooks/useVerifySendingDomain.ts'
import { Route as listRoute } from '../../routes/workspaces/$workspaceId/settings/domains.tsx'
import { withPage } from '../../searchSchemas.ts'
import { sendingDomainsListQuery } from '../../utils/listQueries.ts'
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
  onEditReplyTo,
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
  onEditReplyTo: (record: SendingDomainResource) => void
  onDelete: (record: SendingDomainResource) => void
}) {
  const { t } = useTranslation()
  const search = listRoute.useSearch()
  const pageNavigate = listRoute.useNavigate()
  const list = sendingDomainsListQuery(workspaceId, search)
  // The opened domain's records are read from the list as it is now (a check changes them).
  const domains = useSuspenseQuery(list).data
  const records = domains.items
  const recordsDomain =
    records.find((record) => record.id === selected?.id) ?? selected ?? undefined

  return (
    <>
      <PagedTable
        onPageChange={(next) => void pageNavigate({ search: withPage(next) })}
        options={list}
        search={search}
        searchField={<DataGrid.GlobalFilter placeholder={t(($) => $.table.searchDomain)} />}
        loadErrorTitle={t(($) => $.settings.sendingDomains.loadError)}
        collection={t(($) => $.settings.sendingDomains.title)}
        empty={{ title: t(($) => $.settings.sendingDomains.empty) }}
        rowClick={{ open: (record) => onShowRecords(record) }}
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
            accessorKey: 'defaultReplyTo',
            header: t(($) => $.settings.sendingDomains.replyToColumn),
            cell: ({ row: { original: record } }) =>
              record.defaultReplyTo ?? t(($) => $.settings.sendingDomains.replyToNone),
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
                    leftSection={<IconMailForward size={16} />}
                    onClick={() => onEditReplyTo(record)}
                  >
                    {t(($) => $.settings.sendingDomains.editReplyTo)}
                  </Menu.Item>
                  <Menu.Item leftSection={<IconTrash size={16} />} onClick={() => onDelete(record)}>
                    {t(($) => $.actions.delete)}
                  </Menu.Item>
                </RowActionsMenu>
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
  const [replyToOf, setReplyToOf] = useState<SendingDomainResource | null>(null)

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
          onEditReplyTo={setReplyToOf}
          onDelete={(record) => deleteDomain(record.id, record.domain)}
        />
      </QueryBoundary>

      <Modal
        opened={replyToOf !== null}
        onClose={() => setReplyToOf(null)}
        title={t(($) => $.settings.sendingDomains.editReplyTo)}
      >
        {replyToOf ? (
          <SendingDomainReplyToForm
            key={replyToOf.id}
            workspaceId={workspaceId}
            record={replyToOf}
            onDone={() => setReplyToOf(null)}
          />
        ) : null}
      </Modal>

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

// What a new domain starts from: no default reply-to.
const createDefaults: CreateSendingDomainInput = { domain: '', defaultReplyTo: null }

// What the reply-to form starts from: the resource as /site reads it.
function replyToDefaults(record: SendingDomainResource): UpdateSiteSendingDomainInput {
  return { defaultReplyTo: record.defaultReplyTo }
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
    defaultValues: createDefaults,
    validators: {
      onDynamic: zCreateSendingDomainInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const mutation = useResourceMutation({
    mutation: siteSendingDomainsCreateMutation(),
    successMessage: t(($) => $.settings.sendingDomains.saved),
    errorTitle: t(($) => $.settings.sendingDomains.createError),
    form,
    onDone: onCreated,
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(body: CreateSendingDomainInput) {
    await mutation.mutateAsync({ path: { workspaceId }, body })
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
        <form.AppField name="defaultReplyTo">
          {(field) => (
            <field.NullableTextField
              label={t(($) => $.settings.sendingDomains.replyToLabel)}
              description={t(($) => $.settings.sendingDomains.replyToHint)}
              placeholder="help@example.com"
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

// SendingDomainReplyToForm edits the domain's default Reply-To; a blank clears it. It never touches
// the domain's verification (ADR 0257).
function SendingDomainReplyToForm({
  workspaceId,
  record,
  onDone,
}: {
  workspaceId: string
  record: SendingDomainResource
  onDone: () => void
}) {
  const { t } = useTranslation()
  const form = useAppForm({
    defaultValues: replyToDefaults(record),
    validators: {
      onDynamic: zUpdateSiteSendingDomainInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const mutation = useResourceMutation({
    mutation: siteSendingDomainsUpdateMutation(),
    successMessage: t(($) => $.settings.sendingDomains.replyToSaved),
    errorTitle: t(($) => $.settings.sendingDomains.replyToError),
    form,
    onDone,
  })
  async function save(body: UpdateSiteSendingDomainInput) {
    await mutation.mutateAsync({ path: { workspaceId, id: record.id }, body })
  }

  return (
    <SaveForm form={form} pending={mutation.isPending}>
      <Stack>
        <form.AppField name="defaultReplyTo">
          {(field) => (
            <field.NullableTextField
              label={t(($) => $.settings.sendingDomains.replyToLabel)}
              description={t(($) => $.settings.sendingDomains.replyToHint)}
              placeholder="help@example.com"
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

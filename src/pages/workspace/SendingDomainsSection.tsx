import { Button, Menu, Modal, Stack, Text, createSafeContext } from '@mantine/core'
import { DataGrid } from '@mantine/data-grid'
import { IconListDetails, IconPencil, IconRefresh, IconTrash } from '@tabler/icons-react'
import { useSuspenseQuery } from '@tanstack/react-query'
import { Outlet } from '@tanstack/react-router'
import { uniq } from 'es-toolkit'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { Icon } from '../../components/Icon.tsx'
import { PagedTable } from '../../components/PagedTable.tsx'
import { EmptyAddLink } from '../../components/PageHeader.tsx'
import { ReadOnlyValue } from '../../components/ReadOnlyValue.tsx'
import { RoutedDialog } from '../../components/RoutedDialog.tsx'
import { RowActionsMenu } from '../../components/RowActionsMenu.tsx'
import { RowButton } from '../../components/RowLink.tsx'
import { SendingDomainRecordsModal } from '../../components/sending-domains/SendingDomainRecordsModal.tsx'
import { SendingDomainStatus } from '../../components/sending-domains/SendingDomainStatus.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  CreateSendingDomainInput as zCreateSendingDomainInput,
  UpdateSiteSendingDomainInput as zUpdateSiteSendingDomainInput,
} from '../../generated/site-orval/forms.ts'
import type {
  CreateSendingDomainInput,
  SendingDomainResource,
  UpdateSiteSendingDomainInput,
} from '../../generated/site-orval/models.ts'
import {
  useSiteSendingDomainsDelete,
  useSiteSendingDomainsCreate,
  useSiteSendingDomainsUpdate,
  getSiteSendingDomainsListQueryOptions,
} from '../../generated/site-orval/site-sending-domains/site-sending-domains.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { useVerifySendingDomain } from '../../hooks/useVerifySendingDomain.ts'
import { Route as listRoute } from '../../routes/workspaces/$workspaceId/settings/domains.tsx'
import { Route as newRoute } from '../../routes/workspaces/$workspaceId/settings/domains/new.tsx'
import { withPage } from '../../searchSchemas.ts'
import { sendingDomainsListParams } from '../../utils/listParams.ts'
import { can } from '../../utils/permissions.ts'
import { workspaceOptions } from '../../utils/workspace.ts'

// SendingDomainsTable lists the kept domains and opens the selected domain's detail.
function SendingDomainsTable({
  workspaceId,
  canEdit,
  selected,
  onShowRecords,
  onCloseRecords,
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
  verifying: boolean
  onVerify: (id: string) => void
  onEditReplyTo: (record: SendingDomainResource) => void
  onDelete: (record: SendingDomainResource) => void
}) {
  const { t } = useTranslation()
  const search = listRoute.useSearch()
  const pageNavigate = listRoute.useNavigate()
  const list = getSiteSendingDomainsListQueryOptions(workspaceId, sendingDomainsListParams(search))

  return (
    <>
      <PagedTable
        onPageChange={(next) => void pageNavigate({ search: withPage(next) })}
        options={list}
        search={search}
        searchField={<DataGrid.GlobalFilter placeholder={t(($) => $.table.searchDomain)} />}
        loadErrorTitle={t(($) => $.settings.sendingDomains.loadError)}
        collection={t(($) => $.settings.sendingDomains.title)}
        showToolbarTitle={false}
        empty={{
          title: t(($) => $.settings.sendingDomains.empty),
          action: canEdit && (
            <EmptyAddLink
              label={t(($) => $.settings.sendingDomains.create)}
              to={newRoute.to}
              params={{ workspaceId }}
              search
            />
          ),
        }}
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
            cell: ({ row: { original: record } }) => record.defaultReplyTo ?? '-',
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
                    leftSection={<Icon icon={IconListDetails} />}
                    onClick={() => onShowRecords(record)}
                  >
                    {t(($) => $.settings.sendingDomains.showRecords)}
                  </Menu.Item>
                  <Menu.Item
                    leftSection={<Icon icon={IconPencil} />}
                    onClick={() => onEditReplyTo(record)}
                  >
                    {t(($) => $.settings.sendingDomains.editReplyTo)}
                  </Menu.Item>
                  <Menu.Item
                    leftSection={<Icon icon={IconRefresh} />}
                    disabled={verifying}
                    onClick={() => onVerify(record.id)}
                  >
                    {t(($) => $.settings.sendingDomains.verify)}
                  </Menu.Item>
                  <Menu.Item
                    leftSection={<Icon icon={IconTrash} />}
                    onClick={() => onDelete(record)}
                  >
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
        record={selected}
        onClose={onCloseRecords}
        canVerify={canEdit}
      />
    </>
  )
}

// DeleteConsequence says what the delete does and which DNS records to remove after it: the app never
// touches the customer's DNS, and a deleted domain no longer shows its records (ADR 0097).
// A custom MAIL FROM is set at SES (ADR 0184), so its records go only with that setting; Integrations
// on one SES account share it, and it is named once.
function DeleteConsequence({ record }: { record: SendingDomainResource }) {
  const { t } = useTranslation()
  const mailFromDomains = uniq(
    record.envelopes.flatMap((envelope) => (envelope.mailFrom ? [envelope.mailFrom.domain] : [])),
  )
  return (
    <Stack gap="xs">
      <Text size="sm">{t(($) => $.settings.sendingDomains.deleteConsequence)}</Text>
      <Text size="sm">{t(($) => $.settings.sendingDomains.deleteDkimRecord)}</Text>
      <ReadOnlyValue
        value={record.dkimRecord.host}
        copyLabel={t(($) => $.settings.copyValue, { value: record.dkimRecord.host })}
      />
      {mailFromDomains.length > 0 && (
        <>
          <Text size="sm">{t(($) => $.settings.sendingDomains.deleteMailFromRecords)}</Text>
          {mailFromDomains.map((domain) => (
            <ReadOnlyValue
              key={domain}
              value={domain}
              copyLabel={t(($) => $.settings.copyValue, { value: domain })}
            />
          ))}
        </>
      )}
      <Text size="sm">{t(($) => $.settings.sendingDomains.deleteKeepRecords)}</Text>
    </Stack>
  )
}

// The list's dialog of a new domain is its child route: what it adds, the list shows.
const [ShowRecordsContext, useShowRecords] = createSafeContext<
  (result: SendingDomainResource) => void
>('a dialog that hands on its result is mounted without its list')

export function SendingDomainsSection({
  workspaceId,
  canEdit,
}: {
  workspaceId: string
  canEdit: boolean
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const [selected, setSelected] = useState<SendingDomainResource | null>(null)
  const [editingReplyTo, setReplyToOf] = useState<SendingDomainResource | null>(null)

  const verifyMutation = useVerifySendingDomain()

  const confirmDelete = useConfirmation()
  const deletion = useSiteSendingDomainsDelete({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.settings.sendingDomains.deleted)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.sendingDomains.deleteError),
        ),
    },
  })
  // A deleted domain is never restored: the person types the domain to confirm. The consequence names
  // the domain's own records, so it is set per delete, which useDeleteResource does not do.
  const deleteDomain = (record: SendingDomainResource) =>
    confirmDelete({
      description: <DeleteConsequence record={record} />,
      typedName: record.domain,
      onConfirm: () => deletion.mutate({ workspaceId, sendingDomainId: record.id }),
    })

  return (
    <>
      <SendingDomainsTable
        workspaceId={workspaceId}
        canEdit={canEdit}
        selected={selected}
        onShowRecords={setSelected}
        onCloseRecords={() => setSelected(null)}
        verifying={verifyMutation.isPending}
        onVerify={(id) => verifyMutation.mutate({ workspaceId, sendingDomainId: id })}
        onEditReplyTo={setReplyToOf}
        onDelete={deleteDomain}
      />

      <Modal
        opened={editingReplyTo !== null}
        onClose={() => setReplyToOf(null)}
        title={t(($) => $.settings.sendingDomains.editReplyTo)}
      >
        {editingReplyTo ? (
          <SendingDomainReplyToForm
            key={editingReplyTo.id}
            workspaceId={workspaceId}
            record={editingReplyTo}
            onDone={() => setReplyToOf(null)}
          />
        ) : null}
      </Modal>

      <ShowRecordsContext value={setSelected}>
        <Outlet />
      </ShowRecordsContext>
    </>
  )
}

// NewSendingDomainModal is the form of a new domain over the list, at an address of its own
// (ADR 0348).
export function NewSendingDomainModal() {
  const { t } = useTranslation()
  const { workspaceId } = newRoute.useParams()
  const { data: workspace } = useSuspenseQuery(workspaceOptions(workspaceId))
  const showRecords = useShowRecords()
  return (
    <RoutedDialog
      list={listRoute.to}
      title={t(($) => $.settings.sendingDomains.create)}
      allowed={can(workspace, 'sending_domains:manage')}
    >
      {(close) => (
        <SendingDomainAdd
          workspaceId={workspaceId}
          onCreated={(created) => {
            close({ replace: true })
            showRecords(created)
          }}
        />
      )}
    </RoutedDialog>
  )
}

// The label, hint and placeholder of the default Reply-To input, the same in the add and the edit form.
function useReplyToFieldProps() {
  const { t } = useTranslation()
  return {
    label: t(($) => $.settings.sendingDomains.replyToLabel),
    description: t(($) => $.settings.sendingDomains.replyToHint),
    placeholder: 'help@example.com',
  }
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
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const replyToProps = useReplyToFieldProps()
  const form = useAppForm({
    defaultValues: createDefaults,
    validators: {
      onDynamic: zCreateSendingDomainInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const mutation = useSiteSendingDomainsCreate({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.settings.sendingDomains.saved)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.sendingDomains.createError),
          form,
        ),
    },
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(body: CreateSendingDomainInput) {
    // Not run once the dialog is gone (docs/architecture/frontend.md, "A routed dialog").
    await mutation.mutateAsync({ workspaceId, data: body }, { onSuccess: onCreated })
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
          {(field) => <field.NullableTextField {...replyToProps} />}
        </form.AppField>
        <Button type="submit" loading={mutation.isPending}>
          {t(($) => $.settings.sendingDomains.create)}
        </Button>
      </Stack>
      <form.AppForm>
        <form.LeaveGuard message={t(($) => $.leave.message)} pending={mutation.isPending} />
      </form.AppForm>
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
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const replyToProps = useReplyToFieldProps()
  const form = useAppForm({
    defaultValues: replyToDefaults(record),
    validators: {
      onDynamic: zUpdateSiteSendingDomainInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const mutation = useSiteSendingDomainsUpdate({
    mutation: {
      onSuccess: () => {
        actionFeedback.success(t(($) => $.settings.sendingDomains.replyToSaved))
        return onDone()
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.sendingDomains.replyToError),
          form,
        ),
    },
  })
  async function save(body: UpdateSiteSendingDomainInput) {
    await mutation.mutateAsync({ workspaceId, sendingDomainId: record.id, data: body })
  }

  return (
    <SaveForm form={form} pending={mutation.isPending}>
      <Stack>
        <form.AppField name="defaultReplyTo">
          {(field) => <field.NullableTextField {...replyToProps} data-autofocus />}
        </form.AppField>
        <Button type="submit" loading={mutation.isPending}>
          {t(($) => $.actions.save)}
        </Button>
      </Stack>
    </SaveForm>
  )
}

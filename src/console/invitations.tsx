import {
  Badge,
  Button,
  EmptyState,
  Group,
  Menu,
  Modal,
  Stack,
  Text,
  createSafeContext,
} from '@mantine/core'
import { useIsMutating, useSuspenseQuery } from '@tanstack/react-query'
import { Outlet } from '@tanstack/react-router'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { CopyField } from '../components/CopyField.tsx'
import { DataTable } from '../components/DataTable.tsx'
import { AddButtonLink, EmptyAddLink, PageHeader } from '../components/PageHeader.tsx'
import { QueryBoundary } from '../components/QueryBoundary.tsx'
import { RoutedDialog } from '../components/RoutedDialog.tsx'
import { RowActionsMenu } from '../components/RowActionsMenu.tsx'
import { TableSkeleton } from '../components/Skeletons.tsx'
import { StatusIndicator } from '../components/StatusIndicator.tsx'
import type { StatusType } from '../components/StatusIndicator.tsx'
import { refusedBy } from '../forms/refusals.ts'
import type { Refused } from '../forms/refusals.ts'
import { SaveForm } from '../forms/SaveForm.tsx'
import { submitForm } from '../forms/submitForm.ts'
import { useAppForm } from '../forms/useAppForm.ts'
import { StaffInvitationInput as zStaffInvitationInput } from '../generated/staff-orval/forms.ts'
import { StaffInvitationDeliveryState, StaffPermission } from '../generated/staff-orval/models.ts'
import type {
  StaffInvitationInput,
  StaffInvitationIssued,
  StaffInvitationResource,
} from '../generated/staff-orval/models.ts'
import {
  getStaffInvitationsCreateMutationKey,
  getStaffInvitationsListSuspenseQueryOptions,
  useStaffInvitationsCreate,
  useStaffInvitationsCancel,
  useStaffInvitationsReissue,
} from '../generated/staff-orval/staff-invitations/staff-invitations.ts'
import { useConfirmation } from '../hooks/useConfirmation.tsx'
import { useMutationFeedback } from '../hooks/useMutationFeedback.ts'
import { Route as newRoute } from '../routes/console/_authed/invitations.new.tsx'
import { Route as listRoute } from '../routes/console/_authed/invitations.tsx'
import { formatDateTime } from './format.ts'
import { useStaffAccess } from './useStaffAccess.ts'
import { useStaffPermissionLabel } from './useStaffPermissionLabel.ts'
import { useStaffTOTPRetry } from './useStaffTOTPRetry.tsx'

const blankInvitation: StaffInvitationInput = { email: '', permissions: [] }

// `onIssued` shows the link even to a person who has left the dialog for the list; `onSent`, which
// closes the dialog, does not run once it is gone.
function InviteStaff({
  onIssued,
  onSent,
}: {
  onIssued: (issued: StaffInvitationIssued) => void
  onSent: () => void
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const can = useStaffAccess()
  const label = useStaffPermissionLabel()
  const totp = useStaffTOTPRetry()
  const form = useAppForm({
    defaultValues: blankInvitation,
    validators: {
      onDynamic: zStaffInvitationInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, issue(value)),
    },
  })
  const create = useStaffInvitationsCreate({
    mutation: {
      gcTime: 0,
      onSuccess: onIssued,
      onError: (error) => {
        if (!totp.handleError(error, () => void submitForm(form))) {
          actionFeedback.error(
            error,
            t(($) => $.console.invitations.createError),
            form,
          )
        }
      },
    },
  })
  async function issue(body: StaffInvitationInput) {
    await create.mutateAsync({ data: body }, { onSuccess: onSent })
  }

  return (
    <>
      <SaveForm form={form} pending={create.isPending}>
        <Stack>
          <form.AppField name="email">
            {(field) => (
              <field.TextField label={t(($) => $.console.login.emailLabel)} type="email" required />
            )}
          </form.AppField>
          {can(StaffPermission.staff_grantsgrant) && (
            <form.AppField name="permissions">
              {(field) => (
                <field.MultiSelectField
                  label={t(($) => $.console.invitations.permissions)}
                  data={Object.values(StaffPermission)
                    .filter((permission) => can(permission))
                    .map((permission) => ({
                      label: label(permission),
                      value: permission,
                    }))}
                  searchable
                />
              )}
            </form.AppField>
          )}
          <Group justify="flex-end">
            <Button type="submit" loading={create.isPending}>
              {t(($) => $.console.invitations.invite)}
            </Button>
          </Group>
        </Stack>
        <form.AppForm>
          <form.LeaveGuard message={t(($) => $.leave.message)} pending={create.isPending} />
        </form.AppForm>
      </SaveForm>
      {totp.dialog}
    </>
  )
}

function InvitationTable({ onIssued }: { onIssued: (issued: StaffInvitationIssued) => void }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const listOptions = getStaffInvitationsListSuspenseQueryOptions()
  const { data, isFetching } = useSuspenseQuery({
    ...listOptions,
    refetchInterval: ({ state }) =>
      state.data?.items.some(
        ({ deliveryState, expiresAt }) =>
          (deliveryState === StaffInvitationDeliveryState.queued ||
            deliveryState === StaffInvitationDeliveryState.failed) &&
          Date.parse(expiresAt) > Date.now(),
      )
        ? 5000
        : false,
  })
  const deliveryLabels = {
    copy: { label: t(($) => $.console.invitations.delivery.copy), type: 'notStarted' },
    queued: { label: t(($) => $.console.invitations.delivery.queued), type: 'pending' },
    sent: { label: t(($) => $.console.invitations.delivery.sent), type: 'success' },
    failed: {
      label: t(($) => $.console.invitations.delivery.failed),
      type: 'error',
      details: [t(($) => $.console.invitations.delivery.failedDescription)],
    },
  } satisfies Record<
    StaffInvitationDeliveryState,
    {
      label: string
      type: StatusType
      details?: string[]
    }
  >
  const can = useStaffAccess()
  const label = useStaffPermissionLabel()
  const ask = useConfirmation()
  const totp = useStaffTOTPRetry()
  const cancel = useStaffInvitationsCancel({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.console.invitations.canceled)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.console.invitations.cancelError),
        ),
    },
  })
  const reissue = useStaffInvitationsReissue({
    mutation: {
      gcTime: 0,
      onSuccess: onIssued,
      onError: (error, variables) => {
        if (!totp.handleError(error, () => reissue.mutate(variables))) {
          actionFeedback.error(
            error,
            t(($) => $.console.invitations.reissueError),
          )
        }
      },
    },
  })

  function cancelInvitation(invitation: StaffInvitationResource) {
    ask({
      title: t(($) => $.console.invitations.cancelTitle),
      description: t(($) => $.console.invitations.cancelDescription, { email: invitation.email }),
      confirmLabel: t(($) => $.console.invitations.cancel),
      onConfirm: () => cancel.mutate({ invitationId: invitation.id }),
    })
  }

  function reissueInvitation(invitation: StaffInvitationResource) {
    ask({
      title: t(($) => $.console.invitations.reissueTitle),
      description: t(($) => $.console.invitations.reissueDescription, { email: invitation.email }),
      confirmLabel: t(($) => $.console.invitations.reissue),
      onConfirm: () => reissue.mutate({ invitationId: invitation.id }),
    })
  }

  const canCancel = can(StaffPermission.staff_invitationscancel)
  const canReissue = (invitation: StaffInvitationResource) =>
    can(StaffPermission.staff_invitationscreate) &&
    (invitation.permissions.length === 0 ||
      (can(StaffPermission.staff_grantsgrant) &&
        invitation.permissions.every((permission) => can(permission))))

  return (
    <>
      <DataTable
        refreshQueryKey={listOptions.queryKey}
        withTableBorder
        loading={isFetching}
        loadingVariant="bar"
        data={data.items}
        rowClick="none"
        getRowId={(invitation) => invitation.id}
        columns={[
          { accessorKey: 'email', header: t(($) => $.console.login.emailLabel) },
          {
            id: 'delivery',
            header: t(($) => $.console.invitations.delivery.title),
            cell: ({ row: { original: invitation } }) => {
              const { label: deliveryLabel, ...status } = deliveryLabels[invitation.deliveryState]
              return <StatusIndicator {...status}>{deliveryLabel}</StatusIndicator>
            },
          },
          {
            id: 'permissions',
            header: t(($) => $.console.invitations.permissions),
            cell: ({ row: { original: invitation } }) =>
              invitation.permissions.length > 0 ? (
                <Group gap="xs">
                  {invitation.permissions.map((permission) => (
                    <Badge key={permission} variant="light">
                      {label(permission)}
                    </Badge>
                  ))}
                </Group>
              ) : (
                t(($) => $.console.invitations.noPermissions)
              ),
          },
          {
            id: 'expiresAt',
            header: t(($) => $.console.invitations.expiresAt),
            cell: ({ row: { original: invitation } }) => formatDateTime(invitation.expiresAt),
          },
          {
            id: 'actions',
            header: t(($) => $.table.actions),
            cell: ({ row: { original: invitation } }) => {
              const reissuable = canReissue(invitation)
              return canCancel || reissuable ? (
                <RowActionsMenu>
                  {reissuable && (
                    <Menu.Item
                      disabled={reissue.isPending}
                      onClick={() => reissueInvitation(invitation)}
                    >
                      {t(($) => $.console.invitations.reissue)}
                    </Menu.Item>
                  )}
                  {canCancel && (
                    <Menu.Item
                      disabled={cancel.isPending}
                      onClick={() => cancelInvitation(invitation)}
                    >
                      {t(($) => $.console.invitations.cancel)}
                    </Menu.Item>
                  )}
                </RowActionsMenu>
              ) : null
            },
          },
        ]}
        emptyState={
          <EmptyState title={t(($) => $.console.invitations.empty)}>
            {can(StaffPermission.staff_invitationscreate) && (
              <EmptyState.Actions>
                <EmptyAddLink
                  label={t(($) => $.console.invitations.invite)}
                  to={newRoute.to}
                  search
                />
              </EmptyState.Actions>
            )}
          </EmptyState>
        }
      />
      {totp.dialog}
    </>
  )
}

// The list shows the link of what its dialog of a new invitation, its child route, issues.
const [ShowIssuedContext, useShowIssued] = createSafeContext<
  (result: StaffInvitationIssued) => void
>('a dialog that hands on its result is mounted without its list')

// NewStaffInvitationModal is the form of a new invitation over the list, at an address of its own
// (ADR 0348).
export function NewStaffInvitationModal() {
  const { t } = useTranslation()
  const can = useStaffAccess()
  const showIssued = useShowIssued()
  // The link is shown once, so the dialog stays until the invitation is answered.
  const pending = useIsMutating({ mutationKey: getStaffInvitationsCreateMutationKey() }) > 0
  return (
    <RoutedDialog
      list={listRoute.to}
      title={t(($) => $.console.invitations.invite)}
      allowed={can(StaffPermission.staff_invitationscreate)}
      missingMessage={t(($) => $.console.missingPermission)}
      pending={pending}
    >
      {(close) => <InviteStaff onIssued={showIssued} onSent={() => close({ replace: true })} />}
    </RoutedDialog>
  )
}

export function ConsoleInvitationsPage() {
  const { t } = useTranslation()
  const can = useStaffAccess()
  const [issued, setIssued] = useState<StaffInvitationIssued>()
  const title = t(($) => $.console.invitations.title)
  return (
    <Stack>
      <PageHeader title={title}>
        {can(StaffPermission.staff_invitationscreate) && (
          <AddButtonLink label={t(($) => $.console.invitations.invite)} to={newRoute.to} search />
        )}
      </PageHeader>
      {can(StaffPermission.staff_invitationsread) && (
        <QueryBoundary
          fallback={<TableSkeleton />}
          errorTitle={t(($) => $.console.invitations.loadError)}
        >
          <InvitationTable onIssued={setIssued} />
        </QueryBoundary>
      )}
      <ShowIssuedContext value={setIssued}>
        <Outlet />
      </ShowIssuedContext>
      <Modal
        opened={issued !== undefined}
        onClose={() => setIssued(undefined)}
        title={t(($) => $.console.invitations.issuedTitle)}
      >
        {issued && (
          <Stack>
            {issued.activationUrl ? (
              <>
                <Text>
                  {t(($) => $.console.invitations.copyDescription, {
                    email: issued.invitation.email,
                  })}
                </Text>
                <CopyField
                  label={t(($) => $.console.invitations.linkLabel)}
                  value={issued.activationUrl}
                />
              </>
            ) : (
              <Text>
                {t(($) => $.console.invitations.emailQueued, { email: issued.invitation.email })}
              </Text>
            )}
          </Stack>
        )}
      </Modal>
    </Stack>
  )
}

import { Alert, Button, Group, Menu, Modal, Stack } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { IconPlayerPause, IconPlayerPlay, IconShield, IconShieldOff } from '@tabler/icons-react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { Icon } from '#core/components/Icon.tsx'
import { RowActionsMenu } from '#core/components/RowActionsMenu.tsx'
import { useChangeNotice } from '#core/console/useChangeNotice.ts'
import { useStaffAccess } from '#core/console/useStaffAccess.ts'
import { FormActions } from '#core/forms/FormActions.tsx'
import { refusedBy } from '#core/forms/refusals.ts'
import type { Refused } from '#core/forms/refusals.ts'
import { SaveForm } from '#core/forms/SaveForm.tsx'
import { useAppForm } from '#core/forms/useAppForm.ts'
import { StaffPermission } from '#core/generated/staff-orval/models.ts'
import { useConfirmation } from '#core/hooks/useConfirmation.tsx'
import { useMutationFeedback } from '#core/hooks/useMutationFeedback.ts'

import { StaffSuspendInput as zStaffSuspendInput } from './generated/staffee-orval/forms.ts'
import type { StaffWorkspaceResource } from './generated/staffee-orval/models.ts'
import {
  useStaffWorkspacesSuspend,
  useStaffWorkspacesUnsuspend,
  useStaffWorkspacesExempt,
  useStaffWorkspacesUnexempt,
} from './generated/staffee-orval/staffmember-workspaces/staffmember-workspaces.ts'

// The reason is sent as typed: the server trims it and refuses one left blank.
function SuspendForm({ workspaceId, onClose }: { workspaceId: string; onClose: () => void }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation('edition')
  const form = useAppForm({
    defaultValues: { reason: '' },
    validators: {
      onDynamic: zStaffSuspendInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const notifyUnchanged = useChangeNotice(
    t(($) => $.workspace.suspend.done),
    t(($) => $.workspace.suspend.unchanged),
  )
  const mutation = useStaffWorkspacesSuspend({
    mutation: {
      onSuccess: (change) => {
        notifyUnchanged(change)
        onClose()
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.workspace.suspend.error),
          form,
        ),
    },
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(body: typeof form.state.values) {
    await mutation.mutateAsync({ workspaceId, data: body })
  }

  return (
    <SaveForm form={form} pending={mutation.isPending}>
      <Stack>
        <Alert color="red" variant="light">
          {t(($) => $.workspace.suspend.warning)}
        </Alert>
        <form.AppField name="reason">
          {(field) => (
            <field.TextareaField
              label={t(($) => $.workspace.suspend.reasonLabel)}
              description={t(($) => $.workspace.suspend.reasonDescription)}
              autosize
              minRows={3}
              withAsterisk
              data-autofocus
            />
          )}
        </form.AppField>
        <FormActions
          onCancel={onClose}
          submitLabel={t(($) => $.workspace.suspend.confirm)}
          loading={mutation.isPending}
        />
      </Stack>
    </SaveForm>
  )
}

// Suspend (reason form, then a red confirm button) or unsuspend (confirmation) one
// Workspace's outbound sending (ADR 0007). Login, the dashboard, API reads and /collect
// are unaffected, so the copy says only that sending stops.
function useSuspensionAction(workspaceId: string, name: string, suspended: boolean) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation('edition')
  const ask = useConfirmation()
  const can = useStaffAccess()
  const allowed = can(
    suspended ? StaffPermission.workspace_sendingresume : StaffPermission.workspace_sendingsuspend,
  )
  const [opened, { open, close }] = useDisclosure(false)
  const notifyUnchanged = useChangeNotice(
    t(($) => $.workspace.unsuspend.done),
    t(($) => $.workspace.unsuspend.unchanged),
  )
  const unsuspend = useStaffWorkspacesUnsuspend({
    mutation: {
      onSuccess: notifyUnchanged,
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.workspace.unsuspend.error),
        ),
    },
  })

  if (suspended) {
    return {
      allowed,
      label: t(($) => $.workspace.unsuspend.button),
      pending: unsuspend.isPending,
      onClick: () =>
        ask({
          title: t(($) => $.workspace.unsuspend.title),
          name,
          description: t(($) => $.workspace.unsuspend.description),
          confirmLabel: t(($) => $.workspace.unsuspend.confirm),
          onConfirm: () => unsuspend.mutate({ workspaceId }),
        }),
      dialog: null,
    }
  }

  return {
    allowed,
    label: t(($) => $.workspace.suspend.button),
    pending: false,
    onClick: open,
    dialog: (
      <Modal opened={opened} onClose={close} title={t(($) => $.workspace.suspend.title)}>
        <SuspendForm workspaceId={workspaceId} onClose={close} />
      </Modal>
    ),
  }
}

function ActionButton({
  allowed,
  label,
  pending,
  onClick,
  dialog,
}: {
  allowed: boolean
  label: string
  pending: boolean
  onClick: () => void
  dialog?: ReactNode
}) {
  if (!allowed) {
    return null
  }

  return (
    <Group mt="md">
      <Button variant="default" loading={pending} onClick={onClick}>
        {label}
      </Button>
      {dialog}
    </Group>
  )
}

export function SuspensionActions({
  workspaceId,
  name,
  suspended,
}: {
  workspaceId: string
  name: string
  suspended: boolean
}) {
  return <ActionButton {...useSuspensionAction(workspaceId, name, suspended)} />
}

// Exempt a Workspace from the abuse detector, or police it again (ADR 0026). An exempt
// Workspace is neither warned nor frozen automatically but can still be suspended by hand.
function useExemptionAction(workspaceId: string, name: string, exempt: boolean) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation('edition')
  const ask = useConfirmation()
  const can = useStaffAccess()
  const copy = exempt
    ? {
        done: t(($) => $.workspace.abuse.unexemptDone),
        button: t(($) => $.workspace.abuse.unexemptButton),
        title: t(($) => $.workspace.abuse.unexemptTitle),
        description: t(($) => $.workspace.abuse.unexemptDescription),
      }
    : {
        done: t(($) => $.workspace.abuse.exemptDone),
        button: t(($) => $.workspace.abuse.exemptButton),
        title: t(($) => $.workspace.abuse.exemptTitle),
        description: t(($) => $.workspace.abuse.exemptDescription),
      }
  const notifyUnchanged = useChangeNotice(
    copy.done,
    t(($) => $.workspace.abuse.unchanged),
  )
  const options = {
    mutation: {
      onSuccess: notifyUnchanged,
      onError: (error: unknown) =>
        actionFeedback.error(
          error,
          t(($) => $.workspace.abuse.error),
        ),
    },
  }
  const exemptMutation = useStaffWorkspacesExempt(options)
  const unexemptMutation = useStaffWorkspacesUnexempt(options)
  const mutation = exempt ? unexemptMutation : exemptMutation

  return {
    allowed: can(StaffPermission.workspace_abusewrite),
    label: copy.button,
    pending: mutation.isPending,
    onClick: () =>
      ask({
        title: copy.title,
        name,
        description: copy.description,
        confirmLabel: copy.button,
        onConfirm: () => mutation.mutate({ workspaceId }),
      }),
  }
}

export function ExemptionAction({
  workspaceId,
  name,
  exempt,
}: {
  workspaceId: string
  name: string
  exempt: boolean
}) {
  return <ActionButton {...useExemptionAction(workspaceId, name, exempt)} />
}

export function WorkspaceActionsMenu({
  record,
  children,
}: {
  record: StaffWorkspaceResource
  children: ReactNode
}) {
  const suspended = Boolean(record.suspension)
  const suspension = useSuspensionAction(record.id, record.name, suspended)
  const exemption = useExemptionAction(record.id, record.name, record.exempt)
  const SuspensionIcon = suspended ? IconPlayerPlay : IconPlayerPause
  const ExemptionIcon = record.exempt ? IconShield : IconShieldOff

  return (
    <>
      <RowActionsMenu>
        {children}
        {suspension.allowed && (
          <Menu.Item
            leftSection={<Icon icon={SuspensionIcon} />}
            disabled={suspension.pending}
            onClick={suspension.onClick}
          >
            {suspension.label}
          </Menu.Item>
        )}
        {exemption.allowed && (
          <Menu.Item
            leftSection={<Icon icon={ExemptionIcon} />}
            disabled={exemption.pending}
            onClick={exemption.onClick}
          >
            {exemption.label}
          </Menu.Item>
        )}
      </RowActionsMenu>
      {suspension.allowed && suspension.dialog}
    </>
  )
}

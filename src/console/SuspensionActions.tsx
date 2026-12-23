import { Alert, Button, Group, Menu, Modal, Stack } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { IconPlayerPause, IconPlayerPlay, IconShield, IconShieldOff } from '@tabler/icons-react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { Icon } from '../components/Icon.tsx'
import { RowActionsMenu } from '../components/RowActionsMenu.tsx'
import { refusedBy } from '../forms/refusals.ts'
import type { Refused } from '../forms/refusals.ts'
import { SaveForm } from '../forms/SaveForm.tsx'
import { useAppForm } from '../forms/useAppForm.ts'
import { StaffPermission } from '../generated/staff-orval/models.ts'
import { StaffSuspendInput as zStaffSuspendInput } from '../generated/staffee-orval/forms.ts'
import type { StaffWorkspaceResource } from '../generated/staffee-orval/models.ts'
import {
  useStaffWorkspacesSuspend,
  useStaffWorkspacesUnsuspend,
  useStaffWorkspacesExempt,
  useStaffWorkspacesUnexempt,
} from '../generated/staffee-orval/staffmember-workspaces/staffmember-workspaces.ts'
import { useConfirmation } from '../hooks/useConfirmation.tsx'
import { useMutationFeedback } from '../hooks/useMutationFeedback.ts'
import { useChangeNotice } from './useChangeNotice.ts'
import { useStaffAccess } from './useStaffAccess.ts'

// The reason is sent as typed: the server trims it and refuses one left blank.
function SuspendForm({ workspaceId, onClose }: { workspaceId: string; onClose: () => void }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const form = useAppForm({
    defaultValues: { reason: '' },
    validators: {
      onDynamic: zStaffSuspendInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const notifyUnchanged = useChangeNotice(
    t(($) => $.console.workspace.suspend.done),
    t(($) => $.console.workspace.suspend.unchanged),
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
          t(($) => $.console.workspace.suspend.error),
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
          {t(($) => $.console.workspace.suspend.warning)}
        </Alert>
        <form.AppField name="reason">
          {(field) => (
            <field.TextareaField
              label={t(($) => $.console.workspace.suspend.reasonLabel)}
              description={t(($) => $.console.workspace.suspend.reasonDescription)}
              autosize
              minRows={3}
              withAsterisk
              data-autofocus
            />
          )}
        </form.AppField>
        <Group justify="flex-end">
          <Button variant="default" onClick={onClose}>
            {t(($) => $.console.workspace.suspend.cancel)}
          </Button>
          <Button type="submit" loading={mutation.isPending}>
            {t(($) => $.console.workspace.suspend.confirm)}
          </Button>
        </Group>
      </Stack>
    </SaveForm>
  )
}

// Suspend (reason form, then a red confirm button) or unsuspend (confirmation) one
// Workspace's outbound sending (ADR 0007). Login, the dashboard, API reads and /collect
// are unaffected, so the copy says only that sending stops.
function useSuspensionAction(workspaceId: string, suspended: boolean) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const ask = useConfirmation()
  const can = useStaffAccess()
  const allowed = can(
    suspended ? StaffPermission.workspace_sendingresume : StaffPermission.workspace_sendingsuspend,
  )
  const [opened, { open, close }] = useDisclosure(false)
  const notifyUnchanged = useChangeNotice(
    t(($) => $.console.workspace.unsuspend.done),
    t(($) => $.console.workspace.unsuspend.unchanged),
  )
  const unsuspend = useStaffWorkspacesUnsuspend({
    mutation: {
      onSuccess: notifyUnchanged,
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.console.workspace.unsuspend.error),
        ),
    },
  })

  if (suspended) {
    return {
      allowed,
      label: t(($) => $.console.workspace.unsuspend.button),
      pending: unsuspend.isPending,
      onClick: () =>
        ask({
          title: t(($) => $.console.workspace.unsuspend.title),
          description: t(($) => $.console.workspace.unsuspend.description),
          confirmLabel: t(($) => $.console.workspace.unsuspend.confirm),
          onConfirm: () => unsuspend.mutate({ workspaceId }),
        }),
      dialog: null,
    }
  }

  return {
    allowed,
    label: t(($) => $.console.workspace.suspend.button),
    pending: false,
    onClick: open,
    dialog: (
      <Modal opened={opened} onClose={close} title={t(($) => $.console.workspace.suspend.title)}>
        <SuspendForm workspaceId={workspaceId} onClose={close} />
      </Modal>
    ),
  }
}

export function SuspensionActions({
  workspaceId,
  suspended,
}: {
  workspaceId: string
  suspended: boolean
}) {
  const { allowed, label, pending, onClick, dialog } = useSuspensionAction(workspaceId, suspended)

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

// Exempt a Workspace from the abuse detector, or police it again (ADR 0026). An exempt
// Workspace is neither warned nor frozen automatically but can still be suspended by hand.
function useExemptionAction(workspaceId: string, exempt: boolean) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const ask = useConfirmation()
  const can = useStaffAccess()
  const notifyUnchanged = useChangeNotice(
    exempt
      ? t(($) => $.console.workspace.abuse.unexemptDone)
      : t(($) => $.console.workspace.abuse.exemptDone),
    t(($) => $.console.workspace.abuse.unchanged),
  )
  const exemptMutation = useStaffWorkspacesExempt({
    mutation: {
      onSuccess: notifyUnchanged,
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.console.workspace.abuse.error),
        ),
    },
  })
  const unexemptMutation = useStaffWorkspacesUnexempt({
    mutation: {
      onSuccess: notifyUnchanged,
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.console.workspace.abuse.error),
        ),
    },
  })
  const mutation = exempt ? unexemptMutation : exemptMutation
  const label = exempt
    ? t(($) => $.console.workspace.abuse.unexemptButton)
    : t(($) => $.console.workspace.abuse.exemptButton)

  return {
    allowed: can(StaffPermission.workspace_abusewrite),
    label,
    pending: mutation.isPending,
    onClick: () =>
      ask({
        title: exempt
          ? t(($) => $.console.workspace.abuse.unexemptTitle)
          : t(($) => $.console.workspace.abuse.exemptTitle),
        description: exempt
          ? t(($) => $.console.workspace.abuse.unexemptDescription)
          : t(($) => $.console.workspace.abuse.exemptDescription),
        confirmLabel: label,
        onConfirm: () => mutation.mutate({ workspaceId }),
      }),
  }
}

export function ExemptionAction({ workspaceId, exempt }: { workspaceId: string; exempt: boolean }) {
  const { allowed, label, pending, onClick } = useExemptionAction(workspaceId, exempt)

  if (!allowed) {
    return null
  }

  return (
    <Group mt="md">
      <Button variant="default" loading={pending} onClick={onClick}>
        {label}
      </Button>
    </Group>
  )
}

export function WorkspaceActionsMenu({
  record,
  children,
}: {
  record: StaffWorkspaceResource
  children: ReactNode
}) {
  const suspended = Boolean(record.suspension)
  const suspension = useSuspensionAction(record.id, suspended)
  const exemption = useExemptionAction(record.id, record.exempt)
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

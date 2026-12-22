import { Button, Group, Modal, Stack } from '@mantine/core'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import { CreateAutomationInput as zCreateAutomationInput } from '../../generated/site-orval/forms.ts'
import { useSiteAutomationsCreate } from '../../generated/site-orval/site-automations/site-automations.ts'
import { useCloseDialog } from '../../hooks/useCloseDialog.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as automationsRoute } from '../../routes/workspaces/$workspaceId/automations.tsx'
import { Route as automationsEditRoute } from '../../routes/workspaces/$workspaceId/automations_/$automationId/edit.tsx'
import { automationStartSelection } from './eventSelection.ts'
import { DEFAULT_TRIGGER_EVENT } from './triggerEvents.ts'

// What the create asks for: its name, the one field of the create's body a person writes here.
const createAutomation = zCreateAutomationInput.pick({ name: true })
type CreateAutomationValues = z.infer<typeof createAutomation>

// Create captures only the name, then redirects into the visual builder (edit) where the
// trigger and the steps are designed on the canvas — so the builder always has an id. The dialog is
// over the list, at an address of its own (ADR 0348).
export function NewAutomationModal() {
  const { t } = useTranslation()
  const close = useCloseDialog(automationsRoute.to)
  return (
    <Modal opened onClose={() => close()} title={t(($) => $.automations.createTitle)}>
      <AutomationCreateBody onClose={() => close()} />
    </Modal>
  )
}

// Mounted with the modal, so each opening starts blank. The body is the name as typed (the server
// trims it, ADR 0206) and the Trigger every new Automation starts on, which the canvas changes.
function AutomationCreateBody({ onClose }: { onClose: () => void }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const navigate = useNavigate()
  const { workspaceId } = automationsRoute.useParams()
  const blank: CreateAutomationValues = { name: '' }
  const form = useAppForm({
    defaultValues: blank,
    validators: {
      onDynamic: createAutomation,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, create(value)),
    },
  })
  const mutation = useSiteAutomationsCreate({
    mutation: {
      onSuccess: async (created) => {
        actionFeedback.success(t(($) => $.notifications.automationCreated))
        return navigate({
          to: automationsEditRoute.to,
          params: { workspaceId, automationId: created.id },
          replace: true,
        })
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.alerts.automationSaveErrorTitle),
          form,
        ),
    },
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function create(value: CreateAutomationValues) {
    await mutation.mutateAsync({
      workspaceId,
      data: {
        ...value,
        trigger: { kind: 'event', selection: automationStartSelection(DEFAULT_TRIGGER_EVENT) },
      },
    })
  }

  return (
    <SaveForm form={form} pending={mutation.isPending}>
      <Stack>
        <form.AppField name="name">
          {(field) => (
            <field.TextField
              label={t(($) => $.automations.nameLabel)}
              withAsterisk
              data-autofocus
            />
          )}
        </form.AppField>
        <Group justify="flex-end">
          <Button variant="default" onClick={onClose}>
            {t(($) => $.actions.cancel)}
          </Button>
          <Button type="submit" loading={mutation.isPending}>
            {t(($) => $.actions.continue)}
          </Button>
        </Group>
      </Stack>
      <form.AppForm>
        <form.LeaveGuard message={t(($) => $.leave.message)} pending={mutation.isPending} />
      </form.AppForm>
    </SaveForm>
  )
}

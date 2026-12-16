import { Button, Group, Modal, Stack } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { useSelector } from '@tanstack/react-form'
import { useTranslation } from 'react-i18next'

import { LeaveDialog } from '../../components/LeaveDialog.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import { siteAutomationsUpdateMutation } from '../../generated/site/@tanstack/react-query.gen.ts'
import { zSiteUpdateAutomationInput } from '../../generated/site/zod.gen.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'

interface SettingsProps {
  workspaceId: string
  automationId: string
  publicName: string | null
}

const settings = zSiteUpdateAutomationInput.pick({ publicName: true }).required()

export function AutomationSettings({ disabled, ...props }: SettingsProps & { disabled: boolean }) {
  const { t } = useTranslation()
  const [opened, { open, close }] = useDisclosure(false)
  const title = t(($) => $.automations.settings.title)
  return (
    <>
      <Button variant="default" onClick={open} disabled={disabled}>
        {title}
      </Button>
      <Modal opened={opened} onClose={close} title={title}>
        {opened && <SettingsForm {...props} onClose={close} />}
      </Modal>
    </>
  )
}

function SettingsForm({
  workspaceId,
  automationId,
  publicName,
  onClose,
}: SettingsProps & { onClose: () => void }) {
  const { t } = useTranslation()
  const form = useAppForm({
    defaultValues: { publicName },
    validators: {
      onDynamic: settings,
      onSubmitAsync: async ({ value, formApi }) => refusedBy(formApi, save(value.publicName)),
    },
  })
  const update = useResourceMutation({
    mutation: siteAutomationsUpdateMutation(),
    successMessage: t(($) => $.notifications.automationUpdated),
    errorTitle: t(($) => $.alerts.automationSaveErrorTitle),
    form,
    onDone: onClose,
  })
  const dirty = useSelector(form.store, (state) => !state.isDefaultValue)
  async function save(value: string | null) {
    await update.mutateAsync({
      path: { workspaceId, id: automationId },
      body: { publicName: value },
    })
  }

  return (
    <SaveForm form={form} pending={update.isPending}>
      <LeaveDialog
        dirty={dirty && !update.isPending}
        message={t(($) => $.automations.leaveMessage)}
      />
      <Stack>
        <form.AppField name="publicName">
          {(field) => (
            <field.NullableTextField
              label={t(($) => $.automations.settings.publicNameLabel)}
              description={t(($) => $.automations.settings.publicNameDescription)}
              data-autofocus
            />
          )}
        </form.AppField>
        <Group justify="flex-end">
          <Button variant="default" onClick={onClose}>
            {t(($) => $.actions.cancel)}
          </Button>
          <Button type="submit" loading={update.isPending}>
            {t(($) => $.actions.save)}
          </Button>
        </Group>
      </Stack>
    </SaveForm>
  )
}

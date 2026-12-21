import { Button, Modal, Stack } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { LeaveDialog } from '../../../components/LeaveDialog.tsx'
import { FormActions } from '../../../forms/FormActions.tsx'
import { refusedBy } from '../../../forms/refusals.ts'
import type { Refused } from '../../../forms/refusals.ts'
import { SaveForm } from '../../../forms/SaveForm.tsx'
import { useAppForm } from '../../../forms/useAppForm.ts'
import {
  EventSourceInputLabel as zEventSourceInputLabel,
  SiteEventSourceInputName as zSiteEventSourceInputName,
} from '../../../generated/site-orval/forms.ts'
import type {
  SiteEventSourceInputName,
  SiteEventSourceResource,
} from '../../../generated/site-orval/models.ts'
import { useSiteEventSourcesUpdate } from '../../../generated/site-orval/site-event-sources/site-event-sources.ts'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import type { EventSourceInputPath } from './EventSourceLifecycleActions.tsx'

export function PlatformInputNameAction({
  path,
  source,
}: {
  path: EventSourceInputPath
  source: SiteEventSourceResource
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const [opened, setOpened] = useState(false)
  const label = t(($) => $.settings.eventSources.renameInput)

  function close() {
    setOpened(false)
  }

  const form = useAppForm({
    defaultValues: { name: source.inputName },
    validators: {
      onDynamic: zSiteEventSourceInputName,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const rename = useSiteEventSourcesUpdate({
    mutation: {
      onSuccess: close,
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.eventSources.renameInputError),
          form,
        ),
    },
  })
  async function save(value: SiteEventSourceInputName) {
    await rename.mutateAsync({
      workspaceId: path.workspaceId,
      inputId: path.inputId,
      data: { name: value.name, serverOnly: source.serverOnly },
    })
  }

  const pending = rename.isPending

  const changed = useSelector(form.store, (state) => !state.isDefaultValue)

  return (
    <>
      <Button
        variant="default"
        onClick={() => {
          form.reset({ name: source.inputName })
          setOpened(true)
        }}
      >
        {label}
      </Button>
      <Modal opened={opened} onClose={pending ? () => undefined : close} title={label}>
        <SaveForm form={form} pending={pending}>
          <Stack>
            <form.AppField name="name">
              {(field) => (
                <field.TextField
                  label={t(($) => $.settings.eventSources.inputName)}
                  required
                  maxLength={zEventSourceInputLabel.maxLength ?? undefined}
                  data-autofocus
                />
              )}
            </form.AppField>
            <FormActions submitLabel={label} loading={pending} onCancel={close} />
          </Stack>
        </SaveForm>
      </Modal>
      <LeaveDialog dirty={opened && changed && !pending} message={t(($) => $.leave.message)} />
    </>
  )
}

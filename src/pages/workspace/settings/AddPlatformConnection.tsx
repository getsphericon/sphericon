import { Modal, Stack } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useState } from 'react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { LeaveDialog } from '../../../components/LeaveDialog.tsx'
import { AddButton } from '../../../components/PageHeader.tsx'
import { FormActions } from '../../../forms/FormActions.tsx'
import { refusedBy } from '../../../forms/refusals.ts'
import type { Refused } from '../../../forms/refusals.ts'
import { SaveForm } from '../../../forms/SaveForm.tsx'
import { useAppForm } from '../../../forms/useAppForm.ts'
import {
  EventSourceInputLabel as zEventSourceInputLabel,
  SiteCreateEventSourceInput as zSiteCreateEventSourceInput,
} from '../../../generated/site-orval/forms.ts'
import type { SiteCreateEventSourceInput } from '../../../generated/site-orval/models.ts'
import { useSiteEventSourcesAddInput } from '../../../generated/site-orval/site-event-sources/site-event-sources.ts'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { OneTimeSecret } from '../OneTimeSecret.tsx'

export function AddPlatformConnection({
  workspaceId,
  platform,
  canAdd,
  children,
}: {
  workspaceId: string
  platform: string
  canAdd: boolean
  children: (addButton: ReactNode) => ReactNode
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const label = t(($) => $.settings.eventSources.addConnection)
  const [opened, setOpened] = useState(false)
  const [issuedKey, setIssuedKey] = useState<string | null>(null)
  const defaultValues: SiteCreateEventSourceInput = { name: '', serverOnly: false }
  const form = useAppForm({
    defaultValues,
    validators: {
      onDynamic: zSiteCreateEventSourceInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const add = useSiteEventSourcesAddInput({
    mutation: {
      onSuccess: ({ key }) => setIssuedKey(key),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.eventSources.addInputError),
          form,
        ),
    },
  })

  async function save(value: SiteCreateEventSourceInput) {
    await add.mutateAsync({ workspaceId, platform, data: value })
  }

  function close() {
    setOpened(false)
    setIssuedKey(null)
  }

  const changed = useSelector(form.store, (state) => !state.isDefaultValue)

  return (
    <>
      {children(
        canAdd && (
          <AddButton
            label={label}
            onClick={() => {
              form.reset()
              setOpened(true)
            }}
          />
        ),
      )}
      <Modal
        opened={opened}
        onClose={close}
        title={label}
        closeOnEscape={!add.isPending}
        closeOnClickOutside={!add.isPending}
        withCloseButton={!add.isPending}
      >
        {issuedKey === null ? (
          <SaveForm form={form} pending={add.isPending}>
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
              <form.AppField name="serverOnly">
                {(field) => (
                  <field.SwitchField
                    label={t(($) => $.settings.eventSources.serverOnly)}
                    description={t(($) => $.settings.eventSources.serverOnlyDescription)}
                  />
                )}
              </form.AppField>
              <FormActions submitLabel={label} loading={add.isPending} onCancel={close} />
            </Stack>
          </SaveForm>
        ) : (
          <OneTimeSecret title={t(($) => $.settings.eventSources.keyNotice)} value={issuedKey} />
        )}
      </Modal>
      <LeaveDialog
        dirty={opened && changed && !add.isPending && issuedKey === null}
        message={t(($) => $.leave.message)}
      />
    </>
  )
}

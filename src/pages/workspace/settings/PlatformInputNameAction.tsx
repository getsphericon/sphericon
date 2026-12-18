import { Button, Modal, Stack } from '@mantine/core'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { FormActions } from '../../../forms/FormActions.tsx'
import { refusedBy } from '../../../forms/refusals.ts'
import type { Refused } from '../../../forms/refusals.ts'
import { SaveForm } from '../../../forms/SaveForm.tsx'
import { useAppForm } from '../../../forms/useAppForm.ts'
import {
  siteEventSourcesAddInputMutation,
  siteEventSourcesRenameInputMutation,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import type {
  SiteEventSourceInputName,
  SiteEventSourceResource,
} from '../../../generated/site/types.gen.ts'
import { zName, zSiteEventSourceInputName } from '../../../generated/site/zod.gen.ts'
import { useResourceMutation } from '../../../hooks/useResourceMutation.ts'
import { OneTimeSecret } from '../OneTimeSecret.tsx'

export function PlatformInputNameAction({
  workspaceId,
  platform,
  source,
}: {
  workspaceId: string
  platform: string
  source?: SiteEventSourceResource
}) {
  const { t } = useTranslation()
  const [opened, setOpened] = useState(false)
  const [issuedKey, setIssuedKey] = useState<string | null>(null)
  const label = source
    ? t(($) => $.settings.eventSources.renameInput)
    : t(($) => $.settings.eventSources.addInput)
  const path = { workspaceId, platform }

  function close() {
    setOpened(false)
    setIssuedKey(null)
  }

  const form = useAppForm({
    defaultValues: { name: source?.inputName ?? '' },
    validators: {
      onDynamic: zSiteEventSourceInputName.extend({ name: zName.trim().min(1) }),
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const add = useResourceMutation({
    form,
    mutation: siteEventSourcesAddInputMutation(),
    errorTitle: t(($) => $.settings.eventSources.addInputError),
    onDone: ({ key }) => setIssuedKey(key),
  })
  const rename = useResourceMutation({
    form,
    mutation: siteEventSourcesRenameInputMutation(),
    errorTitle: t(($) => $.settings.eventSources.renameInputError),
    onDone: close,
  })
  const pending = add.isPending || rename.isPending

  async function save(value: SiteEventSourceInputName) {
    const body = { name: value.name.trim() }
    if (source) {
      await rename.mutateAsync({ path: { ...path, inputId: source.inputId }, body })
    } else {
      await add.mutateAsync({ path, body })
    }
  }

  return (
    <>
      <Button
        variant="default"
        onClick={() => {
          form.reset({ name: source?.inputName ?? '' })
          setOpened(true)
        }}
      >
        {label}
      </Button>
      <Modal opened={opened} onClose={pending ? () => undefined : close} title={label}>
        {issuedKey === null ? (
          <SaveForm form={form} pending={pending}>
            <Stack>
              <form.AppField name="name">
                {(field) => (
                  <field.TextField
                    label={t(($) => $.settings.eventSources.inputName)}
                    required
                    maxLength={zName.maxLength ?? undefined}
                    data-autofocus
                  />
                )}
              </form.AppField>
              <FormActions submitLabel={label} loading={pending} onCancel={close} />
            </Stack>
          </SaveForm>
        ) : (
          <OneTimeSecret title={t(($) => $.settings.eventSources.keyNotice)} value={issuedKey} />
        )}
      </Modal>
    </>
  )
}

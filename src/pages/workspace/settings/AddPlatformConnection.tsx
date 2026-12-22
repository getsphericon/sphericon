import { Alert, Modal, Stack } from '@mantine/core'
import { useSuspenseQueries } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { MissingPermission } from '../../../components/MissingPermission.tsx'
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
import { getSiteConnectionsCatalogSuspenseQueryOptions } from '../../../generated/site-orval/site-connections/site-connections.ts'
import { useSiteEventSourcesAddInput } from '../../../generated/site-orval/site-event-sources/site-event-sources.ts'
import { useCloseDialog } from '../../../hooks/useCloseDialog.ts'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { Route as platformRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/platforms/$platform.tsx'
import { Route as newRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/platforms/$platform/inputs/new.tsx'
import { can } from '../../../utils/permissions.ts'
import { workspaceOptions } from '../../../utils/workspace.ts'
import { OneTimeSecret } from '../OneTimeSecret.tsx'
import { ProviderSetupNotice } from './ProviderSetupNotice.tsx'

// The dialog of a new input over its platform's page, at an address of its own (ADR 0348). The new
// Key stays in the dialog's state, so a reload of the address is an empty form.
export function NewPlatformInputModal() {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const { workspaceId, platform } = newRoute.useParams()
  const [{ data: workspace }, { data: catalog }] = useSuspenseQueries({
    queries: [
      workspaceOptions(workspaceId),
      getSiteConnectionsCatalogSuspenseQueryOptions(workspaceId),
    ],
  })
  const entry = catalog.find(
    ({ providerId, dataSource }) => providerId === platform && dataSource !== undefined,
  )
  const close = useCloseDialog(platformRoute.to)
  const label = t(($) => $.settings.eventSources.addConnection)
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
  // Closing after the write replaces the entry of the sent form.
  const dismiss = () => close({ replace: issuedKey !== null })

  async function save(value: SiteCreateEventSourceInput) {
    await add.mutateAsync({ workspaceId, platform, data: value })
  }

  function content() {
    if (!can(workspace, 'event_sources:manage')) {
      return <MissingPermission />
    }
    if (issuedKey !== null) {
      return <OneTimeSecret title={t(($) => $.settings.eventSources.keyNotice)} value={issuedKey} />
    }
    if (!entry?.canAddEventSourceInput) {
      const setup = entry?.eventSourceSetup
      return setup && setup !== 'guideOnly' ? (
        <ProviderSetupNotice entry={entry} eventSource />
      ) : (
        <Alert>{t(($) => $.settings.eventSources.platformNotFound)}</Alert>
      )
    }
    return (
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
          <FormActions submitLabel={label} loading={add.isPending} onCancel={dismiss} />
        </Stack>
      </SaveForm>
    )
  }

  return (
    <>
      <Modal
        opened
        onClose={dismiss}
        title={label}
        closeOnEscape={!add.isPending}
        closeOnClickOutside={!add.isPending}
        withCloseButton={!add.isPending}
      >
        {content()}
      </Modal>
      <form.AppForm>
        <form.LeaveGuard
          message={t(($) => $.leave.message)}
          pending={add.isPending}
          active={issuedKey === null}
        />
      </form.AppForm>
    </>
  )
}

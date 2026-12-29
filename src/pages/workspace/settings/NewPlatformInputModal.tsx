import { Alert, Stack } from '@mantine/core'
import { useIsMutating, useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { RoutedDialog } from '../../../components/RoutedDialog.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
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
import {
  getSiteEventSourcesAddInputMutationKey,
  useSiteEventSourcesAddInput,
} from '../../../generated/site-orval/site-event-sources/site-event-sources.ts'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { Route as platformRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/platforms/$platform.tsx'
import { Route as newRoute } from '../../../routes/workspaces/$workspaceId/settings/data-sources_/platforms/$platform/inputs/new.tsx'
import { dataSourceEntry } from '../../../utils/catalogEntry.ts'
import { can } from '../../../utils/permissions.ts'
import { workspaceOptions } from '../../../utils/workspace.ts'
import { ProviderSetupNotice } from './ProviderSetupNotice.tsx'
import { useShowIssuedKey } from './useShowIssuedKey.ts'

// The dialog of a new input over its platform's page, at an address of its own (ADR 0348). The new
// Key is shown by the page's dialog of issued Keys, which takes this one's place.
export function NewPlatformInputModal() {
  const { t } = useTranslation()
  const { workspaceId, platform } = newRoute.useParams()
  const { data: workspace } = useSuspenseQuery(workspaceOptions(workspaceId))
  // The Key is shown once, so the dialog stays until the create is answered.
  const pending = useIsMutating({ mutationKey: getSiteEventSourcesAddInputMutationKey() }) > 0

  return (
    <RoutedDialog
      list={platformRoute.to}
      title={t(($) => $.settings.eventSources.addConnection)}
      allowed={can(workspace, 'event_sources:manage')}
      pending={pending}
    >
      {(close) => (
        <QueryBoundary
          fallback={<BlockSkeleton />}
          errorTitle={t(($) => $.settings.providerCatalog.loadError)}
        >
          <NewPlatformInput
            workspaceId={workspaceId}
            platform={platform}
            // Closing after the write replaces the entry of the sent form.
            onSent={() => close({ replace: true })}
            onCancel={() => close()}
          />
        </QueryBoundary>
      )}
    </RoutedDialog>
  )
}

// The form of a new input, or why the platform takes none.
function NewPlatformInput({
  workspaceId,
  platform,
  onSent,
  onCancel,
}: {
  workspaceId: string
  platform: string
  onSent: () => void
  onCancel: () => void
}) {
  const actionFeedback = useMutationFeedback()
  const showKey = useShowIssuedKey()

  const { t } = useTranslation()
  const { data: catalog } = useSuspenseQuery(
    getSiteConnectionsCatalogSuspenseQueryOptions(workspaceId),
  )
  const entry = dataSourceEntry(catalog, platform)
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
      gcTime: 0,
      onSuccess: showKey,
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.eventSources.addInputError),
          form,
        ),
    },
  })
  async function save(value: SiteCreateEventSourceInput) {
    await add.mutateAsync({ workspaceId, platform, data: value }, { onSuccess: onSent })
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
            <field.CheckboxField
              label={t(($) => $.settings.eventSources.serverOnly)}
              description={t(($) => $.settings.eventSources.serverOnlyDescription)}
            />
          )}
        </form.AppField>
        <FormActions
          submitLabel={t(($) => $.settings.eventSources.addConnection)}
          loading={add.isPending}
          onCancel={onCancel}
        />
      </Stack>
      <form.AppForm>
        <form.LeaveGuard message={t(($) => $.leave.message)} pending={add.isPending} />
      </form.AppForm>
    </SaveForm>
  )
}

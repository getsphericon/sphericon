import { Button, Group, Modal, Stack, Text } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { LeaveDialog } from '../../components/LeaveDialog.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  siteIntegrationsGetOptions,
  siteIntegrationsSaveCredentialsMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteIntegrationResource } from '../../generated/site/types.gen.ts'
import { zSiteSaveIntegrationCredentialsInput } from '../../generated/site/zod.gen.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { ConfigFields, FromNameField } from './integrationFields.tsx'
import { useIntegrationGone } from './integrationGone.ts'

// The credentials as the form holds them: the save's input, which the read Integration is (ADR
// 0206). A secret reads blank, and a blank one keeps the stored secret.
type CredentialsValues = z.input<typeof zSiteSaveIntegrationCredentialsInput>

// The credentials of the Integration as read. A Save sends them, new ones or the stored ones, and
// the provider checks them anew; one the server accepts closes the modal.
function CredentialsForm({
  workspaceId,
  id,
  onClose,
}: {
  workspaceId: string
  id: string
  onClose: () => void
}) {
  const { t } = useTranslation()
  const path = { workspaceId, id }
  const { data } = useSuspenseQuery(siteIntegrationsGetOptions({ path }))
  const values: CredentialsValues = data
  const form = useAppForm({
    defaultValues: values,
    validators: {
      onDynamic: zSiteSaveIntegrationCredentialsInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const gone = useIntegrationGone(onClose)
  const errorTitle = t(($) => $.settings.integrations.credentials.saveError)
  const mutation = useResourceMutation({
    mutation: siteIntegrationsSaveCredentialsMutation(),
    successMessage: t(($) => $.settings.integrations.credentials.saved),
    errorTitle,
    // An Integration deleted while the modal was open closes it, and the list drops it.
    handleError: (error) => gone(error, errorTitle),
    form,
    onDone: onClose,
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(body: CredentialsValues) {
    await mutation.mutateAsync({ path, body })
  }
  // isDirty stays once a field changed, even when it is typed back; this follows the values.
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)
  const { config } = data

  return (
    <>
      <SaveForm form={form} pending={mutation.isPending}>
        <Stack>
          <Text variant="description" c="dimmed" size="sm">
            {t(($) => $.settings.integrations.credentials.description)}
          </Text>
          <ConfigFields
            form={form}
            fields={{ config: 'config' }}
            stored
            accessKeyIdLast4={
              config.kind === 'ses' || config.kind === 'sesCompatible'
                ? config.accessKeyIdLast4
                : ''
            }
            // A Twilio account's Auth Token beside its API key is rotated in its inbound settings.
            authToken={null}
          />
          <FromNameField form={form} fields={{ config: 'config' }} />
          <Group justify="flex-end">
            <Button variant="default" onClick={onClose}>
              {t(($) => $.settings.integrations.credentials.cancel)}
            </Button>
            <Button type="submit" loading={mutation.isPending}>
              {t(($) => $.settings.integrations.credentials.save)}
            </Button>
          </Group>
        </Stack>
      </SaveForm>
      {/* A pending Save carries the changes: leaving then loses nothing. */}
      <LeaveDialog dirty={changed && !mutation.isPending} message={t(($) => $.leave.message)} />
    </>
  )
}

interface CredentialsModalProps {
  workspaceId: string
  integration: SiteIntegrationResource
  onClose: () => void
}

// Saves an Integration's credentials again: new ones, or the stored ones (a blank secret), which
// the provider checks anew. A provider that refused them at a send holds the Integration until it
// accepts them here. Only the config is saved, so the name, the limits and the default stay.
export function CredentialsModal({ workspaceId, integration, onClose }: CredentialsModalProps) {
  const { t } = useTranslation()
  return (
    <Modal
      opened
      onClose={onClose}
      title={t(($) => $.settings.integrations.credentials.title, { name: integration.name })}
    >
      <QueryBoundary
        fallback={<BlockSkeleton />}
        errorTitle={t(($) => $.settings.integrations.loadError)}
      >
        <CredentialsForm workspaceId={workspaceId} id={integration.id} onClose={onClose} />
      </QueryBoundary>
    </Modal>
  )
}

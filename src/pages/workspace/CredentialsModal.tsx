import { Button, Group, Modal, Stack, Text } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { CodeBlock } from '../../components/CodeBlock.tsx'
import { CopyTextButton } from '../../components/CopyTextButton.tsx'
import { LeaveDialog } from '../../components/LeaveDialog.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { ConfigFields, FromNameField } from '../../components/sending-setup/integrationFields.tsx'
import { useSmsSenderSetup } from '../../components/sending-setup/providerSetup.ts'
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  siteIntegrationsGetOptions,
  siteIntegrationsRegenerateKeyMutation,
  siteIntegrationsSaveCredentialsMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteIntegrationResource } from '../../generated/site/types.gen.ts'
import { zSiteSaveIntegrationCredentialsInput } from '../../generated/site/zod.gen.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useIntegrationGone } from '../../hooks/useIntegrationGone.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'

type CredentialsValues = z.input<typeof zSiteSaveIntegrationCredentialsInput>

function senderSettings(config: SiteIntegrationResource['config']): CredentialsValues['config'] {
  // Each case names the input's fields one by one: the read model also carries keys the input
  // refuses (`callbacksSet`, `configurationSetMissing`, `compatible`, `botId`, `username`).
  switch (config.kind) {
    case 'smtp': {
      const { from, fromName } = config
      return { kind: 'connectedSmtp', connectionId: '', from, fromName }
    }
    case 'ses':
    case 'sesCompatible': {
      const { from, fromName, configurationSet } = config
      return { kind: 'connectedSes', connectionId: '', from, fromName, configurationSet }
    }
    case 'telegram':
      return { kind: 'connectedTelegram', connectionId: '' }
    case 'twilioApiKey':
    case 'twilioAuthToken':
    case 'inbox':
      return { kind: 'inbox' }
    case 'connectedSmtp': {
      const { connectionId, from, fromName } = config
      return { kind: 'connectedSmtp', connectionId, from, fromName }
    }
    case 'connectedSes': {
      const { connectionId, from, fromName, configurationSet } = config
      return { kind: 'connectedSes', connectionId, from, fromName, configurationSet }
    }
    case 'connectedSms': {
      const { connectionId, from, dependencies } = config
      // The input's `dependencies` is exact-optional: an absent one is left out, not set to undefined.
      return { kind: 'connectedSms', connectionId, from, ...(dependencies && { dependencies }) }
    }
    case 'connectedTelegram': {
      const { connectionId } = config
      return { kind: 'connectedTelegram', connectionId }
    }
  }
  // Every kind is named above, so `config` is `never` here: a new kind fails the build.
  return config
}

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
  const values: CredentialsValues = { config: senderSettings(data.config) }
  const senderSetup = useSmsSenderSetup(workspaceId, data.config.kind === 'connectedSms')
  const form = useAppForm({
    defaultValues: values,
    validators: {
      onDynamic: zSiteSaveIntegrationCredentialsInput.superRefine((value, ctx) =>
        senderSetup.refine(value.config, ctx),
      ),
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
  const confirm = useConfirmation()
  const regenerate = useResourceMutation({
    mutation: siteIntegrationsRegenerateKeyMutation(),
    successMessage: t(($) => $.settings.integrations.inbound.regenerated),
    errorTitle: t(($) => $.settings.integrations.inbound.regenerateError),
  })
  function rotateHook() {
    confirm({
      title: t(($) => $.settings.integrations.inbound.regenerateConfirmTitle),
      description: t(($) => $.settings.integrations.inbound.regenerateConfirm),
      confirmLabel: t(($) => $.settings.integrations.inbound.regenerate),
      onConfirm: () => regenerate.mutate({ path }),
    })
  }

  return (
    <>
      <SaveForm form={form} pending={mutation.isPending}>
        <Stack>
          <ConfigFields
            form={form}
            fields={{ config: 'config' }}
            workspaceId={workspaceId}
            section="all"
            fixedConnection={false}
            smsFieldsFor={senderSetup.fieldsFor}
          />
          <FromNameField form={form} fields={{ config: 'config' }} section="all" />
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
      {config.kind === 'connectedSms' && (
        <Stack gap={4} mt="md">
          <Text size="sm" fw={500}>
            {t(($) => $.settings.integrations.inbound.hookUrl)}
          </Text>
          <CodeBlock>{data.hookUrl}</CodeBlock>
          <Group>
            <CopyTextButton value={data.hookUrl} size="compact-sm" />
            <Button
              size="compact-sm"
              variant="light"
              disabled={changed || mutation.isPending}
              loading={regenerate.isPending}
              onClick={rotateHook}
            >
              {t(($) => $.settings.integrations.inbound.regenerate)}
            </Button>
          </Group>
        </Stack>
      )}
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

// Saves the Integration's selected Connection and sender settings.
export function CredentialsModal({ workspaceId, integration, onClose }: CredentialsModalProps) {
  const { t } = useTranslation()
  const { kind } = integration.config
  if (kind === 'inbox' || kind === 'twilioApiKey' || kind === 'twilioAuthToken') {
    return null
  }
  return (
    <Modal
      opened
      onClose={onClose}
      title={t(($) => $.settings.integrations.credentials.senderTitle, { name: integration.name })}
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

import { Button, Group, Modal, Stack, Text } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { LeaveDialog } from '../../components/LeaveDialog.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { requiresProviderLimit } from '../../components/sending-setup/providerLimit.ts'
import { ProviderLimitFields } from '../../components/sending-setup/ProviderLimitFields.tsx'
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import { refusedBy } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm } from '../../forms/useAppForm.ts'
import {
  siteIntegrationsGetOptions,
  siteIntegrationsUpdateMutation,
} from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteIntegrationResource } from '../../generated/site/types.gen.ts'
import { zSiteUpdateIntegrationInput } from '../../generated/site/zod.gen.ts'
import { useIntegrationGone } from '../../hooks/useIntegrationGone.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'

// The Integration as the form holds it: the update's input, which the read is (ADR 0206).
type IntegrationValues = z.input<typeof zSiteUpdateIntegrationInput>

// The two limits over the Integration as read. Its credentials are not part of the update, so they
// stay as stored; a blank input clears that value, which an SES-compatible service refuses.
export function ProviderLimitForm({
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
  const values: IntegrationValues = data
  const form = useAppForm({
    defaultValues: values,
    validators: {
      onDynamic: zSiteUpdateIntegrationInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const gone = useIntegrationGone(onClose)
  const errorTitle = t(($) => $.settings.integrations.providerLimit.saveError)
  const mutation = useResourceMutation({
    mutation: siteIntegrationsUpdateMutation(),
    successMessage: t(($) => $.settings.integrations.providerLimit.saved),
    errorTitle,
    // An Integration deleted while the modal was open closes it, and the list drops it.
    handleError: (error) => gone(error, errorTitle),
    form,
    onDone: onClose,
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(body: IntegrationValues) {
    await mutation.mutateAsync({ path, body })
  }
  // isDirty stays once a field changed, even when it is typed back; this follows the values.
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)
  const required = requiresProviderLimit(data.config)

  return (
    <>
      <SaveForm form={form} pending={mutation.isPending}>
        <Stack>
          <Text c="dimmed" size="sm">
            {required
              ? t(($) => $.settings.integrations.providerLimit.descriptionRequired)
              : t(($) => $.settings.integrations.providerLimit.description)}
          </Text>
          <ProviderLimitFields
            form={form}
            fields={{ maxPerSecond: 'maxPerSecond', maxPerDay: 'maxPerDay' }}
            required={required}
          />
          <Group justify="flex-end">
            <Button variant="default" onClick={onClose}>
              {t(($) => $.settings.integrations.providerLimit.cancel)}
            </Button>
            <Button type="submit" loading={mutation.isPending}>
              {t(($) => $.settings.integrations.providerLimit.save)}
            </Button>
          </Group>
        </Stack>
      </SaveForm>
      {/* A pending Save carries the changes: leaving then loses nothing. */}
      <LeaveDialog dirty={changed && !mutation.isPending} message={t(($) => $.leave.message)} />
    </>
  )
}

interface ProviderLimitModalProps {
  workspaceId: string
  integration: SiteIntegrationResource | null
  onClose: () => void
}

// Edits an Integration's two manual Provider limit values. A Save the server accepts closes it.
export function ProviderLimitModal({ workspaceId, integration, onClose }: ProviderLimitModalProps) {
  const { t } = useTranslation()
  return (
    <Modal
      opened={integration !== null}
      onClose={onClose}
      title={t(($) => $.settings.integrations.providerLimit.editTitle, {
        name: integration?.name ?? '',
      })}
    >
      {integration ? (
        <QueryBoundary
          fallback={<BlockSkeleton />}
          errorTitle={t(($) => $.settings.integrations.loadError)}
        >
          <ProviderLimitForm workspaceId={workspaceId} id={integration.id} onClose={onClose} />
        </QueryBoundary>
      ) : null}
    </Modal>
  )
}

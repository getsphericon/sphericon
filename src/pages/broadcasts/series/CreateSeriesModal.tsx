import { Button, Group, Stack, useModalCloseGuard } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { RoutedDialog } from '../../../components/RoutedDialog.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { chosen } from '../../../forms/chosen.ts'
import { refusedBy } from '../../../forms/refusals.ts'
import type { Refused } from '../../../forms/refusals.ts'
import { SaveForm } from '../../../forms/SaveForm.tsx'
import { useAppForm } from '../../../forms/useAppForm.ts'
import {
  BroadcastChannel as zBroadcastChannel,
  SiteCreateBroadcastSeriesInput as zSiteCreateBroadcastSeriesInput,
} from '../../../generated/site-orval/forms.ts'
import { useSiteBroadcastSeriesCreate } from '../../../generated/site-orval/site-broadcast-series/site-broadcast-series.ts'
import { getSiteIntegrationsListSuspenseQueryOptions } from '../../../generated/site-orval/site-integrations/site-integrations.ts'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { Route as seriesListRoute } from '../../../routes/workspaces/$workspaceId/broadcast-series.tsx'
import { Route as workspaceRoute } from '../../../routes/workspaces/$workspaceId/route.tsx'
import { broadcastSeriesEditRoutes } from '../../../utils/broadcastSeriesRoutes.ts'
import { ChannelChoices } from '../ChannelChoices.tsx'

const createSchema = zSiteCreateBroadcastSeriesInput.extend({ channel: chosen(zBroadcastChannel) })
type CreateSeriesValues = z.input<typeof createSchema>
const blank: CreateSeriesValues = { name: '', channel: null }

// A new series is made from its name and its Channel, which it keeps (ADR 0135). Create makes an
// inactive draft and opens its editor, where the rest is written. The dialog is over the list, at an
// address of its own (ADR 0348).
export function NewBroadcastSeriesModal() {
  const { t } = useTranslation()
  return (
    <RoutedDialog list={seriesListRoute.to} title={t(($) => $.broadcastSeries.createTitle)}>
      {() => (
        <QueryBoundary
          fallback={<BlockSkeleton />}
          errorTitle={t(($) => $.broadcasts.channelsLoadError)}
        >
          <CreateSeriesBody />
        </QueryBoundary>
      )}
    </RoutedDialog>
  )
}

function CreateSeriesBody() {
  const { t } = useTranslation()
  const cancel = useModalCloseGuard()
  const navigate = useNavigate()
  const feedback = useMutationFeedback()
  const { workspaceId } = workspaceRoute.useParams()
  const { data: integrations } = useSuspenseQuery(
    getSiteIntegrationsListSuspenseQueryOptions(workspaceId),
  )
  const form = useAppForm({
    defaultValues: blank,
    validators: {
      onDynamic: createSchema,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const create = useSiteBroadcastSeriesCreate({
    mutation: {
      onSuccess: () => feedback.success(t(($) => $.notifications.broadcastSeriesCreated)),
      onError: (error) =>
        feedback.error(
          error,
          t(($) => $.alerts.broadcastSeriesSaveErrorTitle),
          form,
        ),
    },
  })
  // Opening the editor is a callback of the call, so it does not run once the dialog is gone.
  async function save(value: CreateSeriesValues) {
    await create.mutateAsync(
      { workspaceId, data: createSchema.parse(value) },
      {
        onSuccess: (made) =>
          void navigate({
            to: broadcastSeriesEditRoutes[made.channel],
            params: { workspaceId, broadcastSeriesId: made.id },
            replace: true,
            ignoreBlocker: true,
          }),
      },
    )
  }
  // Still pending once created, until the editor opens.
  const pending = create.isPending || create.isSuccess

  return (
    <SaveForm form={form} pending={pending}>
      <Stack>
        <form.AppField name="name">
          {(field) => (
            <field.TextField
              label={t(($) => $.broadcasts.nameLabel)}
              description={t(($) => $.broadcasts.nameDescription)}
              withAsterisk
              data-autofocus
            />
          )}
        </form.AppField>
        <form.AppField name="channel">
          {(field) => (
            <field.RadioGroupField
              label={t(($) => $.broadcasts.channelLabel)}
              description={t(($) => $.broadcastSeries.createDescription)}
              withAsterisk
              withBlockChildren
            >
              <ChannelChoices integrations={integrations} />
            </field.RadioGroupField>
          )}
        </form.AppField>
        <Group justify="flex-end">
          <Button variant="default" onClick={cancel}>
            {t(($) => $.actions.cancel)}
          </Button>
          <Button type="submit" loading={pending}>
            {t(($) => $.actions.create)}
          </Button>
        </Group>
      </Stack>
      <form.AppForm>
        <form.LeaveGuard message={t(($) => $.leave.message)} pending={pending} />
      </form.AppForm>
    </SaveForm>
  )
}

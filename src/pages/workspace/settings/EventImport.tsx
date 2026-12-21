import { Alert, Button, Group, Radio, Stack, Text } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { refusedBy } from '../../../forms/refusals.ts'
import type { Refused } from '../../../forms/refusals.ts'
import { SaveForm } from '../../../forms/SaveForm.tsx'
import { schemaDefaults, useSchemaParts } from '../../../forms/schemaForm.ts'
import { useAppForm } from '../../../forms/useAppForm.ts'
import { SetEventImportInput as zSetEventImportInput } from '../../../generated/site-orval/forms.ts'
import type {
  EventImportProgress,
  SetEventImportInput,
  SiteImportStream,
} from '../../../generated/site-orval/models.ts'
import {
  getSiteConnectionsGetEventImportSuspenseQueryOptions,
  siteConnectionsRunEventImport,
  useSiteConnectionsUpdateEventImport,
} from '../../../generated/site-orval/site-connections/site-connections.ts'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { useImportRun } from './useImportRun.ts'

interface EventImportProps {
  workspaceId: string
  connectionId: string
  stream: SiteImportStream
  unavailable: boolean
}

export function EventImport(props: EventImportProps) {
  const { t } = useTranslation()
  return (
    <QueryBoundary fallback={<BlockSkeleton />} errorTitle={t(($) => $.settings.eventImport.error)}>
      <EventImportForm {...props} />
    </QueryBoundary>
  )
}

function EventImportForm({ workspaceId, connectionId, stream, unavailable }: EventImportProps) {
  const { t } = useTranslation()
  const feedback = useMutationFeedback()
  const params = { streamId: stream.id }
  const path = { workspaceId, connectionId, params }
  const query = getSiteConnectionsGetEventImportSuspenseQueryOptions(
    workspaceId,
    connectionId,
    params,
  )
  const { data: settings } = useSuspenseQuery(query)
  const schema = useSchemaParts()
  const errorTitle = t(($) => $.settings.eventImport.error)
  const initial: SetEventImportInput = {
    syncMode: settings.syncMode || stream.syncModes[0] || '',
    parameters: settings.syncMode ? settings.parameters : schemaDefaults(stream.parametersSchema),
  }
  const form = useAppForm({
    defaultValues: initial,
    validators: {
      onDynamic: zSetEventImportInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, submit(value)),
    },
  })
  const save = useSiteConnectionsUpdateEventImport({
    mutation: {
      onSuccess: (saved) => {
        form.reset({ syncMode: saved.syncMode, parameters: saved.parameters })
      },
      onError: (error) => feedback.error(error, errorTitle, form),
    },
  })
  async function submit(value: SetEventImportInput) {
    return save.mutateAsync({ ...path, data: value })
  }
  const run = useImportRun(
    async (restart: boolean, first, signal) =>
      siteConnectionsRunEventImport(
        workspaceId,
        connectionId,
        { restart: first && restart },
        params,
        { signal },
      ),
    (error) => feedback.error(error, errorTitle),
  )
  const progress = run.progress ?? settings.progress
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)
  const busy = save.isPending || run.isPending
  let runLabel: string = t(($) => $.settings.eventImport.run)
  if (progress.failed) {
    runLabel = t(($) => $.settings.eventImport.retry)
  } else if (progress.started && !progress.complete) {
    runLabel = t(($) => $.settings.orderImport.resume)
  }

  return (
    <>
      <SaveForm form={form} pending={busy}>
        <Stack>
          <Text variant="description">{t(($) => $.settings.eventImport.notice)}</Text>
          {unavailable && <Alert>{t(($) => $.settings.eventImport.unavailable)}</Alert>}
          {stream.syncModes.length > 1 && (
            <form.AppField name="syncMode">
              {(field) => (
                <field.RadioGroupField label={t(($) => $.settings.customerImport.syncMode)}>
                  <Stack gap="xs" mt="xs">
                    {stream.syncModes.map((mode) => (
                      <Radio key={mode} value={mode} label={mode} />
                    ))}
                  </Stack>
                </field.RadioGroupField>
              )}
            </form.AppField>
          )}
          {stream.parametersSchema && (
            <form.AppField name="parameters" validators={schema.validators}>
              {(field) => (
                <field.SchemaField schema={stream.parametersSchema} parts={schema.parts} />
              )}
            </form.AppField>
          )}
          <HistoryProgress progress={progress} />
          <Group>
            <Button type="submit" loading={save.isPending} disabled={unavailable || busy}>
              {t(($) => $.settings.customerImport.save)}
            </Button>
            {!run.isPending && (
              <Button
                type="button"
                variant="default"
                disabled={unavailable || busy || changed || !settings.syncMode}
                onClick={() => {
                  run.mutate(progress.complete)
                }}
              >
                {runLabel}
              </Button>
            )}
          </Group>
        </Stack>
      </SaveForm>
      {run.isPending && (
        <Group mt="sm">
          <Button type="button" variant="default" onClick={run.pause}>
            {t(($) => $.settings.orderImport.pause)}
          </Button>
        </Group>
      )}
      <form.AppForm>
        <form.LeaveGuard
          message={t(($) => $.leave.message)}
          pending={save.isPending || run.isPending}
        />
      </form.AppForm>
    </>
  )
}

function HistoryProgress({ progress }: { progress: EventImportProgress }) {
  const { t } = useTranslation()
  return (
    <>
      {progress.started && (
        <Text size="sm" component="output">
          {t(($) => $.settings.eventImport.summary, {
            recorded: progress.recorded,
            skipped: progress.skipped,
          })}
        </Text>
      )}
      {progress.failed && <Alert color="red">{t(($) => $.settings.eventImport.error)}</Alert>}
      {progress.complete && <Text size="sm">{t(($) => $.settings.customerImport.complete)}</Text>}
    </>
  )
}

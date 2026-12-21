import { Button, Group, Radio, Stack, Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { refusedBy } from '../../../forms/refusals.ts'
import type { Refused } from '../../../forms/refusals.ts'
import { SaveForm } from '../../../forms/SaveForm.tsx'
import { schemaDefaults, useSchemaParts } from '../../../forms/schemaForm.ts'
import { useAppForm } from '../../../forms/useAppForm.ts'
import { RunOrderImportInput as zRunOrderImportInput } from '../../../generated/site-orval/forms.ts'
import type { RunOrderImportInput, SiteImportStream } from '../../../generated/site-orval/models.ts'
import {
  getSiteConnectionsGetOrderImportSuspenseQueryOptions,
  siteConnectionsRunOrderImport,
} from '../../../generated/site-orval/site-connections/site-connections.ts'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { useImportRun } from './useImportRun.ts'

interface OrderImportProps {
  workspaceId: string
  connectionId: string
  stream: SiteImportStream
  unavailable: boolean
}

export function OrderImport(props: OrderImportProps) {
  const { t } = useTranslation()
  return (
    <QueryBoundary
      fallback={<BlockSkeleton />}
      errorTitle={t(($) => $.settings.orderImport.retryStatus)}
    >
      <OrderImportForm {...props} />
    </QueryBoundary>
  )
}

function OrderImportForm({ workspaceId, connectionId, stream, unavailable }: OrderImportProps) {
  const { t } = useTranslation()
  const feedback = useMutationFeedback()
  const schema = useSchemaParts()
  const params = { streamId: stream.id }
  const { data: saved } = useSuspenseQuery(
    getSiteConnectionsGetOrderImportSuspenseQueryOptions(workspaceId, connectionId, params),
  )
  const initial: RunOrderImportInput = {
    syncMode: saved.syncMode || stream.syncModes[0] || '',
    parameters: saved.syncMode ? saved.parameters : schemaDefaults(stream.parametersSchema),
  }
  const form = useAppForm({
    defaultValues: initial,
    validators: {
      onDynamic: zRunOrderImportInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, submit(value)),
    },
  })
  const run = useImportRun(
    async (data: RunOrderImportInput, first, signal) =>
      siteConnectionsRunOrderImport(
        workspaceId,
        connectionId,
        { ...data, restart: first && Boolean(data.restart) },
        params,
        { signal },
      ),
    (error) =>
      feedback.error(
        error,
        t(($) => $.settings.orderImport.error),
        form,
      ),
  )
  const status = run.progress ?? saved
  async function submit(value: RunOrderImportInput) {
    const result = await run.mutateAsync({ ...value, restart: status.complete })
    if (result) {
      form.reset({ syncMode: result.syncMode, parameters: result.parameters })
    }
  }

  return (
    <>
      <SaveForm form={form} pending={run.isPending}>
        <Stack>
          <Text size="sm">{t(($) => $.settings.orderImport.description)}</Text>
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
          {status.started && (
            <Text size="sm" component="output">
              {t(($) => $.settings.orderImport.processed, { count: status.processed })}
            </Text>
          )}
          {status.failed && (
            <Text size="sm" component="output">
              {t(($) => $.settings.orderImport.error)}
            </Text>
          )}
          {status.complete && <Text size="sm">{t(($) => $.settings.orderImport.complete)}</Text>}
          <Group>
            {!run.isPending && (
              <Button type="submit" disabled={unavailable}>
                {status.started && !status.complete
                  ? t(($) => $.settings.orderImport.resume)
                  : t(($) => $.settings.orderImport.start)}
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
        <form.LeaveGuard message={t(($) => $.leave.message)} pending={run.isPending} />
      </form.AppForm>
    </>
  )
}

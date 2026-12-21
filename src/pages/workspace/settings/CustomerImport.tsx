import { Alert, Button, Checkbox, Group, Radio, Stack, Text } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { refusedBy } from '../../../forms/refusals.ts'
import type { Refused } from '../../../forms/refusals.ts'
import { SaveForm } from '../../../forms/SaveForm.tsx'
import { schemaDefaults, useSchemaParts } from '../../../forms/schemaForm.ts'
import { useAppForm } from '../../../forms/useAppForm.ts'
import { SetCustomerImportInput as zSetCustomerImportInput } from '../../../generated/site-orval/forms.ts'
import type {
  CustomerImportField,
  CustomerImportPage,
  SetCustomerImportInput,
  SiteImportStream,
} from '../../../generated/site-orval/models.ts'
import {
  getSiteConnectionsGetCustomerImportSuspenseQueryOptions,
  siteConnectionsRunCustomerImport,
  useSiteConnectionsCreateCustomerImportPreview,
  useSiteConnectionsUpdateCustomerImport,
} from '../../../generated/site-orval/site-connections/site-connections.ts'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'
import { useImportRun } from './useImportRun.ts'

interface CustomerImportProps {
  workspaceId: string
  connectionId: string
  stream: SiteImportStream
  unavailable: boolean
}

export function CustomerImport(props: CustomerImportProps) {
  const { t } = useTranslation()
  return (
    <QueryBoundary
      fallback={<BlockSkeleton />}
      errorTitle={t(($) => $.settings.customerImport.error)}
    >
      <CustomerImportForm {...props} />
    </QueryBoundary>
  )
}

function CustomerImportForm({
  workspaceId,
  connectionId,
  stream,
  unavailable,
}: CustomerImportProps) {
  const { t } = useTranslation()
  const feedback = useMutationFeedback()
  const params = { streamId: stream.id }
  const path = { workspaceId, connectionId, params }
  const query = getSiteConnectionsGetCustomerImportSuspenseQueryOptions(
    workspaceId,
    connectionId,
    params,
  )
  const { data: settings } = useSuspenseQuery(query)
  const schema = useSchemaParts()
  const [examples, setExamples] = useState<CustomerImportField[]>([])
  const [nextPreview, setNextPreview] = useState('')
  const errorTitle = t(($) => $.settings.customerImport.error)
  const labels = new Map([
    ['email', t(($) => $.contactCsvExport.columns.email)],
    ['phone', t(($) => $.contactCsvExport.columns.phone)],
    ['firstName', t(($) => $.contactCsvExport.columns.firstName)],
    ['lastName', t(($) => $.contactCsvExport.columns.lastName)],
    ['locale', t(($) => $.contactCsvExport.columns.locale)],
  ])
  const initial: SetCustomerImportInput = {
    mode: settings.mode,
    fields: settings.fields,
    syncMode: settings.syncMode || stream.syncModes[0] || '',
    parameters: settings.syncMode ? settings.parameters : schemaDefaults(stream.parametersSchema),
  }
  const form = useAppForm({
    defaultValues: initial,
    validators: {
      onDynamic: zSetCustomerImportInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, submit(value)),
    },
  })
  const save = useSiteConnectionsUpdateCustomerImport({
    mutation: {
      onSuccess: (saved) => {
        form.reset({
          mode: saved.mode,
          fields: saved.fields,
          syncMode: saved.syncMode,
          parameters: saved.parameters,
        })
        feedback.success(t(($) => $.settings.customerImport.saved))
      },
      onError: (error) => feedback.error(error, errorTitle, form),
    },
  })
  async function submit(value: SetCustomerImportInput) {
    return save.mutateAsync({
      ...path,
      data: { ...value, fields: value.mode === 'manual' ? value.fields : [] },
    })
  }

  const preview = useSiteConnectionsCreateCustomerImportPreview({
    mutation: {
      meta: { invalidates: false },
      onSuccess: (data, input) => {
        setExamples((old) => {
          const fields = new Map((input.data.pageToken ? old : []).map((item) => [item.key, item]))
          for (const item of data.fields) {
            if (!fields.get(item.key)?.example) {
              fields.set(item.key, item)
            }
          }
          return [...fields.values()]
        })
        setNextPreview(data.nextPageToken)
      },
      onError: (error) => feedback.error(error, errorTitle),
    },
  })

  const run = useImportRun(
    async (restart: boolean, first, signal) =>
      siteConnectionsRunCustomerImport(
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
  const mode = useSelector(form.store, (state) => state.values.mode)
  const busy = preview.isPending || save.isPending || run.isPending
  const fields = new Map([
    ...[...labels.keys(), ...settings.fields].map((key) => [key, ''] as const),
    ...examples.map((item) => [item.key, item.example] as const),
  ])

  function previewFields(pageToken = '') {
    if (schema.parts.valid()) {
      const { syncMode, parameters } = form.state.values
      preview.mutate({ ...path, data: { syncMode, parameters, pageToken } })
    }
  }

  return (
    <>
      <SaveForm form={form} pending={busy}>
        <Stack>
          <Text variant="description">{t(($) => $.settings.customerImport.notice)}</Text>
          <form.AppField name="syncMode">
            {(field) => (
              <field.RadioGroupField label={t(($) => $.settings.customerImport.syncMode)}>
                <Stack gap="xs" mt="xs">
                  {stream.syncModes.map((syncMode) => (
                    <Radio key={syncMode} value={syncMode} label={syncMode} />
                  ))}
                </Stack>
              </field.RadioGroupField>
            )}
          </form.AppField>
          {stream.parametersSchema && (
            <form.AppField name="parameters" validators={schema.validators}>
              {(field) => (
                <field.SchemaField schema={stream.parametersSchema} parts={schema.parts} />
              )}
            </form.AppField>
          )}
          <form.AppField name="mode">
            {(field) => (
              <field.RadioGroupField label={t(($) => $.settings.customerImport.mode)}>
                <Stack gap="xs" mt="xs">
                  <Radio value="disabled" label={t(($) => $.settings.customerImport.disabled)} />
                  <Radio value="all" label={t(($) => $.settings.customerImport.all)} />
                  <Radio value="manual" label={t(($) => $.settings.customerImport.manual)} />
                </Stack>
              </field.RadioGroupField>
            )}
          </form.AppField>
          {mode === 'manual' ? (
            <form.AppField name="fields">
              {(field) => (
                <Checkbox.Group value={field.state.value} onChange={field.handleChange}>
                  <Stack gap="xs">
                    {[...fields].map(([key, example]) => (
                      <Checkbox
                        key={key}
                        value={key}
                        label={labels.get(key) ?? key}
                        description={example}
                      />
                    ))}
                  </Stack>
                  <field.ErrorText />
                </Checkbox.Group>
              )}
            </form.AppField>
          ) : (
            examples.map(({ key, example }) => (
              <Text key={key} size="sm">
                <Text component="span" fw={500}>
                  {labels.get(key) ?? key}
                </Text>{' '}
                <Text component="span">{example}</Text>
              </Text>
            ))
          )}
          <Group>
            <Button
              type="button"
              variant="default"
              disabled={unavailable || busy}
              onClick={() => previewFields()}
            >
              {t(($) => $.settings.customerImport.load)}
            </Button>
            {nextPreview && (
              <Button
                type="button"
                variant="default"
                disabled={unavailable || busy}
                onClick={() => previewFields(nextPreview)}
              >
                {t(($) => $.settings.customerImport.more)}
              </Button>
            )}
          </Group>
          <CustomerImportProgress progress={progress} />
          <Group>
            <Button type="submit" loading={save.isPending} disabled={unavailable || busy}>
              {t(($) => $.settings.customerImport.save)}
            </Button>
            {!run.isPending && (
              <Button
                type="button"
                variant="default"
                disabled={unavailable || busy || changed || mode === 'disabled'}
                onClick={() => run.mutate(progress.complete)}
              >
                <CustomerImportRunLabel progress={progress} />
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

function CustomerImportProgress({ progress }: { progress: CustomerImportPage }) {
  const { t } = useTranslation()
  if (!progress.started) {
    return null
  }
  const { created, updated, skipped } = progress
  return (
    <>
      <Text size="sm" component="output">
        {t(($) => $.settings.customerImport.summary, { created, updated, skipped })}
      </Text>
      {progress.failed && <Alert color="red">{t(($) => $.settings.customerImport.error)}</Alert>}
      {progress.complete && <Text size="sm">{t(($) => $.settings.customerImport.complete)}</Text>}
    </>
  )
}

function CustomerImportRunLabel({ progress }: { progress: CustomerImportPage }) {
  const { t } = useTranslation()
  if (progress.failed) {
    return t(($) => $.settings.customerImport.retry)
  }
  if (progress.started && !progress.complete) {
    return t(($) => $.settings.orderImport.resume)
  }
  return t(($) => $.settings.customerImport.run)
}

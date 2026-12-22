import { Alert, Button, Checkbox, Group, Radio, Stack, Text } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useIsMutating, useSuspenseQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import { refusedBy, submitRefusals } from '../../../forms/refusals.ts'
import type { Refused } from '../../../forms/refusals.ts'
import { SaveForm } from '../../../forms/SaveForm.tsx'
import { schemaDefaults, useSchemaParts } from '../../../forms/schemaForm.ts'
import { useAppForm, withForm } from '../../../forms/useAppForm.ts'
import { SetStreamImportInput as zSetStreamImportInput } from '../../../generated/site-orval/forms.ts'
import type {
  CustomerImportField,
  SetStreamImportInput,
  SiteImportStream,
  StreamImport as StreamImportRead,
} from '../../../generated/site-orval/models.ts'
import {
  getSiteStreamImportsGetSuspenseQueryOptions,
  useSiteStreamImportsCreatePreview,
  useSiteStreamImportsPause,
  useSiteStreamImportsResume,
  useSiteStreamImportsStart,
  useSiteStreamImportsUpdate,
} from '../../../generated/site-orval/site-connections/site-connections.ts'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'

/** How often a running import is asked how far it is: the server reads it on by itself. */
const PROGRESS_REFETCH_MS = 2000

interface StreamImportProps {
  workspaceId: string
  connectionId: string
  stream: SiteImportStream
  /** Whether the Member may configure, start and pause the import; the rest only see it. */
  canManage: boolean
  /** Whether the account cannot read the stream now. */
  unavailable: boolean
}

export function StreamImport(props: StreamImportProps) {
  const { t } = useTranslation()
  return (
    <QueryBoundary
      fallback={<BlockSkeleton />}
      errorTitle={t(($) => $.settings.streamImport.error)}
    >
      <StreamImportDetails {...props} />
    </QueryBoundary>
  )
}

function StreamImportDetails(props: StreamImportProps) {
  const { t } = useTranslation()
  const params = [props.workspaceId, props.connectionId, props.stream.id] as const
  const { data: run } = useSuspenseQuery({
    ...getSiteStreamImportsGetSuspenseQueryOptions(...params),
    refetchInterval: (query) =>
      query.state.data?.state === 'running' ? PROGRESS_REFETCH_MS : false,
  })
  return (
    <Stack>
      <Text variant="description">
        {props.stream.reader === 'customers' && t(($) => $.settings.streamImport.customersNotice)}
        {props.stream.reader === 'events' && t(($) => $.settings.streamImport.eventsNotice)}
        {props.stream.reader === 'orders' && t(($) => $.settings.streamImport.ordersNotice)}
      </Text>
      <LaterChanges reconciliation={props.stream.reconciliation} />
      {props.unavailable && <Alert>{t(($) => $.settings.streamImport.unavailable)}</Alert>}
      <ImportProgress reader={props.stream.reader} run={run} />
      {props.canManage && <ImportControls {...props} run={run} />}
    </Stack>
  )
}

/** Whether the app reads the stream's later changes by itself, and how often. */
function LaterChanges({
  reconciliation,
}: {
  reconciliation: SiteImportStream['reconciliation'] | undefined
}) {
  const { t } = useTranslation()
  if (!reconciliation) {
    return <Text size="sm">{t(($) => $.settings.streamImport.reconciliation.byHand)}</Text>
  }
  const { everyMinutes, whileSubscribed } = reconciliation
  const unit = everyMinutes % 60 === 0 ? 'hours' : 'minutes'
  const count = unit === 'hours' ? everyMinutes / 60 : everyMinutes
  const starts = whileSubscribed ? 'whileSubscribed' : 'afterImport'
  return (
    <Text size="sm">
      {t(($) => $.settings.streamImport.reconciliation[starts][unit], { count })}
    </Text>
  )
}

function ImportProgress({
  reader,
  run,
}: {
  reader: SiteImportStream['reader']
  run: StreamImportRead
}) {
  const { t } = useTranslation()
  if (run.state === 'idle') {
    return null
  }
  const { created, updated, skipped, processed } = run.progress
  return (
    <>
      <Text size="sm" component="output">
        {reader === 'customers' &&
          t(($) => $.settings.streamImport.customers, { created, updated, skipped })}
        {reader === 'events' &&
          t(($) => $.settings.streamImport.events, { recorded: created, skipped })}
        {reader === 'orders' && t(($) => $.settings.streamImport.orders, { count: processed })}
      </Text>
      {run.state === 'failed' ? (
        <Alert color="red">{t(($) => $.settings.streamImport.state.failed)}</Alert>
      ) : (
        <Text size="sm">{t(($) => $.settings.streamImport.state[run.state])}</Text>
      )}
    </>
  )
}

// The values the parts of the configuration are typed by (withForm).
const noFields: string[] = []
const configuration: SetStreamImportInput = {
  syncMode: '',
  parameters: {},
  mode: 'disabled',
  fields: [],
}

/** Which fields a stream of customers takes, over the fields a preview of the account finds. */
const CustomerFields = withForm({
  defaultValues: configuration,
  validators: { onSubmitAsync: submitRefusals },
  props: {
    path: { workspaceId: '', connectionId: '', streamId: '' },
    saved: noFields,
    disabled: false,
    schemaValid: (): boolean => true,
    onError: (_error: unknown): void => undefined,
  },
  render: function Render({ form, path, saved, disabled, schemaValid, onError }) {
    const { t } = useTranslation()
    const [examples, setExamples] = useState<CustomerImportField[]>([])
    const [nextPreview, setNextPreview] = useState('')
    const preview = useSiteStreamImportsCreatePreview({
      mutation: {
        meta: { invalidates: false },
        onSuccess: (data, input) => {
          setExamples((old) => {
            const found = new Map((input.data.pageToken ? old : []).map((item) => [item.key, item]))
            for (const item of data.fields) {
              if (!found.get(item.key)?.example) {
                found.set(item.key, item)
              }
            }
            return [...found.values()]
          })
          setNextPreview(data.nextPageToken)
        },
        onError,
      },
    })
    const mode = useSelector(form.store, (state) => state.values.mode)
    const labels = new Map([
      ['email', t(($) => $.contactCsvExport.columns.email)],
      ['phone', t(($) => $.contactCsvExport.columns.phone)],
      ['firstName', t(($) => $.contactCsvExport.columns.firstName)],
      ['lastName', t(($) => $.contactCsvExport.columns.lastName)],
      ['locale', t(($) => $.contactCsvExport.columns.locale)],
    ])
    const fields = new Map([
      ...[...labels.keys(), ...saved].map((key) => [key, ''] as const),
      ...examples.map((item) => [item.key, item.example] as const),
    ])
    function previewFields(pageToken = '') {
      if (schemaValid()) {
        const { syncMode, parameters } = form.state.values
        preview.mutate({ ...path, data: { syncMode, parameters, pageToken } })
      }
    }

    return (
      <>
        <form.AppField name="mode">
          {(field) => (
            <field.RadioGroupField label={t(($) => $.settings.streamImport.mode)}>
              <Stack gap="xs" mt="xs">
                <Radio value="disabled" label={t(($) => $.settings.streamImport.disabled)} />
                <Radio value="all" label={t(($) => $.settings.streamImport.all)} />
                <Radio value="manual" label={t(($) => $.settings.streamImport.manual)} />
              </Stack>
            </field.RadioGroupField>
          )}
        </form.AppField>
        {mode === 'manual' ? (
          <form.AppField name="fields">
            {(field) => (
              <Checkbox.Group value={field.state.value ?? []} onChange={field.handleChange}>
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
            disabled={disabled}
            onClick={() => previewFields()}
          >
            {t(($) => $.settings.streamImport.preview)}
          </Button>
          {nextPreview && (
            <Button
              type="button"
              variant="default"
              disabled={disabled}
              onClick={() => previewFields(nextPreview)}
            >
              {t(($) => $.settings.streamImport.more)}
            </Button>
          )}
        </Group>
      </>
    )
  },
})
function ImportControls({
  workspaceId,
  connectionId,
  stream,
  unavailable,
  run,
}: StreamImportProps & { run: StreamImportRead }) {
  const { t } = useTranslation()
  const feedback = useMutationFeedback()
  const schema = useSchemaParts()
  const path = { workspaceId, connectionId, streamId: stream.id }
  const errorTitle = t(($) => $.settings.streamImport.error)
  const customers = stream.reader === 'customers'
  const initial: SetStreamImportInput = {
    syncMode: run.syncMode || stream.syncModes[0] || '',
    parameters: run.syncMode ? run.parameters : schemaDefaults(stream.parametersSchema),
    ...(customers && { mode: run.mode, fields: run.fields }),
  }
  const form = useAppForm({
    defaultValues: initial,
    validators: {
      onDynamic: zSetStreamImportInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, submit(value)),
    },
  })
  const save = useSiteStreamImportsUpdate({
    mutation: {
      onSuccess: (saved) => {
        form.reset({
          syncMode: saved.syncMode,
          parameters: saved.parameters,
          ...(customers && { mode: saved.mode, fields: saved.fields }),
        })
        feedback.success(t(($) => $.settings.streamImport.saved))
      },
      onError: (error) => feedback.error(error, errorTitle, form),
    },
  })
  async function submit(value: SetStreamImportInput) {
    return save.mutateAsync({
      ...path,
      data: { ...value, ...(customers && value.mode !== 'manual' && { fields: [] }) },
    })
  }
  const onError = (error: unknown) => feedback.error(error, errorTitle)
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)
  const mode = useSelector(form.store, (state) => state.values.mode)
  // Every mutation of an import: a run is neither driven nor edited while one is on its way.
  const busy =
    useIsMutating({
      predicate: (mutation) =>
        String(mutation.options.mutationKey?.[0]).startsWith('siteStreamImports'),
    }) > 0

  return (
    <>
      <SaveForm form={form} pending={busy}>
        <Stack>
          {(customers || stream.syncModes.length > 1) && (
            <form.AppField name="syncMode">
              {(field) => (
                <field.RadioGroupField label={t(($) => $.settings.streamImport.syncMode)}>
                  <Stack gap="xs" mt="xs">
                    {stream.syncModes.map((syncMode) => (
                      <Radio key={syncMode} value={syncMode} label={syncMode} />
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
          {customers && (
            <CustomerFields
              form={form}
              path={path}
              saved={run.fields}
              disabled={unavailable || busy}
              schemaValid={() => schema.parts.valid()}
              onError={onError}
            />
          )}
          <Group>
            <Button type="submit" loading={save.isPending} disabled={unavailable || busy}>
              {t(($) => $.settings.streamImport.save)}
            </Button>
            <RunButton
              state={run.state}
              path={path}
              busy={busy}
              blocked={unavailable || changed}
              startable={Boolean(run.syncMode) && !(customers && mode === 'disabled')}
              onError={onError}
            />
          </Group>
        </Stack>
      </SaveForm>
      <form.AppForm>
        <form.LeaveGuard message={t(($) => $.leave.message)} pending={save.isPending} />
      </form.AppForm>
    </>
  )
}

interface StreamPath {
  workspaceId: string
  connectionId: string
  streamId: string
}

/** The one thing that can be done with the run as it stands: start, pause or resume it. */
function RunButton(props: {
  state: StreamImportRead['state']
  path: StreamPath
  busy: boolean
  /** Whether nothing may set it running: unsaved settings, or an account that cannot read. */
  blocked: boolean
  startable: boolean
  onError: (error: unknown) => void
}) {
  const { t } = useTranslation()
  const mutation = { onError: props.onError }
  const start = useSiteStreamImportsStart({ mutation })
  const pause = useSiteStreamImportsPause({ mutation })
  const resume = useSiteStreamImportsResume({ mutation })
  const starts = {
    action: start,
    label: t(($) => $.settings.streamImport.start),
    disabled: props.blocked || !props.startable,
  }
  const resumes = {
    action: resume,
    label: t(($) => $.settings.streamImport.resume),
    disabled: props.blocked,
  }
  const { action, label, disabled } = {
    idle: starts,
    complete: starts,
    running: { action: pause, label: t(($) => $.settings.streamImport.pause), disabled: false },
    paused: resumes,
    failed: resumes,
  }[props.state]
  return (
    <Button
      type="button"
      variant="default"
      loading={action.isPending}
      disabled={disabled || props.busy}
      onClick={() => action.mutate(props.path)}
    >
      {label}
    </Button>
  )
}

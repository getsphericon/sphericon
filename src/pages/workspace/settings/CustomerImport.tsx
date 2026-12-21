import { Button, Checkbox, Group, Radio, Stack, Text } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { LeaveDialog } from '../../../components/LeaveDialog.tsx'
import { refusedBy } from '../../../forms/refusals.ts'
import type { Refused } from '../../../forms/refusals.ts'
import { SaveForm } from '../../../forms/SaveForm.tsx'
import { useAppForm } from '../../../forms/useAppForm.ts'
import { CustomerImportSettings as zCustomerImportSettings } from '../../../generated/site-orval/forms.ts'
import type {
  CustomerImportField,
  CustomerImportSettings,
} from '../../../generated/site-orval/models.ts'
import {
  siteConnectionsRunCustomerImport,
  useSiteConnectionsCreateCustomerImportPreview,
  useSiteConnectionsUpdateCustomerImport,
  useSiteConnectionsRunCustomerImport,
} from '../../../generated/site-orval/site-connections/site-connections.ts'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'

export function CustomerImport({
  workspaceId,
  connectionId,
}: {
  workspaceId: string
  connectionId: string
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const [settings, setSettings] = useState<CustomerImportSettings>()
  const [fields, setFields] = useState<CustomerImportField[]>([])
  const [nextPreview, setNextPreview] = useState('')
  const path = { workspaceId, connectionId }
  const errorTitle = t(($) => $.settings.customerImport.error)
  const preview = useSiteConnectionsCreateCustomerImportPreview({
    mutation: {
      meta: { invalidates: false },
      onSuccess: (data, request) => {
        if (!request.data.pageToken) {
          setSettings(data.settings)
        }
        setFields((previous) => {
          const known = new Map(previous.map((field) => [field.key, field]))
          for (const field of data.fields) {
            if (!known.get(field.key)?.example) {
              known.set(field.key, field)
            }
          }
          for (const key of data.settings.fields) {
            if (!known.has(key)) {
              known.set(key, { key, example: '' })
            }
          }
          return [...known.values()]
        })
        setNextPreview(data.nextPageToken)
      },
      onError: (error) => actionFeedback.error(error, errorTitle),
    },
  })
  return (
    <Stack>
      <Text variant="description">{t(($) => $.settings.customerImport.notice)}</Text>
      {settings ? (
        <CustomerImportSettingsForm
          initial={settings}
          onSaved={setSettings}
          fields={fields}
          path={path}
          previewBusy={preview.isPending}
          loadMore={
            nextPreview
              ? () =>
                  preview.mutate({
                    workspaceId: path.workspaceId,
                    connectionId: path.connectionId,
                    data: { pageToken: nextPreview },
                  })
              : undefined
          }
        />
      ) : (
        <Button
          loading={preview.isPending}
          onClick={() =>
            preview.mutate({
              workspaceId: path.workspaceId,
              connectionId: path.connectionId,
              data: {},
            })
          }
        >
          {t(($) => $.settings.customerImport.load)}
        </Button>
      )}
    </Stack>
  )
}

function CustomerImportSettingsForm({
  initial,
  onSaved,
  fields,
  path,
  previewBusy,
  loadMore,
}: {
  initial: CustomerImportSettings
  onSaved: (settings: CustomerImportSettings) => void
  fields: CustomerImportField[]
  path: { workspaceId: string; connectionId: string }
  previewBusy: boolean
  loadMore: (() => void) | undefined
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const commonLabels = new Map([
    ['email', t(($) => $.contactCsvExport.columns.email)],
    ['phone', t(($) => $.contactCsvExport.columns.phone)],
    ['firstName', t(($) => $.contactCsvExport.columns.firstName)],
    ['lastName', t(($) => $.contactCsvExport.columns.lastName)],
    ['locale', t(($) => $.contactCsvExport.columns.locale)],
  ])
  const errorTitle = t(($) => $.settings.customerImport.error)
  const form = useAppForm({
    defaultValues: initial,
    validators: {
      onDynamic: zCustomerImportSettings,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, submit(value)),
    },
  })
  const save = useSiteConnectionsUpdateCustomerImport({
    mutation: {
      onSuccess: (_data, request) => {
        actionFeedback.success(t(($) => $.settings.customerImport.saved))

        onSaved(request.data)
        form.reset(request.data)
      },
      onError: (error) => actionFeedback.error(error, errorTitle, form),
    },
  })
  async function submit(value: CustomerImportSettings) {
    await save.mutateAsync({
      workspaceId: path.workspaceId,
      connectionId: path.connectionId,
      data: { ...value, fields: value.mode === 'manual' ? value.fields : [] },
    })
  }
  const run = useSiteConnectionsRunCustomerImport({
    mutation: {
      mutationFn: async () => {
        let pageToken: string | undefined
        let created = 0
        let updated = 0
        let skipped = 0
        const seen = new Set<string>()
        do {
          // oxlint-disable-next-line eslint/no-await-in-loop -- Each page supplies the next page token.
          const data = await siteConnectionsRunCustomerImport(
            path.workspaceId,
            path.connectionId,
            pageToken ? { pageToken } : {},
          )
          created += data.created
          updated += data.updated
          skipped += data.skipped
          pageToken = data.nextPageToken
          if (seen.has(pageToken)) {
            throw new Error('The provider returned a repeated customer page token')
          }
          seen.add(pageToken)
        } while (pageToken)
        return { created, updated, skipped, nextPageToken: '' }
      },
      onSuccess: ({ created, updated, skipped }) =>
        actionFeedback.success(
          t(($) => $.settings.customerImport.summary, { created, updated, skipped }),
        ),
      onError: (error) => actionFeedback.error(error, errorTitle),
    },
  })

  const busy = previewBusy || save.isPending || run.isPending
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)
  const mode = useSelector(form.store, (state) => state.values.mode)

  return (
    <>
      <SaveForm form={form} pending={busy}>
        <Stack>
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
          <form.AppField name="fields">
            {(field) => (
              <>
                {mode === 'manual' ? (
                  <Checkbox.Group value={field.state.value} onChange={field.handleChange}>
                    <Stack gap="xs">
                      {fields.map(({ key, example }) => (
                        <Checkbox
                          key={key}
                          value={key}
                          label={commonLabels.get(key) ?? key}
                          description={example}
                        />
                      ))}
                    </Stack>
                  </Checkbox.Group>
                ) : (
                  <Stack gap="xs">
                    {fields.map(({ key, example }) => (
                      <Text key={key} size="sm">
                        <Text component="span" fw={500}>
                          {commonLabels.get(key) ?? key}
                        </Text>{' '}
                        <Text component="span">{example}</Text>
                      </Text>
                    ))}
                  </Stack>
                )}
                <field.ErrorText />
              </>
            )}
          </form.AppField>
          {loadMore && (
            <Button type="button" variant="default" loading={previewBusy} onClick={loadMore}>
              {t(($) => $.settings.customerImport.more)}
            </Button>
          )}
          <Group>
            <Button type="submit" loading={save.isPending} disabled={!changed}>
              {t(($) => $.settings.customerImport.save)}
            </Button>
            <Button
              type="button"
              variant="default"
              loading={run.isPending}
              disabled={changed || mode === 'disabled'}
              onClick={() =>
                run.mutate({
                  workspaceId: path.workspaceId,
                  connectionId: path.connectionId,
                  data: {},
                })
              }
            >
              {t(($) => $.settings.customerImport.run)}
            </Button>
          </Group>
        </Stack>
      </SaveForm>
      <LeaveDialog dirty={changed && !save.isPending} message={t(($) => $.leave.message)} />
    </>
  )
}

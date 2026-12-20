import { Button, Checkbox, Group, Radio, Stack, Text } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { LeaveDialog } from '../../../components/LeaveDialog.tsx'
import { refusedBy } from '../../../forms/refusals.ts'
import type { Refused } from '../../../forms/refusals.ts'
import { SaveForm } from '../../../forms/SaveForm.tsx'
import { useAppForm } from '../../../forms/useAppForm.ts'
import {
  siteConnectionsCreateCustomerImportPreviewMutation,
  siteConnectionsRunCustomerImportMutation,
  siteConnectionsUpdateCustomerImportMutation,
} from '../../../generated/site/@tanstack/react-query.gen.ts'
import { siteConnectionsRunCustomerImport } from '../../../generated/site/sdk.gen.ts'
import type {
  CustomerImportField,
  CustomerImportSettings,
} from '../../../generated/site/types.gen.ts'
import { zCustomerImportSettings } from '../../../generated/site/zod.gen.ts'
import { useResourceMutation } from '../../../hooks/useResourceMutation.ts'

export function CustomerImport({
  workspaceId,
  connectionId,
}: {
  workspaceId: string
  connectionId: string
}) {
  const { t } = useTranslation()
  const [settings, setSettings] = useState<CustomerImportSettings>()
  const [fields, setFields] = useState<CustomerImportField[]>([])
  const [nextPreview, setNextPreview] = useState('')
  const path = { workspaceId, connectionId }
  const errorTitle = t(($) => $.settings.customerImport.error)
  const preview = useResourceMutation({
    mutation: siteConnectionsCreateCustomerImportPreviewMutation(),
    invalidate: false,
    errorTitle,
    onDone: (data, request) => {
      if (!request.body.pageToken) {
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
              ? () => preview.mutate({ path, body: { pageToken: nextPreview } })
              : undefined
          }
        />
      ) : (
        <Button loading={preview.isPending} onClick={() => preview.mutate({ path, body: {} })}>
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
  const save = useResourceMutation({
    mutation: siteConnectionsUpdateCustomerImportMutation(),
    errorTitle,
    successMessage: t(($) => $.settings.customerImport.saved),
    form,
    onDone: (_data, request) => {
      onSaved(request.body)
      form.reset(request.body)
    },
  })
  async function submit(value: CustomerImportSettings) {
    await save.mutateAsync({
      path,
      body: { ...value, fields: value.mode === 'manual' ? value.fields : [] },
    })
  }
  const run = useResourceMutation({
    mutation: {
      ...siteConnectionsRunCustomerImportMutation(),
      mutationFn: async (request) => {
        let pageToken: string | undefined
        let created = 0
        let updated = 0
        let skipped = 0
        const seen = new Set<string>()
        do {
          // oxlint-disable-next-line eslint/no-await-in-loop -- Each page supplies the next page token.
          const { data } = await siteConnectionsRunCustomerImport({
            ...request,
            body: pageToken ? { pageToken } : {},
            throwOnError: true,
          })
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
    },
    errorTitle,
    successMessage: ({ created, updated, skipped }) =>
      t(($) => $.settings.customerImport.summary, { created, updated, skipped }),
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
              onClick={() => run.mutate({ path, body: {} })}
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

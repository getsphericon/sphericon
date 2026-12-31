import {
  Alert,
  Badge,
  Button,
  Group,
  Progress,
  Radio,
  SimpleGrid,
  Stack,
  Table,
  Text,
  Title,
} from '@mantine/core'
import type { ComboboxData } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import {
  useQuery,
  useQueryClient,
  useSuspenseQueries,
  useSuspenseQuery,
} from '@tanstack/react-query'
import { useEffect, useRef } from 'react'
import { useTranslation } from 'react-i18next'

import { ApiErrorAlert } from '../../components/ApiErrorAlert.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { PageSkeleton } from '../../components/Skeletons.tsx'
import { StatusIndicator } from '../../components/StatusIndicator.tsx'
import type { StatusType } from '../../components/StatusIndicator.tsx'
import { refusedBy, submitRefusals } from '../../forms/refusals.ts'
import type { Refused } from '../../forms/refusals.ts'
import { SaveForm } from '../../forms/SaveForm.tsx'
import { useAppForm, withForm } from '../../forms/useAppForm.ts'
import {
  ContactImportDateFormat as zContactImportDateFormat,
  ContactImportDecimalSeparator as zContactImportDecimalSeparator,
  ContactImportMappingInput as zContactImportMappingInput,
  CustomFieldType as zCustomFieldType,
} from '../../generated/site-orval/forms.ts'
import type {
  ContactImportAttribute,
  ContactImportIssue,
  ContactImportKey,
  ContactImportMappingInput,
  ContactImportProgressState,
  ContactImportWarning,
  SiteContactImport,
  SiteContactImportPreview,
} from '../../generated/site-orval/models.ts'
import {
  getSiteContactImportsGetSuspenseQueryOptions,
  getSiteContactImportsPreviewSuspenseQueryOptions,
  useSiteContactImportsSaveMapping,
  useSiteContactImportsRun,
  useSiteContactImportsCreateReportLink,
  useSiteContactImportsCancel,
} from '../../generated/site-orval/site-contact-imports/site-contact-imports.ts'
import { getSiteContactsListQueryKey } from '../../generated/site-orval/site-contacts/site-contacts.ts'
import { getSiteCustomFieldsListSuspenseQueryOptions } from '../../generated/site-orval/site-custom-fields/site-custom-fields.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as contactsRoute } from '../../routes/workspaces/$workspaceId/contacts.tsx'
import { Route as importPageRoute } from '../../routes/workspaces/$workspaceId/contacts_/imports/$importId.tsx'
import { countryOptions } from '../../utils/countries.ts'
import { can } from '../../utils/permissions.ts'
import { workspaceOptions } from '../../utils/workspace.ts'
import { FactColumnFields } from './importFactEditor.tsx'
import {
  consent,
  emailVerified,
  engagementTracking,
  refusal,
  time,
  timesFacts,
} from './importFacts.ts'
import {
  addressColumn,
  asksWhetherVerified,
  blankMapping,
  columnHeading,
  columnFor,
  ignore,
  newCustomField,
  tags,
  targetOf,
  targets,
  writesDate,
} from './importMapping.ts'
import type { FieldOption, MappingColumn, MappingDraft } from './importMapping.ts'

// A CSV import's page (ADR 0138): the mapping of its columns and its preview before it runs, its
// progress while it runs, and what it wrote with its refused rows' report after.
export function ContactImportPage() {
  const { workspaceId, importId } = importPageRoute.useParams()
  const { t } = useTranslation()
  // The import's job adds Contacts after the write that started it, so leaving the page marks the
  // list of Contacts to be read again.
  const queryClient = useQueryClient()
  useEffect(
    () => () => {
      void queryClient.invalidateQueries({ queryKey: getSiteContactsListQueryKey(workspaceId) })
    },
    [queryClient, workspaceId],
  )
  return (
    <QueryBoundary fallback={<PageSkeleton />} errorTitle={t(($) => $.contactImports.loadError)}>
      <ImportView workspaceId={workspaceId} importId={importId} />
    </QueryBoundary>
  )
}

function ImportView({ workspaceId, importId }: { workspaceId: string; importId: string }) {
  const { t } = useTranslation()
  // A running import is read again every two seconds, to show its progress.
  const { data: imp } = useSuspenseQuery({
    ...getSiteContactImportsGetSuspenseQueryOptions(workspaceId, importId),
    refetchInterval: (query) => (query.state.data?.progressState === 'running' ? 2000 : false),
  })
  const editable = imp.progressState === 'uploaded' || imp.progressState === 'ready'
  return (
    <Stack flex={1}>
      <PageHeader
        trail={
          <AnchorLink to={contactsRoute.to} params={{ workspaceId }}>
            {t(($) => $.nav.contacts)}
          </AnchorLink>
        }
        title={t(($) => $.contactImports.title)}
        rightSection={<ProgressStatus progressState={imp.progressState} />}
      />
      <Text c="dimmed">
        {t(($) => $.contactImports.fileFacts, { rows: imp.rows, columns: imp.header.length })}
      </Text>
      {imp.malformedRows > 0 ? (
        <Alert color="yellow">
          {t(($) => $.contactImports.malformedRows, { count: imp.malformedRows })}
        </Alert>
      ) : null}
      {editable ? (
        <MappingForm workspaceId={workspaceId} imp={imp} />
      ) : (
        <RunView workspaceId={workspaceId} imp={imp} />
      )}
    </Stack>
  )
}

const PROGRESS_TYPES: Record<ContactImportProgressState, StatusType> = {
  uploaded: 'notStarted',
  ready: 'pending',
  running: 'inProgress',
  cancelled: 'stopped',
  failed: 'error',
  done: 'success',
}

function ProgressStatus({ progressState }: { progressState: ContactImportProgressState }) {
  const { t } = useTranslation()
  const labels: Record<ContactImportProgressState, string> = {
    uploaded: t(($) => $.contactImports.states.uploaded),
    ready: t(($) => $.contactImports.states.ready),
    running: t(($) => $.contactImports.states.running),
    cancelled: t(($) => $.contactImports.states.cancelled),
    failed: t(($) => $.contactImports.states.failed),
    done: t(($) => $.contactImports.states.done),
  }
  return (
    <StatusIndicator type={PROGRESS_TYPES[progressState]}>{labels[progressState]}</StatusIndicator>
  )
}

// The labels of what a column writes: the alias keys and core attributes by name.
function useTargetLabels() {
  const { t } = useTranslation()
  const keys: Record<ContactImportKey, string> = {
    subjectId: t(($) => $.contactImports.keys.subjectId),
    email: t(($) => $.contactImports.keys.email),
    phone: t(($) => $.contactImports.keys.phone),
  }
  const attributes: Record<ContactImportAttribute, string> = {
    firstName: t(($) => $.contactImports.attributes.firstName),
    lastName: t(($) => $.contactImports.attributes.lastName),
    timeZone: t(($) => $.contactImports.attributes.timeZone),
    country: t(($) => $.contactImports.attributes.country),
    locale: t(($) => $.contactImports.attributes.locale),
    city: t(($) => $.contactImports.attributes.city),
    avatar: t(($) => $.contactImports.attributes.avatar),
    birthday: t(($) => $.contactImports.attributes.birthday),
  }
  return { keys, attributes }
}

const columnProps: {
  // The column's place in the file, and the file's header.
  at: number
  header: string[]
  sample: string[]
  // The Workspace's Custom fields, and the targets a column may write as the type control lists
  // them.
  fields: FieldOption[]
  targetData: ComboboxData
  // Whether the Member holds suppressions:manage, without which a Suppression is not offered.
  canSuppress: boolean
  // The Workspace, whose Topics a refusal of a Topic offers.
  workspaceId: string
} = {
  at: 0,
  header: [],
  sample: [],
  fields: [],
  targetData: [],
  canSuppress: false,
  workspaceId: '',
}

// A column of the file, as rows of the mapping's table: what it writes (the column field itself,
// whose type control makes a column of the target chosen), the new Custom field it creates, its
// date format and the settings of a fact. A refusal of what it writes shows under its type
// control; a refusal of one of its fields under that field.
const ColumnFields = withForm({
  defaultValues: blankMapping,
  validators: { onDynamic: zContactImportMappingInput, onSubmitAsync: submitRefusals },
  props: columnProps,
  render: function Render({
    form,
    at,
    header,
    sample,
    fields,
    targetData,
    canSuppress,
    workspaceId,
  }) {
    const { t } = useTranslation()
    const { raw: rawHeading, position, name } = columnHeading(t, header, at)
    const mapped = t(($) => $.contactImports.mapped)
    const decisions: Record<ContactImportMappingInput['columns'][number]['kind'], string> = {
      undecided: t(($) => $.contactImports.undecided),
      ignore: t(($) => $.contactImports.skipped),
      key: mapped,
      attribute: mapped,
      customField: mapped,
      newCustomField: mapped,
      tags: mapped,
      refusal: mapped,
      consent: mapped,
      engagementTracking: mapped,
      time: mapped,
      emailVerified: mapped,
    }
    // The label of a date format is the format itself, a date and time named in words.
    const dateFormats = zContactImportDateFormat.options.map((format) => ({
      value: format,
      label: format === 'rfc3339' ? t(($) => $.contactImports.dateTime) : format,
    }))
    return (
      <form.AppField name={`columns[${at}]`}>
        {(field) => {
          const column = field.state.value
          return (
            <>
              <Table.Tr>
                <Table.Td>
                  <Text size="sm">{position}</Text>
                  <Text size="sm" c="dimmed" lineClamp={2}>
                    {sample[at]}
                  </Text>
                </Table.Td>
                <Table.Td>
                  <Badge variant="light">{decisions[column.kind]}</Badge>
                </Table.Td>
                <Table.Td>
                  <field.SelectOfField<MappingColumn>
                    aria-label={t(($) => $.contactImports.writesColumn, { column: name })}
                    data={targetData}
                    allowDeselect={false}
                    placeholder={t(($) => $.contactImports.chooseTarget)}
                    searchable
                    toOption={(value) => (value.kind === 'undecided' ? null : targetOf(value))}
                    fromOption={(target) =>
                      target === null ? column : columnFor(target, rawHeading, column)
                    }
                  />
                  {column.kind === 'newCustomField' ? (
                    <Stack gap="xs" mt="xs">
                      <form.AppField name={`columns[${at}].key`}>
                        {(key) => (
                          <key.TextField
                            label={t(($) => $.contactImports.newFieldKey)}
                            aria-label={t(($) => $.contactImports.newFieldKeyColumn, {
                              column: name,
                            })}
                            description={t(($) => $.contactImports.newFieldKeyHint)}
                          />
                        )}
                      </form.AppField>
                      <form.AppField name={`columns[${at}].label`}>
                        {(label) => (
                          <label.TextField
                            label={t(($) => $.contactImports.newFieldLabel)}
                            aria-label={t(($) => $.contactImports.newFieldLabelColumn, {
                              column: name,
                            })}
                          />
                        )}
                      </form.AppField>
                      <form.AppField name={`columns[${at}].type`}>
                        {(type) => (
                          <type.SelectField
                            label={t(($) => $.contactImports.newFieldType)}
                            aria-label={t(($) => $.contactImports.newFieldTypeColumn, {
                              column: name,
                            })}
                            data={zCustomFieldType.options.map((value) => ({
                              value,
                              label: t(($) => $.customFields.types[value]),
                            }))}
                            allowDeselect={false}
                          />
                        )}
                      </form.AppField>
                    </Stack>
                  ) : null}
                </Table.Td>
                <Table.Td>
                  {writesDate(column, fields) ? (
                    <form.AppField name={`columns[${at}].dateFormat`}>
                      {(format) => (
                        <format.SelectField
                          aria-label={t(($) => $.contactImports.dateFormatColumn, {
                            column: name,
                          })}
                          placeholder={t(($) => $.contactImports.chooseDateFormat)}
                          data={dateFormats}
                        />
                      )}
                    </form.AppField>
                  ) : (
                    '-'
                  )}
                </Table.Td>
              </Table.Tr>
              {timesFacts(column.kind) || column.kind === time || column.kind === emailVerified ? (
                <Table.Tr>
                  <Table.Td />
                  <Table.Td colSpan={3}>
                    <FactColumnFields
                      form={form}
                      at={at}
                      column={column}
                      name={name}
                      header={header}
                      canSuppress={canSuppress}
                      workspaceId={workspaceId}
                    />
                  </Table.Td>
                </Table.Tr>
              ) : null}
            </>
          )
        }}
      </form.AppField>
    )
  },
})

// The mapping of an import that has not run, edited as read and saved as it is held (ADR 0205, ADR
// 0206). Save blocks the form and sends its values; the mapping the server answered is the form's
// new start, so the form is clean once it is saved. Save also asks for its preview, and Run, which
// reads the saved mapping, waits for a save of the mapping as it stands.
function MappingForm({ workspaceId, imp }: { workspaceId: string; imp: SiteContactImport }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const labels = useTargetLabels()
  // Read side by side: one after the other, the preview would wait for the Custom fields.
  const [{ data: catalogue }, preview] = useSuspenseQueries({
    queries: [
      getSiteCustomFieldsListSuspenseQueryOptions(workspaceId),
      getSiteContactImportsPreviewSuspenseQueryOptions(workspaceId, imp.id),
    ],
  })
  const fields: FieldOption[] = catalogue.items
  // A column creates a Custom field only for a Member who manages them, as the API refuses
  // everyone else.
  const { data: workspace } = useQuery(workspaceOptions(workspaceId))
  const canCreateFields = can(workspace, 'custom_fields:manage')
  const canSuppress = can(workspace, 'suppressions:manage')
  const path = { workspaceId, importId: imp.id }
  const mapping: MappingDraft = imp.mapping
  const form = useAppForm({
    defaultValues: mapping,
    validators: {
      onDynamic: zContactImportMappingInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, saveMapping(zContactImportMappingInput.parse(value))),
    },
  })
  const save = useSiteContactImportsSaveMapping({
    mutation: {
      onSuccess: (saved) => form.reset(saved.mapping),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.contactImports.saveError),
          form,
        ),
    },
  })
  async function saveMapping(value: ContactImportMappingInput) {
    await save.mutateAsync({ ...path, data: value })
  }
  const run = useSiteContactImportsRun()
  // isDirty stays once a field changed, even when it is typed back; this follows the values.
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)
  const undecided = useSelector(form.store, (state) =>
    state.values.columns.some((column) => column.kind === 'undecided'),
  )
  const asksVerified = useSelector(form.store, (state) => asksWhetherVerified(state.values.columns))
  const addressAt = useSelector(form.store, (state) => addressColumn(state.values.columns))
  // The answer for the file is about one column of addresses, and is given again for another one
  // chosen here. A form at its defaults shows the saved mapping, read again with its own answer.
  const answeredFor = useRef(addressAt)
  useEffect(() => {
    if (answeredFor.current === addressAt) {
      return
    }
    answeredFor.current = addressAt
    if (!form.state.isDefaultValue) {
      form.setFieldValue('emailVerified', null)
    }
  }, [addressAt, form])
  const ready =
    (save.data?.progressState ?? imp.progressState) === 'ready' &&
    !changed &&
    !undecided &&
    !save.isPending
  function skipUndecided() {
    form.setFieldValue('columns', (columns) =>
      columns.map((column) => (column.kind === 'undecided' ? { kind: 'ignore' } : column)),
    )
  }
  const sample = imp.header.map(
    (_, at) => preview.data.rows.find((row) => row.cells[at]?.trim())?.cells[at] ?? '',
  )
  const all = targets(fields)
  const targetData = [
    { value: ignore, label: t(($) => $.contactImports.ignore) },
    { value: tags, label: t(($) => $.contactImports.tags) },
    {
      group: t(($) => $.contactImports.keysGroup),
      items: all.keys.map(({ value, key }) => ({ value, label: labels.keys[key] })),
    },
    {
      group: t(($) => $.contactImports.attributesGroup),
      items: all.attributes.map(({ value, attribute }) => ({
        value,
        label: labels.attributes[attribute],
      })),
    },
    {
      group: t(($) => $.contactImports.customFieldsGroup),
      items: [
        ...all.customFields.map(({ value, key }) => ({ value, label: key })),
        {
          value: newCustomField,
          label: t(($) => $.contactImports.newCustomField),
          disabled: !canCreateFields,
        },
      ],
    },
    {
      group: t(($) => $.contactImports.facts.group),
      items: [
        { value: refusal, label: t(($) => $.contactImports.facts.kinds.refusal) },
        { value: consent, label: t(($) => $.contactImports.facts.kinds.consent) },
        {
          value: engagementTracking,
          label: t(($) => $.contactImports.facts.kinds.engagementTracking),
        },
        { value: time, label: t(($) => $.contactImports.facts.kinds.time) },
      ],
    },
    { value: emailVerified, label: t(($) => $.contactImports.verified.kind) },
  ]

  // The preview is read, not edited, so it sits outside the form: a pending Save disables the
  // form's fieldset, which would take the preview's scrolling region out of the tab order.
  return (
    <Stack>
      <SaveForm form={form} pending={save.isPending}>
        <Stack>
          <form.AppForm>
            <form.LeaveGuard
              message={t(($) => $.contactImports.leaveMessage)}
              pending={save.isPending}
            />
          </form.AppForm>
          <Group justify="space-between">
            <Title order={2}>{t(($) => $.contactImports.mappingTitle)}</Title>
            <Button
              variant="default"
              disabled={!undecided || save.isPending}
              onClick={skipUndecided}
            >
              {t(($) => $.contactImports.skipUndecided)}
            </Button>
          </Group>
          {undecided ? <Text>{t(($) => $.contactImports.decisionsRequired)}</Text> : null}
          <Table>
            <Table.Thead>
              <Table.Tr>
                <Table.Th>{t(($) => $.contactImports.column)}</Table.Th>
                <Table.Th>{t(($) => $.contactImports.columnDecision)}</Table.Th>
                <Table.Th>{t(($) => $.contactImports.writes)}</Table.Th>
                <Table.Th>{t(($) => $.contactImports.dateFormat)}</Table.Th>
              </Table.Tr>
            </Table.Thead>
            <Table.Tbody>
              {imp.header.map((_, at) => (
                <ColumnFields
                  // oxlint-disable-next-line react/no-array-index-key -- a column is its place in the CSV, whose headers may repeat or be empty
                  key={at}
                  form={form}
                  at={at}
                  header={imp.header}
                  sample={sample}
                  fields={fields}
                  targetData={targetData}
                  canSuppress={canSuppress}
                  workspaceId={workspaceId}
                />
              ))}
            </Table.Tbody>
          </Table>

          <SimpleGrid cols={{ base: 1, sm: 2 }}>
            <form.AppField name="decimalSeparator">
              {(field) => (
                <field.SelectField
                  label={t(($) => $.contactImports.decimalSeparator)}
                  data={zContactImportDecimalSeparator.options.map((sep) => ({
                    value: sep,
                    label:
                      sep === 'point'
                        ? t(($) => $.contactImports.point)
                        : t(($) => $.contactImports.comma),
                  }))}
                  allowDeselect={false}
                />
              )}
            </form.AppField>
            <form.AppField name="defaultCountry">
              {(field) => (
                <field.SelectField
                  label={t(($) => $.contactImports.defaultCountry)}
                  description={t(($) => $.contactImports.defaultCountryHint)}
                  data={countryOptions}
                  searchable
                  clearable
                />
              )}
            </form.AppField>
            <form.AppField name="tag">
              {(field) => (
                <field.TextField
                  label={t(($) => $.contactImports.tag)}
                  description={t(($) => $.contactImports.tagHint)}
                />
              )}
            </form.AppField>
            <form.AppField name="onlyAddNew">
              {(field) => (
                <field.CheckboxField
                  mt="lg"
                  label={t(($) => $.contactImports.onlyAddNew)}
                  description={t(($) => $.contactImports.onlyAddNewHint)}
                />
              )}
            </form.AppField>
            <form.AppField name="asNewSignUps">
              {(field) => (
                <field.CheckboxField
                  mt="lg"
                  label={t(($) => $.contactImports.asNewSignUps)}
                  description={t(($) => $.contactImports.asNewSignUpsHint)}
                />
              )}
            </form.AppField>
          </SimpleGrid>

          {asksVerified ? (
            <form.AppField name="emailVerified">
              {(field) => (
                <field.RadioGroupOfField<boolean | null>
                  label={t(($) => $.contactImports.verified.question)}
                  description={
                    imp.emailVerifiedAnsweredBy !== null &&
                    field.state.value === imp.mapping.emailVerified &&
                    addressAt === addressColumn(imp.mapping.columns)
                      ? t(($) => $.contactImports.verified.answeredBy, {
                          name: imp.emailVerifiedAnsweredBy,
                        })
                      : t(($) => $.contactImports.verified.hint)
                  }
                  required
                  toOption={(value) => (value === null ? null : String(value))}
                  fromOption={(option) => option === 'true'}
                >
                  <Stack gap="xs" mt="xs">
                    <Radio value="true" label={t(($) => $.contactImports.verified.yes)} />
                    <Radio value="false" label={t(($) => $.contactImports.verified.no)} />
                  </Stack>
                </field.RadioGroupOfField>
              )}
            </form.AppField>
          ) : null}
          {canCreateFields ? null : (
            <Text c="dimmed">{t(($) => $.contactImports.newCustomFieldNeedsPermission)}</Text>
          )}
          {canSuppress ? null : (
            <Text c="dimmed">{t(($) => $.contactImports.facts.suppressionNeedsPermission)}</Text>
          )}
          {run.isError ? (
            <ApiErrorAlert error={run.error} title={t(($) => $.contactImports.runError)} />
          ) : null}
          <Group>
            <Button type="submit" variant="default" loading={save.isPending}>
              {t(($) => $.contactImports.preview)}
            </Button>
            {/* The run reads the saved mapping: it waits for this one to be saved and previewed. */}
            <Button disabled={!ready} loading={run.isPending} onClick={() => run.mutate(path)}>
              {t(($) => $.contactImports.run)}
            </Button>
          </Group>
          {preview.isError ? (
            <ApiErrorAlert error={preview.error} title={t(($) => $.contactImports.previewError)} />
          ) : null}
        </Stack>
      </SaveForm>
      <PreviewView header={imp.header} preview={preview.data} changed={changed} />
    </Stack>
  )
}

// What a row's issues say, joined: why it is refused, and each value it drops.
function issuesText(issues: ContactImportIssue[]): string {
  return issues.map((issue) => issue.message).join('; ')
}

// The warnings the disposable and role line words; a typo has a line of its own, with its
// suggestion.
const ADDRESS_TRAITS: Record<ContactImportWarning, boolean> = {
  disposable_email: true,
  role_email: true,
  email_typo: false,
}

function PreviewView({
  header,
  preview,
  changed,
}: {
  header: string[]
  preview: SiteContactImportPreview
  changed: boolean
}) {
  const { t } = useTranslation()
  return (
    <Stack>
      <Title order={2}>{t(($) => $.contactImports.previewTitle)}</Title>
      {changed ? <Text c="dimmed">{t(($) => $.contactImports.previewBeforeChanges)}</Text> : null}
      <Text>
        {t(($) => $.contactImports.previewTotals, {
          rows: preview.totalRows,
          withoutKey: preview.rowsWithoutKey,
          malformed: preview.malformedRows,
          tags: preview.distinctTags,
          newFields: preview.newCustomFields,
        })}
      </Text>
      {preview.optOuts > 0 || preview.suppressions > 0 ? (
        <Alert
          color="yellow"
          title={t(($) => $.contactImports.facts.previewRefusals, {
            optOuts: preview.optOuts,
            suppressions: preview.suppressions,
          })}
        >
          {t(($) => $.contactImports.facts.optOutsFinal)}
        </Alert>
      ) : null}
      <Table.ScrollContainer
        minWidth={600}
        scrollAreaProps={{
          viewportProps: {
            tabIndex: 0,
            role: 'region',
            'aria-label': t(($) => $.contactImports.previewTitle),
          },
        }}
      >
        <Table>
          <Table.Thead>
            <Table.Tr>
              <Table.Th>{t(($) => $.contactImports.row)}</Table.Th>
              {header.map((name, at) => (
                // oxlint-disable-next-line react/no-array-index-key -- a column is its place in the CSV, whose headers may repeat or be empty
                <Table.Th key={at}>{name}</Table.Th>
              ))}
              <Table.Th>{t(($) => $.contactImports.issues)}</Table.Th>
            </Table.Tr>
          </Table.Thead>
          <Table.Tbody>
            {preview.rows.map((row) => (
              <Table.Tr key={row.row}>
                <Table.Td>{row.row}</Table.Td>
                {header.map((_, at) => (
                  // oxlint-disable-next-line react/no-array-index-key -- a cell is its column's place in the row
                  <Table.Td key={at}>{row.cells[at] ?? ''}</Table.Td>
                ))}
                <Table.Td>
                  <Stack gap={2}>
                    {row.refusal !== null ? (
                      <Text size="sm" c="red">
                        {row.refusal.message}
                      </Text>
                    ) : null}
                    {row.dropped.length > 0 ? (
                      <Text size="sm">{issuesText(row.dropped)}</Text>
                    ) : null}
                    {row.warnings.some((warning) => ADDRESS_TRAITS[warning]) ? (
                      <Text size="sm" c="dimmed">
                        {t(($) => $.contactImports.addressWarning)}
                      </Text>
                    ) : null}
                    {row.suggestedEmail !== null ? (
                      <Text size="sm" c="dimmed">
                        {t(($) => $.contacts.didYouMean, { suggestion: row.suggestedEmail })}
                      </Text>
                    ) : null}
                  </Stack>
                </Table.Td>
              </Table.Tr>
            ))}
          </Table.Tbody>
        </Table>
      </Table.ScrollContainer>
    </Stack>
  )
}

function RunView({ workspaceId, imp }: { workspaceId: string; imp: SiteContactImport }) {
  const { t } = useTranslation()
  const link = useSiteContactImportsCreateReportLink({
    mutation: {
      meta: { invalidates: false }, // The browser follows the link, which streams the report to disk.
      onSuccess: (download) => window.location.assign(download.url),
    },
  })
  const counts = imp.counts
  return (
    <Stack>
      {imp.progressState === 'running' ? <RunProgress workspaceId={workspaceId} imp={imp} /> : null}
      {imp.progressState === 'cancelled' ? (
        <Alert color="yellow">{t(($) => $.contactImports.cancelled)}</Alert>
      ) : null}
      {imp.progressState === 'failed' ? (
        <Alert color="red">{t(($) => $.contactImports.failed)}</Alert>
      ) : null}
      <Text>
        {t(($) => $.contactImports.counts, {
          created: counts.created,
          updated: counts.updated,
          refused: counts.refused,
          dropped: counts.dropped,
        })}
      </Text>
      {counts.optedOut > 0 || counts.suppressed > 0 ? (
        <Text>
          {t(($) => $.contactImports.facts.countsRefusals, {
            optedOut: counts.optedOut,
            suppressed: counts.suppressed,
          })}
        </Text>
      ) : null}
      {imp.emailVerifiedAnsweredBy !== null ? (
        <Text>
          {imp.mapping.emailVerified === true
            ? t(($) => $.contactImports.verified.answeredYes, {
                name: imp.emailVerifiedAnsweredBy,
              })
            : t(($) => $.contactImports.verified.answeredNo, {
                name: imp.emailVerifiedAnsweredBy,
              })}
        </Text>
      ) : null}
      {imp.reportRows > 0 && imp.progressState !== 'running' ? (
        <Group>
          <Button
            variant="default"
            loading={link.isPending}
            onClick={() => link.mutate({ workspaceId, importId: imp.id })}
          >
            {t(($) => $.contactImports.downloadReport)}
          </Button>
          <Text size="sm" c="dimmed">
            {t(($) => $.contactImports.reportHint, { count: imp.reportRows })}
          </Text>
        </Group>
      ) : null}
      {link.isError ? (
        <ApiErrorAlert error={link.error} title={t(($) => $.contactImports.reportError)} />
      ) : null}
    </Stack>
  )
}

// A running import's progress, kept by its job across restarts, and the Cancel that stops it after
// the batch it is writing.
function RunProgress({ workspaceId, imp }: { workspaceId: string; imp: SiteContactImport }) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const confirm = useConfirmation()
  const cancel = useSiteContactImportsCancel({
    mutation: {
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.contactImports.cancelError),
        ),
    },
  })
  const stopping = imp.cancelRequestedAt !== null
  const counts = imp.counts
  return (
    <Stack gap={4}>
      <Progress
        value={imp.rows === 0 ? 0 : (100 * counts.processed) / imp.rows}
        aria-label={t(($) => $.contactImports.progressLabel)}
      />
      <Group justify="space-between">
        <Text size="sm" c="dimmed">
          {stopping
            ? t(($) => $.contactImports.stopping)
            : t(($) => $.contactImports.progress, { processed: counts.processed, rows: imp.rows })}
        </Text>
        <Button
          variant="default"
          disabled={stopping}
          loading={cancel.isPending}
          onClick={() =>
            confirm({
              title: t(($) => $.contactImports.cancelTitle),
              // An import has no name: it is named by the facts of its file, which its page shows.
              name: t(($) => $.contactImports.fileFacts, {
                rows: imp.rows,
                columns: imp.header.length,
              }),
              description: t(($) => $.contactImports.cancelDescription),
              confirmLabel: t(($) => $.contactImports.cancelConfirm),
              cancelLabel: t(($) => $.contactImports.cancelKeep),
              onConfirm: () => cancel.mutate({ workspaceId, importId: imp.id }),
            })
          }
        >
          {t(($) => $.contactImports.cancel)}
        </Button>
      </Group>
    </Stack>
  )
}

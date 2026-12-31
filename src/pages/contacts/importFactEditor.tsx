import { ActionIcon, Box, Fieldset, Group, SimpleGrid, Stack } from '@mantine/core'
import { IconTrash } from '@tabler/icons-react'
import { useSelector } from '@tanstack/react-form'
import { useTranslation } from 'react-i18next'

import { Icon } from '../../components/Icon.tsx'
import { AddRowButton } from '../../forms/AddRowButton.tsx'
import { submitRefusals } from '../../forms/refusals.ts'
import { withForm } from '../../forms/useAppForm.ts'
import { useRowRemoval } from '../../forms/useRowRemoval.ts'
import {
  ContactImportMappingInput as zContactImportMappingInput,
  ContactImportRefusal as zContactImportRefusal,
  ContactImportRefusalChannel as zContactImportRefusalChannel,
  ContactImportRefusalColumn as zContactImportRefusalColumn,
} from '../../generated/site-orval/forms.ts'
import type {
  ContactImportRefusal,
  ContactImportRefusalChannel,
} from '../../generated/site-orval/models.ts'
import { maxItemsOf } from '../../utils/bounds.ts'
import { keepsBroadcasts, takesNarrowSource } from '../../utils/optOutChannels.ts'
import { consentChannels, timesFacts } from './importFacts.ts'
import { blankMapping, blankRefusalValue, columnHeading } from './importMapping.ts'
import type { MappingColumn } from './importMapping.ts'

const REFUSAL_VALUES_LIMIT = maxItemsOf(zContactImportRefusalColumn.shape.values)

// A column's index as a Select's option, and back: null while none is chosen.
const indexOption = (at: number | null) => (at === null ? null : String(at))
const indexOf = (option: string | null) => (option === null ? null : Number(option))

function allowsRefusal(channel: ContactImportRefusalChannel, refusal: ContactImportRefusal | null) {
  return (
    (refusal !== 'unsubscribeBroadcasts' || keepsBroadcasts[channel]) &&
    (refusal !== 'unsubscribeTopic' || takesNarrowSource[channel])
  )
}

const factProps: {
  // The column's place in the file and its column as the form holds it.
  at: number
  column: MappingColumn
  // The column's name in the file, which labels its controls.
  name: string
  // The file's header, to name the column a time times and the columns evidence is read from.
  header: string[]
  // Whether the Member holds suppressions:manage, without which a Suppression is not offered.
  canSuppress: boolean
  // The Workspace, whose Topics a refusal of a Topic offers.
  workspaceId: string
} = {
  at: 0,
  column: { kind: 'ignore' },
  name: '',
  header: [],
  canSuppress: false,
  workspaceId: '',
}

// The settings of a column of refusals, consent, Engagement tracking or their times (ADR 0138):
// the Channel, the values that mean each fact, a consent's evidence and the column a time times,
// each a field of the column (`columns[1].channel`), where a refusal of the save shows.
export const FactColumnFields = withForm({
  defaultValues: blankMapping,
  validators: { onDynamic: zContactImportMappingInput, onSubmitAsync: submitRefusals },
  props: factProps,
  render: function Render({ form, at, column, name, header, canSuppress, workspaceId }) {
    const { t } = useTranslation()
    const { addRef, removeProps } = useRowRemoval()
    // Selected as one string, which compares by value: an array would render again on every change
    // of the form.
    const kinds = useSelector(form.store, (state) =>
      state.values.columns.map((c) => c.kind).join(),
    ).split(',')
    const columns = header.map((_, i) => ({
      value: String(i),
      label: columnHeading(t, header, i).name,
    }))
    const channelLabels: Record<ContactImportRefusalChannel, string> = {
      email: t(($) => $.contactImports.facts.channels.email),
      sms: t(($) => $.contactImports.facts.channels.sms),
      telegram: t(($) => $.contactImports.facts.channels.telegram),
      whatsapp: t(($) => $.contactImports.facts.channels.whatsapp),
    }
    const channelSelect = (channels: readonly ContactImportRefusalChannel[]) => (
      <form.AppField
        name={`columns[${at}].channel`}
        listeners={{
          onChange: ({ value: channel }) => {
            const current = form.getFieldValue(`columns[${at}]`)
            if (
              current.kind === 'refusal' &&
              current.values.some(({ refusal }) => !allowsRefusal(channel, refusal))
            ) {
              form.setFieldValue(
                `columns[${at}].values`,
                current.values.map((value) =>
                  allowsRefusal(channel, value.refusal)
                    ? value
                    : { ...value, refusal: null, topicId: null },
                ),
              )
            }
          },
        }}
      >
        {(field) => (
          <field.SelectField
            label={t(($) => $.contactImports.facts.channel)}
            aria-label={t(($) => $.contactImports.facts.channelColumn, { column: name })}
            data={channels.map((channel) => ({ value: channel, label: channelLabels[channel] }))}
            allowDeselect={false}
          />
        )}
      </form.AppField>
    )

    if (column.kind === 'emailVerified') {
      return (
        <form.AppField name={`columns[${at}].values`}>
          {(field) => <field.TagsField label={t(($) => $.contactImports.verified.values)} />}
        </form.AppField>
      )
    }
    if (column.kind === 'time') {
      return (
        <form.AppField name={`columns[${at}].of`}>
          {(field) => (
            <field.SelectOfField
              label={t(($) => $.contactImports.facts.timeOf)}
              description={t(($) => $.contactImports.facts.timeOfHint)}
              aria-label={t(($) => $.contactImports.facts.timeOfColumn, { column: name })}
              placeholder={t(($) => $.contactImports.facts.chooseColumn)}
              data={columns.filter((_, i) => timesFacts(kinds[i] ?? ''))}
              toOption={indexOption}
              fromOption={indexOf}
            />
          )}
        </form.AppField>
      )
    }
    if (column.kind === 'refusal') {
      const refusalLabels: Record<ContactImportRefusal, string> = {
        unsubscribeEverything: t(($) => $.contactImports.facts.refusals.unsubscribeEverything),
        unsubscribeBroadcasts: t(($) => $.contactImports.facts.refusals.unsubscribeBroadcasts),
        unsubscribeTopic: t(($) => $.contactImports.facts.refusals.unsubscribeTopic),
        suppression: t(($) => $.contactImports.facts.refusals.suppression),
      }
      const refusals = zContactImportRefusal.options.map((value) => ({
        value,
        label: refusalLabels[value],
        disabled:
          (value === 'suppression' && !canSuppress) || !allowsRefusal(column.channel, value),
      }))
      const values = {
        removeValue: (i: number) => void form.removeFieldValue(`columns[${at}].values`, i),
      }
      return (
        <Stack gap="xs">
          {channelSelect(zContactImportRefusalChannel.options)}
          {/* The values are added and removed through the form, with no field of the list:
                a consent column's values field of the same name would mount in its place when
                the column turns into one, and the library resets the meta of a field that
                unmounts, its error from the change included. */}
          {column.values.map((_, i) => (
            // oxlint-disable-next-line react/no-array-index-key -- a value's fields are named by its place in the form (`columns[1].values[0].value`), as the library's array fields are
            <Group key={i} align="flex-start" wrap="nowrap">
              <form.AppField name={`columns[${at}].values[${i}].value`}>
                {(field) => (
                  <field.TextField
                    flex={1}
                    label={i === 0 ? t(($) => $.contactImports.facts.value) : undefined}
                    aria-label={t(($) => $.contactImports.facts.valueOf, {
                      column: name,
                      at: i + 1,
                    })}
                    placeholder={t(($) => $.contactImports.facts.valuePlaceholder)}
                  />
                )}
              </form.AppField>
              <form.AppField name={`columns[${at}].values[${i}].refusal`}>
                {(field) => (
                  <field.SelectField
                    flex={1}
                    label={i === 0 ? t(($) => $.contactImports.facts.records) : undefined}
                    aria-label={t(($) => $.contactImports.facts.recordsOf, {
                      column: name,
                      at: i + 1,
                    })}
                    placeholder={t(($) => $.contactImports.facts.chooseRefusal)}
                    data={refusals}
                    allowDeselect={false}
                    required
                    inputContainer={(input) => (
                      <Group gap="xs" wrap="nowrap">
                        <Box flex={1}>{input}</Box>
                        <ActionIcon
                          variant="subtle"
                          color="gray"
                          size="input-sm"
                          aria-label={t(($) => $.contactImports.facts.removeValueOf, {
                            column: name,
                            at: i + 1,
                          })}
                          disabled={column.values.length === 1}
                          {...removeProps(values, i)}
                        >
                          <Icon icon={IconTrash} />
                        </ActionIcon>
                      </Group>
                    )}
                  />
                )}
              </form.AppField>
              {column.values[i]?.refusal === 'unsubscribeTopic' ? (
                <form.AppField name={`columns[${at}].values[${i}].topicId`}>
                  {(field) => (
                    <field.TopicSelectField
                      flex={1}
                      workspaceId={workspaceId}
                      label={i === 0 ? t(($) => $.contactImports.facts.topic) : undefined}
                      aria-label={t(($) => $.contactImports.facts.topicOf, {
                        column: name,
                        at: i + 1,
                      })}
                      placeholder={t(($) => $.contactImports.facts.chooseTopic)}
                    />
                  )}
                </form.AppField>
              ) : null}
            </Group>
          ))}
          <Group>
            <AddRowButton
              ref={addRef}
              limitReason={
                column.values.length >= REFUSAL_VALUES_LIMIT
                  ? t(($) => $.contactImports.facts.valuesLimitReached, {
                      limit: REFUSAL_VALUES_LIMIT,
                    })
                  : undefined
              }
              onAdd={() => form.pushFieldValue(`columns[${at}].values`, blankRefusalValue)}
            >
              {t(($) => $.contactImports.facts.addValue)}
            </AddRowButton>
          </Group>
        </Stack>
      )
    }
    if (column.kind === 'engagementTracking') {
      return (
        <SimpleGrid cols={{ base: 1, sm: 3 }}>
          {channelSelect(consentChannels)}
          <form.AppField name={`columns[${at}].granted`}>
            {(field) => <field.TagsField label={t(($) => $.contactImports.facts.granted)} />}
          </form.AppField>
          <form.AppField name={`columns[${at}].denied`}>
            {(field) => <field.TagsField label={t(($) => $.contactImports.facts.denied)} />}
          </form.AppField>
        </SimpleGrid>
      )
    }
    if (column.kind === 'consent') {
      // A part of the evidence: its text given once, or the column that holds it on each row,
      // which the server reads in place of the text. The part is a fieldset named as its text
      // field, so its column picker is told apart from the others'.
      const part = (key: 'wording' | 'source' | 'brand', label: string) => (
        <Fieldset variant="unstyled" m={0} aria-label={label}>
          <Group grow align="flex-start">
            <form.AppField name={`columns[${at}].evidence.${key}`}>
              {(field) => (
                <field.TextField
                  label={label}
                  disabled={column.evidence[`${key}Column`] !== null}
                />
              )}
            </form.AppField>
            <form.AppField name={`columns[${at}].evidence.${key}Column`}>
              {(field) => (
                <field.SelectOfField
                  label={t(($) => $.contactImports.facts.fromColumn)}
                  placeholder={t(($) => $.contactImports.facts.givenOnce)}
                  data={columns}
                  clearable
                  toOption={indexOption}
                  fromOption={indexOf}
                />
              )}
            </form.AppField>
          </Group>
        </Fieldset>
      )
      return (
        <Stack gap="xs">
          <SimpleGrid cols={{ base: 1, sm: 2 }}>
            {channelSelect(consentChannels)}
            <form.AppField name={`columns[${at}].values`}>
              {(field) => (
                <field.TagsField label={t(($) => $.contactImports.facts.consentValues)} />
              )}
            </form.AppField>
          </SimpleGrid>
          {part(
            'wording',
            t(($) => $.contactImports.facts.wording),
          )}
          {part(
            'source',
            t(($) => $.contactImports.facts.source),
          )}
          {part(
            'brand',
            t(($) => $.contactImports.facts.brand),
          )}
        </Stack>
      )
    }
    return null
  },
})

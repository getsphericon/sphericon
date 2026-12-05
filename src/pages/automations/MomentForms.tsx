import { Chip, Group, Input, SegmentedControl, Select, Stack } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { shownError } from '../../forms/fieldState.ts'
import { useAppForm } from '../../forms/useAppForm.ts'
import { siteWorkspacesListOptions } from '../../generated/site/@tanstack/react-query.gen.ts'
import type {
  DateFieldInput,
  DateRecurrence,
  SiteCustomFieldResource,
} from '../../generated/site/types.gen.ts'
import { zDateFieldInput, zDateRecurrence, zWeekday } from '../../generated/site/zod.gen.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { weekdayName } from '../../utils/datetime.ts'
import { jsonText } from '../../utils/jsonText.ts'
import type { DateDraft, OffsetSign, TimeOfDayDraft } from './definition.ts'
import {
  offsetDaysBound,
  timeOfDaySchema,
  useDateSchema,
  useDatetimeFields,
} from './momentRules.ts'
import { panelListeners, useValidator } from './stepValidator.ts'
import type { StepValidator } from './stepValidator.ts'

// The forms of the moments a date Trigger and a Wait until name (ADR 0126). The date form is one
// component, which the Trigger node and a Wait until on a date both show (story 63 of #1613).

// What a moment's form is given: the draft it opens with, where every edit goes, the submit the
// editor's Save runs, and whether its node was checked, which shows its errors as it opens.
export interface MomentFormProps<T> {
  value: T
  onChange: (value: T) => void
  validatorRef: StepValidator
  checked: boolean
  // Focus left the form: its node shows its errors from then on.
  onChecked: () => void
}

// The days of the week in the contract's order, Monday first.
const WEEKDAYS = zWeekday.options

// The sides of the date an offset counts on: before it, then after it.
const SIGNS: OffsetSign[] = [-1, 1]

// A date field as the picker holds it: its reference as text, which keeps a Custom field's key
// apart from the birthday whatever the key.
function pickerValue(field: DateFieldInput): string {
  return JSON.stringify(field)
}

function pickedField(value: string | null): DateFieldInput | null {
  if (value === null) {
    return null
  }
  const parsed = jsonText.pipe(zDateFieldInput).safeParse(value)
  return parsed.success ? parsed.data : null
}

// The Workspace time zone (ADR 0057), which a Contact without a valid time zone of its own is read
// in; undefined until the Workspace is read.
function useWorkspaceZone(): string | undefined {
  const { workspaceId } = workspaceRoute.useParams()
  const workspaces = useQuery(siteWorkspacesListOptions())
  return workspaces.data?.find((w) => w.id === workspaceId)?.timezone
}

// The note under a moment's local time, which is read in each Contact's time zone: the Workspace
// time zone a Contact without one is read in, once the Workspace is read.
function useLocalTimeHint(): string | undefined {
  const { t } = useTranslation()
  const zone = useWorkspaceZone()
  return zone === undefined ? undefined : t(($) => $.automations.localTimeHint, { zone })
}

// The field picker of a date: the birthday every Contact has, then the catalogue's datetime Custom
// fields. A field the version names that the catalogue no longer holds as a datetime one is listed
// by its key, so its error shows beside it.
function fieldOptions(
  t: ReturnType<typeof useTranslation>['t'],
  datetimeFields: SiteCustomFieldResource[] | undefined,
  current: DateFieldInput | null,
) {
  const custom = (datetimeFields ?? []).map((f) => ({
    value: pickerValue({ kind: 'customField', key: f.key }),
    label: f.name,
  }))
  const stray =
    current?.kind === 'customField' &&
    !custom.some((option) => option.value === pickerValue(current))
      ? [{ value: pickerValue(current), label: current.key }]
      : []
  return [
    {
      group: t(($) => $.automations.date.fieldGroupContact),
      items: [
        { value: pickerValue({ kind: 'birthday' }), label: t(($) => $.automations.date.birthday) },
      ],
    },
    { group: t(($) => $.automations.date.fieldGroupCustom), items: [...custom, ...stray] },
  ]
}

// DateOccurrenceForm edits a date the Contact holds (ADR 0126): its field, how often it comes,
// how many days before or after it, and at what local time.
export function DateOccurrenceForm({
  value,
  onChange,
  validatorRef,
  checked,
  onChecked,
}: MomentFormProps<DateDraft>) {
  const { t } = useTranslation()
  const datetimeFields = useDatetimeFields()
  const form = useAppForm({
    defaultValues: value,
    validators: { onChange: useDateSchema(datetimeFields) },
    listeners: panelListeners(onChange, checked),
  })
  useValidator(form, validatorRef)
  const submitted = useSelector(form.store, (state) => state.submissionAttempts > 0)
  const birthday = useSelector(form.store, (state) => state.values.field?.kind === 'birthday')
  const localTimeHint = useLocalTimeHint()
  const recurrences: Record<DateRecurrence, string> = {
    yearly: t(($) => $.automations.date.recurrence.yearly),
    once: t(($) => $.automations.date.recurrence.once),
  }
  const sides = {
    before: t(($) => $.automations.date.direction.before),
    after: t(($) => $.automations.date.direction.after),
  }

  return (
    <Stack onBlur={onChecked}>
      <form.Field
        name="field"
        listeners={{
          // The birthday is always past, so it only comes yearly.
          onChange: ({ value: field }) => {
            if (field?.kind === 'birthday') {
              form.setFieldValue('recurrence', zDateRecurrence.enum.yearly)
            }
          },
        }}
      >
        {(field) => (
          <Select
            label={t(($) => $.automations.date.fieldLabel)}
            data={fieldOptions(t, datetimeFields, field.state.value)}
            allowDeselect={false}
            name={field.name}
            value={field.state.value === null ? null : pickerValue(field.state.value)}
            onChange={(picked) => field.handleChange(pickedField(picked))}
            onBlur={field.handleBlur}
            error={shownError(field.state.meta, submitted)}
          />
        )}
      </form.Field>
      <form.Field name="recurrence">
        {(field) => (
          <Input.Wrapper
            label={t(($) => $.automations.date.recurrenceLabel)}
            error={shownError(field.state.meta, submitted)}
          >
            <SegmentedControl
              display="flex"
              data={zDateRecurrence.options.map((recurrence) => ({
                value: recurrence,
                label: recurrences[recurrence],
                disabled: birthday && recurrence === zDateRecurrence.enum.once,
              }))}
              value={field.state.value}
              onChange={(picked) => {
                const parsed = zDateRecurrence.safeParse(picked)
                if (parsed.success) {
                  field.handleChange(parsed.data)
                }
              }}
            />
          </Input.Wrapper>
        )}
      </form.Field>
      <Group align="flex-start" grow>
        <form.Subscribe selector={(state) => state.values.sign}>
          {(sign) => (
            <form.AppField name="days">
              {(field) => (
                <field.NumberField
                  label={t(($) => $.automations.date.daysLabel)}
                  min={0}
                  max={offsetDaysBound(sign)}
                  allowDecimal={false}
                  allowNegative={false}
                />
              )}
            </form.AppField>
          )}
        </form.Subscribe>
        <form.Field name="sign">
          {(field) => (
            <Select
              label={t(($) => $.automations.date.directionLabel)}
              allowDeselect={false}
              data={SIGNS.map((sign) => ({
                value: String(sign),
                label: sign < 0 ? sides.before : sides.after,
              }))}
              name={field.name}
              value={String(field.state.value)}
              onChange={(picked) => field.handleChange(Number(picked) < 0 ? -1 : 1)}
              onBlur={field.handleBlur}
              error={shownError(field.state.meta, submitted)}
            />
          )}
        </form.Field>
      </Group>
      <form.AppField name="localTime">
        {(field) => (
          <field.TimeField
            label={t(($) => $.automations.localTimeLabel)}
            description={localTimeHint}
          />
        )}
      </form.AppField>
    </Stack>
  )
}

// TimeOfDayForm edits a Wait until's time of day: the local time and the weekdays it counts on,
// none being every day.
export function TimeOfDayForm({
  value,
  onChange,
  validatorRef,
  checked,
  onChecked,
}: MomentFormProps<TimeOfDayDraft>) {
  const { t, i18n } = useTranslation()
  const form = useAppForm({
    defaultValues: value,
    validators: { onChange: timeOfDaySchema },
    listeners: panelListeners(onChange, checked),
  })
  useValidator(form, validatorRef)
  const submitted = useSelector(form.store, (state) => state.submissionAttempts > 0)
  const localTimeHint = useLocalTimeHint()

  return (
    <Stack onBlur={onChecked}>
      <form.AppField name="localTime">
        {(field) => (
          <field.TimeField
            label={t(($) => $.automations.localTimeLabel)}
            description={localTimeHint}
          />
        )}
      </form.AppField>
      <form.Field name="weekdays">
        {(field) => (
          <Input.Wrapper
            label={t(($) => $.automations.weekdaysLabel)}
            description={t(($) => $.automations.weekdaysHint)}
            error={shownError(field.state.meta, submitted)}
          >
            <Chip.Group
              multiple
              value={field.state.value}
              // Held in the week's order, whatever order they were chosen in.
              onChange={(picked) =>
                field.handleChange(WEEKDAYS.filter((day) => picked.includes(day)))
              }
            >
              <Group gap="xs" mt={4}>
                {WEEKDAYS.map((day) => (
                  <Chip key={day} value={day} size="xs">
                    {weekdayName(day, i18n.language)}
                  </Chip>
                ))}
              </Group>
            </Chip.Group>
          </Input.Wrapper>
        )}
      </form.Field>
    </Stack>
  )
}

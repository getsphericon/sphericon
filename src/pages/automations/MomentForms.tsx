import { Chip, Group, Input, Stack } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useQuery } from '@tanstack/react-query'
import type { TFunction } from 'i18next'
import { useTranslation } from 'react-i18next'

import { useBoundField } from '../../forms/useBoundField.ts'
import {
  DateFieldInput as zDateFieldInput,
  DateRecurrence as zDateRecurrence,
  Weekday as zWeekday,
} from '../../generated/site-orval/forms.ts'
import type {
  DateFieldInput,
  DateRecurrence,
  SiteCustomFieldResource,
  Weekday,
} from '../../generated/site-orval/models.ts'
import { getSiteWorkspacesListQueryOptions } from '../../generated/site-orval/site-workspaces/site-workspaces.ts'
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
import { usePanelForm } from './stepValidator.ts'

// The forms of the moments a date Trigger and a Wait until name (ADR 0126). The date form is one
// component, which the Trigger node and a Wait until on a date both show (story 63 of #1613).

// What a moment's form is given: the draft it opens with, where every edit goes, the submit the
// editor's Save runs.
export interface MomentFormProps<T> {
  value: T
  onChange: (value: T) => void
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
  const workspaces = useQuery(getSiteWorkspacesListQueryOptions())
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
  t: TFunction,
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
export function DateOccurrenceForm({ value, onChange }: MomentFormProps<DateDraft>) {
  const { t } = useTranslation()
  const datetimeFields = useDatetimeFields()
  const form = usePanelForm({
    draft: value,
    schema: useDateSchema(datetimeFields),
    onEdit: onChange,
  })
  const birthday = useSelector(form.store, (state) => state.values.field?.kind === 'birthday')
  const current = useSelector(form.store, (state) => state.values.field)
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
    <Stack>
      <form.AppField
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
          <field.SelectOfField<DateFieldInput | null>
            label={t(($) => $.automations.date.fieldLabel)}
            data={fieldOptions(t, datetimeFields, current)}
            allowDeselect={false}
            toOption={(picked) => (picked === null ? null : pickerValue(picked))}
            fromOption={pickedField}
          />
        )}
      </form.AppField>
      <form.AppField name="recurrence">
        {(field) => (
          <field.SegmentedControlField
            label={t(($) => $.automations.date.recurrenceLabel)}
            display="flex"
            data={zDateRecurrence.options.map((recurrence) => ({
              value: recurrence,
              label: recurrences[recurrence],
              disabled: birthday && recurrence === zDateRecurrence.enum.once,
            }))}
          />
        )}
      </form.AppField>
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
        <form.AppField name="sign">
          {(field) => (
            <field.SelectOfField<number>
              label={t(($) => $.automations.date.directionLabel)}
              allowDeselect={false}
              data={SIGNS.map((sign) => ({
                value: String(sign),
                label: sign < 0 ? sides.before : sides.after,
              }))}
              toOption={(sign) => String(sign)}
              fromOption={(picked) => (Number(picked) < 0 ? -1 : 1)}
            />
          )}
        </form.AppField>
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
export function TimeOfDayForm({ value, onChange }: MomentFormProps<TimeOfDayDraft>) {
  const { t } = useTranslation()
  const form = usePanelForm({
    draft: value,
    schema: timeOfDaySchema,
    onEdit: onChange,
  })
  const localTimeHint = useLocalTimeHint()

  return (
    <Stack>
      <form.AppField name="localTime">
        {(field) => (
          <field.TimeField
            label={t(($) => $.automations.localTimeLabel)}
            description={localTimeHint}
          />
        )}
      </form.AppField>
      <form.AppField name="weekdays">{() => <WeekdaysControl />}</form.AppField>
    </Stack>
  )
}

// The weekdays of a Wait until, a Chip group bound to the form's field through useBoundField.
function WeekdaysControl() {
  const { t, i18n } = useTranslation()
  const { field, error } = useBoundField<Weekday[]>()
  return (
    <Input.Wrapper
      withBlockChildren
      label={t(($) => $.automations.weekdaysLabel)}
      description={t(($) => $.automations.weekdaysHint)}
      error={error}
    >
      <Chip.Group
        multiple
        value={field.state.value}
        // Held in the week's order, whatever order they were chosen in.
        onChange={(picked) => field.handleChange(WEEKDAYS.filter((day) => picked.includes(day)))}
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
  )
}

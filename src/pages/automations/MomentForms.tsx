import { Group, Stack } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useQuery } from '@tanstack/react-query'
import type { TFunction } from 'i18next'
import { useTranslation } from 'react-i18next'

import { WeekdaysControl } from '../../components/WeekdaysControl.tsx'
import {
  DateFieldInput as zDateFieldInput,
  DateRecurrence as zDateRecurrence,
} from '../../generated/site-orval/forms.ts'
import type {
  DateFieldInput,
  DateRecurrence,
  SiteCustomFieldResource,
} from '../../generated/site-orval/models.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { jsonText } from '../../utils/jsonText.ts'
import { workspaceOptions } from '../../utils/workspace.ts'
import type { DateDraft, TimeOfDayDraft } from './definition.ts'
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

// The note under a moment's local time, which is read in each Contact's time zone: the Workspace
// time zone (ADR 0057) a Contact without a valid one of its own is read in, once the Workspace is
// read.
function useLocalTimeHint(): string | undefined {
  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  const zone = useQuery(workspaceOptions(workspaceId)).data?.timezone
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
  const current = useSelector(form.store, (state) => state.values.field)
  const birthday = current?.kind === 'birthday'
  const localTimeHint = useLocalTimeHint()
  const recurrences: Record<DateRecurrence, string> = {
    yearly: t(($) => $.automations.date.recurrence.yearly),
    once: t(($) => $.automations.date.recurrence.once),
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
              data={[
                { value: '-1', label: t(($) => $.automations.date.direction.before) },
                { value: '1', label: t(($) => $.automations.date.direction.after) },
              ]}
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
      <form.AppField name="weekdays">
        {() => (
          <WeekdaysControl
            label={t(($) => $.automations.weekdaysLabel)}
            description={t(($) => $.automations.weekdaysHint)}
          />
        )}
      </form.AppField>
    </Stack>
  )
}

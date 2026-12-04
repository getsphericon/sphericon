import { Button, Group, Stack, Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'
import * as z from 'zod'

import { SaveForm } from '../forms/SaveForm.tsx'
import { useAppForm } from '../forms/useAppForm.ts'
import { zMaxPerDay } from '../generated/staff/zod.gen.ts'

// The contract's bounds (TypeSpec -> zod) are the single source for the input's range.
const PER_DAY = { min: zMaxPerDay.minValue ?? 1, max: zMaxPerDay.maxValue ?? 1 }

// The form of a Send cap (ADR 0067), a Workspace's or the Instance's default: messages per rolling
// 24 hours, within the contract's bounds. The caller sends it.
export function SendCapForm({
  perDay,
  description,
  pending,
  onSubmit,
  onCancel,
}: {
  perDay: number | null
  description: string
  pending: boolean
  onSubmit: (body: { perDay: number }) => void
  onCancel: () => void
}) {
  const { t } = useTranslation()
  // A blank input holds null (NumberField); the generated MaxPerDay judges the value, and one
  // message names its bounds whatever was wrong.
  const schema = z.object({
    perDay: z
      .number()
      .nullable()
      .refine((value) => zMaxPerDay.safeParse(value).success, {
        error: t(($) => $.console.sendCapForm.invalid, PER_DAY),
      }),
  })
  const form = useAppForm({
    defaultValues: { perDay },
    validators: { onChange: schema },
    // The schema refused a blank before the submit gets here: the check only narrows the type.
    onSubmit: ({ value }) => {
      if (value.perDay !== null) {
        onSubmit({ perDay: value.perDay })
      }
    },
  })

  return (
    <SaveForm form={form} pending={pending}>
      <Stack>
        <Text size="sm" c="dimmed">
          {description}
        </Text>
        <form.AppField name="perDay">
          {(field) => (
            <field.NumberField
              label={t(($) => $.console.sendCapForm.perDayLabel)}
              withAsterisk
              data-autofocus
              allowDecimal={false}
              allowNegative={false}
              min={PER_DAY.min}
              max={PER_DAY.max}
              clampBehavior="none"
            />
          )}
        </form.AppField>
        <Group justify="flex-end">
          <Button variant="default" onClick={onCancel}>
            {t(($) => $.actions.cancel)}
          </Button>
          <Button type="submit" loading={pending}>
            {t(($) => $.actions.save)}
          </Button>
        </Group>
      </Stack>
    </SaveForm>
  )
}

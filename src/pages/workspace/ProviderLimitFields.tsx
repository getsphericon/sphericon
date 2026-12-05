import { Group } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { withFieldGroup } from '../../forms/useAppForm.ts'
import { PER_DAY, PER_SECOND } from './providerLimit.ts'

// The two values as a form holds them: a whole number, or null for no limit.
const noLimits: { maxPerSecond?: number | null; maxPerDay?: number | null } = {
  maxPerSecond: null,
  maxPerDay: null,
}

// The two Provider limit inputs (ADR 0023), shared by the connect form and the Provider limit
// modal; a form renders them with `fields={{ maxPerSecond: 'maxPerSecond', maxPerDay: 'maxPerDay' }}`.
// An SES-compatible service needs both values (ADR 0067, `required`): there blank is not offered
// as "no limit", and the server refuses it.
export const ProviderLimitFields = withFieldGroup({
  defaultValues: noLimits,
  props: { required: false },
  render: function Render({ group, required }) {
    const { t } = useTranslation()
    const hint = required ? undefined : t(($) => $.settings.integrations.providerLimit.hint)
    return (
      <Group grow align="flex-start">
        <group.AppField name="maxPerSecond">
          {(field) => (
            <field.NumberField
              label={t(($) => $.settings.integrations.providerLimit.perSecond)}
              description={hint}
              withAsterisk={required}
              allowDecimal={false}
              allowNegative={false}
              min={PER_SECOND.min}
              max={PER_SECOND.max}
            />
          )}
        </group.AppField>
        <group.AppField name="maxPerDay">
          {(field) => (
            <field.NumberField
              label={t(($) => $.settings.integrations.providerLimit.perDay)}
              description={hint}
              withAsterisk={required}
              allowDecimal={false}
              allowNegative={false}
              min={PER_DAY.min}
              max={PER_DAY.max}
            />
          )}
        </group.AppField>
      </Group>
    )
  },
})

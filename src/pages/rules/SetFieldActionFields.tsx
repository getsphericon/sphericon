import { Stack } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useTranslation } from 'react-i18next'

import { SetFieldFields } from '../../components/SetFieldFields.tsx'
import { submitRefusals } from '../../forms/refusals.ts'
import { withForm } from '../../forms/useAppForm.ts'
import { SiteUpdateRuleInput as zSiteUpdateRuleInput } from '../../generated/site-orval/forms.ts'
import { SetFieldValueKind } from '../../generated/site-orval/models.ts'
import { blankRule } from './ruleValues.ts'

// The Action of the form these fields are for, by its place in the form's Actions.
const firstAction: { index: number } = { index: 0 }

// The fields of a set_field Action. A property it copies is one of the Event the rule fired on, which
// is the one Event a Rule has. A write reads the fields of the chosen kind and ignores the others
// (ADR 0206).
export const SetFieldActionFields = withForm({
  defaultValues: blankRule,
  validators: { onDynamic: zSiteUpdateRuleInput, onSubmitAsync: submitRefusals },
  props: firstAction,
  render: function Render({ form, index }) {
    const { t } = useTranslation()
    const kind = useSelector(form.store, (state) => state.values.actions[index]?.valueKind)

    return (
      <Stack gap="xs">
        <SetFieldFields
          form={form}
          fields={{
            field: `actions[${index}].field`,
            valueKind: `actions[${index}].valueKind`,
            literal: `actions[${index}].literal`,
          }}
          fieldHint={t(($) => $.rules.setField.fieldHint)}
        />
        {kind === SetFieldValueKind.property ? (
          <form.AppField name={`actions[${index}].propertyKey`}>
            {(field) => (
              <field.TextField
                label={t(($) => $.rules.setField.propertyKeyLabel)}
                description={t(($) => $.rules.setField.propertyKeyHint)}
              />
            )}
          </form.AppField>
        ) : null}
      </Stack>
    )
  },
})

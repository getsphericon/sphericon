import { Stack } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { SetFieldLiteralInput } from '../../components/SetFieldLiteralInput.tsx'
import { submitRefusals } from '../../forms/refusals.ts'
import { withForm } from '../../forms/useAppForm.ts'
import { siteCustomFieldsListOptions } from '../../generated/site/@tanstack/react-query.gen.ts'
import { SetFieldValueKind } from '../../generated/site/types.gen.ts'
import { zSiteUpdateRuleInput } from '../../generated/site/zod.gen.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { blankRule } from './ruleValues.ts'

// The Action of the form these fields are for, by its place in the form's Actions.
const firstAction: { index: number } = { index: 0 }

// The fields of a set_field Action: the Custom field it writes, picked from the Workspace's
// catalogue (a rule never creates one), and what it writes: a value fit for the field's type, a
// clear, or a property of the Event the rule fired on, which is the one Event a Rule has. A write
// reads the fields of the chosen kind and ignores the others (ADR 0206).
export const SetFieldActionFields = withForm({
  defaultValues: blankRule,
  validators: { onDynamic: zSiteUpdateRuleInput, onSubmitAsync: submitRefusals },
  props: firstAction,
  render: function Render({ form, index }) {
    const { t } = useTranslation()
    const { workspaceId } = workspaceRoute.useParams()
    const catalogue = useQuery(siteCustomFieldsListOptions({ path: { workspaceId } }))
    const key = useSelector(form.store, (state) => state.values.actions[index]?.field)
    const kind = useSelector(form.store, (state) => state.values.actions[index]?.valueKind)
    const fields = catalogue.data?.items ?? []
    const type = fields.find((candidate) => candidate.key === key)?.type

    return (
      <Stack gap="xs">
        <form.AppField
          name={`actions[${index}].field`}
          listeners={{
            // A value typed for the previous field's type is not the new one's.
            onChange: () => form.setFieldValue(`actions[${index}].literal`, undefined),
          }}
        >
          {(field) => (
            <field.SelectField
              label={t(($) => $.rules.setField.fieldLabel)}
              description={t(($) => $.rules.setField.fieldHint)}
              searchable
              allowDeselect={false}
              data={fields.map((candidate) => ({ value: candidate.key, label: candidate.name }))}
            />
          )}
        </form.AppField>
        <form.AppField name={`actions[${index}].valueKind`}>
          {(field) => (
            <field.SelectField
              label={t(($) => $.rules.setField.valueKindLabel)}
              allowDeselect={false}
              data={Object.values(SetFieldValueKind).map((valueKind) => ({
                value: valueKind,
                label: t(($) => $.rules.setField.valueKind[valueKind]),
              }))}
            />
          )}
        </form.AppField>
        {kind === SetFieldValueKind.LITERAL ? (
          <form.AppField name={`actions[${index}].literal`}>
            {() => (
              <SetFieldLiteralInput type={type} label={t(($) => $.rules.setField.literalLabel)} />
            )}
          </form.AppField>
        ) : null}
        {kind === SetFieldValueKind.PROPERTY ? (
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

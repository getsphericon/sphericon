import { Radio, Stack } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { withFieldGroup } from '../forms/useAppForm.ts'
import { SetFieldValueKind } from '../generated/site-orval/models.ts'
import type { SiteRuleAction } from '../generated/site-orval/models.ts'
import { getSiteCustomFieldsListQueryOptions } from '../generated/site-orval/site-custom-fields/site-custom-fields.ts'
import { Route as workspaceRoute } from '../routes/workspaces/$workspaceId/route.tsx'
import { SetFieldLiteralInput } from './SetFieldLiteralInput.tsx'

const noField: Pick<SiteRuleAction, 'field' | 'valueKind' | 'literal'> = {
  field: '',
  valueKind: SetFieldValueKind.literal,
}

// The fields of a Set field, a Rule's Action and an Automation's Step: the Custom field it writes,
// picked from the Workspace's catalogue (neither creates one), the kind of write, and the value fit
// for the field's type when it writes one. Where a copied property is read from differs, so a form
// renders the fields of the `property` kind itself, under these.
export const SetFieldFields = withFieldGroup({
  defaultValues: noField,
  props: { fieldHint: '' },
  render: function Render({ group, fieldHint }) {
    const { t } = useTranslation()
    const { workspaceId } = workspaceRoute.useParams()
    const catalogue = useQuery(getSiteCustomFieldsListQueryOptions(workspaceId))
    const key = useSelector(group.store, (state) => state.values.field)
    const kind = useSelector(group.store, (state) => state.values.valueKind)
    const fields = catalogue.data?.items ?? []
    const type = fields.find((candidate) => candidate.key === key)?.type

    return (
      <>
        <group.AppField
          name="field"
          listeners={{
            // A value typed for the previous field's type is not the new one's.
            onChange: () => group.setFieldValue('literal', undefined),
          }}
        >
          {(field) => (
            <field.SelectField
              label={t(($) => $.rules.setField.fieldLabel)}
              description={fieldHint}
              searchable
              allowDeselect={false}
              data={fields.map((candidate) => ({ value: candidate.key, label: candidate.name }))}
            />
          )}
        </group.AppField>
        <group.AppField name="valueKind">
          {(field) => (
            <field.RadioGroupField
              label={t(($) => $.rules.setField.valueKindLabel)}
              withBlockChildren
            >
              <Stack gap="xs">
                {Object.values(SetFieldValueKind).map((valueKind) => (
                  <Radio
                    key={valueKind}
                    value={valueKind}
                    label={t(($) => $.rules.setField.valueKind[valueKind])}
                  />
                ))}
              </Stack>
            </field.RadioGroupField>
          )}
        </group.AppField>
        {kind === SetFieldValueKind.literal ? (
          <group.AppField name="literal">
            {() => (
              <SetFieldLiteralInput type={type} label={t(($) => $.rules.setField.literalLabel)} />
            )}
          </group.AppField>
        ) : null}
      </>
    )
  },
})

import { Stack } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { RecordOptOutFields } from '../../components/RecordOptOutFields.tsx'
import { submitRefusals } from '../../forms/refusals.ts'
import { withForm } from '../../forms/useAppForm.ts'
import { SiteUpdateRuleInput as zSiteUpdateRuleInput } from '../../generated/site-orval/forms.ts'
import { blankRule } from './ruleValues.ts'

// The Action of the form these fields are for, by its place in the form's Actions.
const firstAction: { index: number } = { index: 0 }

// The fields of a record_opt_out Action. A write reads the Automation and the Topic only for their
// own source kinds (ADR 0206).
export const RecordOptOutActionFields = withForm({
  defaultValues: blankRule,
  validators: { onDynamic: zSiteUpdateRuleInput, onSubmitAsync: submitRefusals },
  props: firstAction,
  render: function Render({ form, index }) {
    const { t } = useTranslation()
    return (
      <Stack gap="xs">
        <RecordOptOutFields
          form={form}
          fields={{
            optOutChannel: `actions[${index}].optOutChannel`,
            optOutSourceKind: `actions[${index}].optOutSourceKind`,
            optOutAutomationId: `actions[${index}].optOutAutomationId`,
            optOutTopicId: `actions[${index}].optOutTopicId`,
          }}
          sourceHint={t(($) => $.rules.recordOptOut.sourceHint)}
          cols={{ base: 1, sm: 2 }}
          blankId={null}
        />
      </Stack>
    )
  },
})

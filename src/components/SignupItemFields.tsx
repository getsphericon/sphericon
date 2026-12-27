import { Text } from '@mantine/core'

import { withFieldGroup } from '../forms/useAppForm.ts'
import { SignupItemKind } from '../generated/site-orval/models.ts'
import type { SiteSignupItemList } from '../generated/site-orval/models.ts'
import { blankAnswers } from '../utils/signupItems.ts'
import { SignupLine } from './SignupLine.tsx'

const noItems: { items: Readonly<SiteSignupItemList['items']> } = { items: [] }

// The Sign-up items a form that sets up an account asks (ADR 0062): each required acceptance and
// optional consent as a checkbox beside its line, each notice as its line alone. The boxes are the `accepted` of the form's answers (blankAnswers, src/utils/signupItems.ts), one per item
// in the same order, so a refusal of one shows under it like any field's. A form renders it with
// `fields={{ signupItems: 'signupItems' }}` and the items its answers were made from.
export const SignupItemFields = withFieldGroup({
  defaultValues: { signupItems: blankAnswers(noItems.items) },
  props: noItems,
  render: function Render({ group, items }) {
    return items.map((item, index) =>
      item.kind === SignupItemKind.notice ? (
        <Text key={item.key} size="sm">
          <SignupLine line={item.line} />
        </Text>
      ) : (
        <group.AppField key={item.key} name={`signupItems[${index}].accepted`}>
          {(field) => <field.CheckboxField label={<SignupLine line={item.line} />} />}
        </group.AppField>
      ),
    )
  },
})

import { useTranslation } from 'react-i18next'

import { withFieldGroup } from '../forms/useAppForm.ts'
import { SignupItemKind } from '../generated/site-orval/models.ts'
import type { SiteSignupItemList } from '../generated/site-orval/models.ts'
import { Route as legalDocumentRoute } from '../routes/legal.$key.tsx'
import { blankAnswers } from '../utils/signupItems.ts'
import { AnchorLink } from './RouterLink.tsx'

const noItems: { items: Readonly<SiteSignupItemList['items']> } = { items: [] }

// The Sign-up items a form that sets up an account asks (ADR 0062): each required acceptance and
// optional consent as a checkbox linking to its Legal document, each notice as a link. The boxes
// are the `accepted` of the form's answers (blankAnswers, src/utils/signupItems.ts), one per item
// in the same order, so a refusal of one shows under it like any field's. A form renders it with
// `fields={{ signupItems: 'signupItems' }}` and the items its answers were made from.
export const SignupItemFields = withFieldGroup({
  defaultValues: { signupItems: blankAnswers(noItems.items) },
  props: noItems,
  render: function Render({ group, items }) {
    const { t } = useTranslation()
    return items.map((item, index) =>
      item.kind === SignupItemKind.notice ? (
        <AnchorLink
          key={item.key}
          to={legalDocumentRoute.to}
          params={{ key: item.key }}
          target="_blank"
          size="sm"
        >
          {item.title}
        </AnchorLink>
      ) : (
        <group.AppField key={item.key} name={`signupItems[${index}].accepted`}>
          {(field) => (
            <field.CheckboxField
              label={item.title}
              description={
                <AnchorLink
                  to={legalDocumentRoute.to}
                  params={{ key: item.key }}
                  target="_blank"
                  size="xs"
                >
                  {t(($) => $.signUp.readItem, { title: item.title })}
                </AnchorLink>
              }
            />
          )}
        </group.AppField>
      ),
    )
  },
})

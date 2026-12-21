import { Stack } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useTranslation } from 'react-i18next'

import { HttpHeaderFields } from '../../components/HttpHeaderFields.tsx'
import { submitRefusals } from '../../forms/refusals.ts'
import { withForm } from '../../forms/useAppForm.ts'
import {
  SiteRuleActionFields as zSiteRuleActionFields,
  SiteUpdateRuleInput as zSiteUpdateRuleInput,
} from '../../generated/site-orval/forms.ts'
import { maxItemsOf } from '../../utils/bounds.ts'
import { blankRule } from './ruleValues.ts'

// The most request headers an http Action carries, as the contract declares it.
const HEADERS_LIMIT = maxItemsOf(zSiteRuleActionFields.shape.headers.unwrap())

// The Action of the form these fields are for, by its place in the form's Actions.
const firstAction: { index: number } = { index: 0 }

// The fields of an http Action. The server never reads back the URL, a header's value or the
// signing secret: they read blank, and an Action that already has an id keeps the stored one of each
// it leaves blank.
export const HttpActionFields = withForm({
  defaultValues: blankRule,
  validators: { onDynamic: zSiteUpdateRuleInput, onSubmitAsync: submitRefusals },
  props: firstAction,
  render: function Render({ form, index }) {
    const { t } = useTranslation()
    const saved = useSelector(form.store, (state) => state.values.actions[index]?.id !== '')
    const hasSecret = useSelector(form.store, (state) => state.values.actions[index]?.hasSecret)
    return (
      <Stack gap="xs">
        <form.AppField name={`actions[${index}].url`}>
          {(field) => (
            <field.TextField
              label={t(($) => $.rules.http.urlLabel)}
              description={saved ? t(($) => $.rules.http.keepHint) : undefined}
            />
          )}
        </form.AppField>
        <HttpHeaderFields
          form={form}
          fields={{ headers: `actions[${index}].headers` }}
          stored={saved}
          limit={HEADERS_LIMIT}
        />
        <form.AppField name={`actions[${index}].secret`}>
          {(field) => (
            <field.PasswordField
              label={t(($) => $.rules.http.secretLabel)}
              description={
                hasSecret ? t(($) => $.rules.http.keepHint) : t(($) => $.rules.http.secretHint)
              }
            />
          )}
        </form.AppField>
        <form.AppField name={`actions[${index}].body`}>
          {(field) => (
            <field.TextareaField
              label={t(($) => $.rules.http.bodyLabel)}
              description={t(($) => $.rules.http.bodyHint)}
              autosize
              minRows={3}
            />
          )}
        </form.AppField>
      </Stack>
    )
  },
})

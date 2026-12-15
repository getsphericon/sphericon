import { ActionIcon, Box, Button, Fieldset, Group, Stack } from '@mantine/core'
import { IconTrash } from '@tabler/icons-react'
import { useSelector } from '@tanstack/react-form'
import { useTranslation } from 'react-i18next'

import { submitRefusals } from '../../forms/refusals.ts'
import { withForm } from '../../forms/useAppForm.ts'
import { zSiteRuleActionFields, zSiteUpdateRuleInput } from '../../generated/site/zod.gen.ts'
import { maxItemsOf } from '../../utils/bounds.ts'
import { blankRule } from './ruleValues.ts'

// The most request headers an http Action carries, as the contract declares it.
const HEADERS_LIMIT = maxItemsOf(zSiteRuleActionFields.shape.headers.unwrap())

// The Action of the form these fields are for, by its place in the form's Actions.
const firstAction: { index: number } = { index: 0 }

// The fields of an http Action. The server never reads back the URL, a header's value or the
// signing secret: they read blank, and an Action that already has an id keeps the stored one of each
// it leaves blank. A header's value is a secret (an API key, a bearer token), so it is masked.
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
        <form.AppField name={`actions[${index}].headers`} mode="array">
          {(headers) => (
            <Stack gap="xs">
              {headers.state.value.map(({ value }, row) => (
                // A row is a fieldset named by its place, so its fields and its Remove are told
                // apart from the other rows'.
                <Fieldset
                  // oxlint-disable-next-line react/no-array-index-key -- a header's fields are named by its place in the form (`headers[0].name`), and the contract's headers carry no id
                  key={row}
                  variant="unstyled"
                  m={0}
                  aria-label={t(($) => $.httpHeaders.rowNumbered, { number: row + 1 })}
                >
                  {/* Top-aligned, so a description or an error under one field moves no other;
                      Remove stands beside the input it ends the row with (Mantine's
                      inputContainer), under the label and over its error. */}
                  <Group align="flex-start" wrap="nowrap">
                    <form.AppField name={`actions[${index}].headers[${row}].name`}>
                      {(field) => (
                        <field.TextField flex={1} label={t(($) => $.httpHeaders.nameLabel)} />
                      )}
                    </form.AppField>
                    <form.AppField name={`actions[${index}].headers[${row}].value`}>
                      {(field) => (
                        <field.PasswordField
                          flex={1}
                          label={t(($) => $.httpHeaders.valueLabel)}
                          description={
                            saved && value === '' ? t(($) => $.httpHeaders.keepHint) : undefined
                          }
                          inputContainer={(input) => (
                            <Group gap="xs" wrap="nowrap">
                              <Box flex={1}>{input}</Box>
                              <ActionIcon
                                size="input-sm"
                                variant="subtle"
                                aria-label={t(($) => $.httpHeaders.remove)}
                                onClick={() => headers.removeValue(row)}
                              >
                                <IconTrash size={16} />
                              </ActionIcon>
                            </Group>
                          )}
                        />
                      )}
                    </form.AppField>
                  </Group>
                </Fieldset>
              ))}
              {headers.state.value.length < HEADERS_LIMIT ? (
                <Group>
                  <Button
                    variant="light"
                    size="compact-sm"
                    onClick={() => headers.pushValue({ name: '', value: '' })}
                  >
                    {t(($) => $.httpHeaders.add)}
                  </Button>
                </Group>
              ) : null}
              <headers.ErrorText />
            </Stack>
          )}
        </form.AppField>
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

import { ActionIcon, Box, Fieldset, Group, Stack } from '@mantine/core'
import { IconTrash } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'

import { AddRowButton } from '../forms/AddRowButton.tsx'
import { withFieldGroup } from '../forms/useAppForm.ts'
import { useRowRemoval } from '../forms/useRowRemoval.ts'
import type { HttpStep } from '../generated/site-orval/models.ts'
import { Icon } from './Icon.tsx'

const noHeaders: Pick<HttpStep, 'headers'> = { headers: [] }

// The request headers of an HTTP request a Workspace sets up, as rows of name and value: a Rule's
// http Action and an Automation's HTTP step. A header's value is a secret (an API key, a bearer
// token), so it is masked, and the server never reads it back: a `stored` request keeps the stored
// value of each header left blank. `limit` is the most headers the form's contract takes.
export const HttpHeaderFields = withFieldGroup({
  defaultValues: noHeaders,
  props: { stored: false, limit: 0 },
  render: function Render({ group, stored, limit }) {
    const { t } = useTranslation()
    const { addRef, removeProps } = useRowRemoval()
    return (
      <group.AppField name="headers" mode="array">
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
                  <group.AppField name={`headers[${row}].name`}>
                    {(field) => (
                      <field.TextField flex={1} label={t(($) => $.httpHeaders.nameLabel)} />
                    )}
                  </group.AppField>
                  <group.AppField name={`headers[${row}].value`}>
                    {(field) => (
                      <field.PasswordField
                        flex={1}
                        label={t(($) => $.httpHeaders.valueLabel)}
                        autoComplete="new-password"
                        description={
                          stored && value === '' ? t(($) => $.httpHeaders.keepHint) : undefined
                        }
                        inputContainer={(input) => (
                          <Group gap="xs" wrap="nowrap">
                            <Box flex={1}>{input}</Box>
                            <ActionIcon
                              size="input-sm"
                              variant="subtle"
                              aria-label={t(($) => $.httpHeaders.remove)}
                              {...removeProps(headers, row)}
                            >
                              <Icon icon={IconTrash} />
                            </ActionIcon>
                          </Group>
                        )}
                      />
                    )}
                  </group.AppField>
                </Group>
              </Fieldset>
            ))}
            <Group>
              <AddRowButton
                ref={addRef}
                size="compact-sm"
                limitReason={
                  headers.state.value.length >= limit
                    ? t(($) => $.httpHeaders.limitReached, { limit })
                    : undefined
                }
                onAdd={() => headers.pushValue({ name: '', value: '' })}
              >
                {t(($) => $.httpHeaders.add)}
              </AddRowButton>
            </Group>
            <headers.ErrorText />
          </Stack>
        )}
      </group.AppField>
    )
  },
})

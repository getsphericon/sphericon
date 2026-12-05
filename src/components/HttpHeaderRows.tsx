import { ActionIcon, Button, Fieldset, Group, Stack, TextInput } from '@mantine/core'
import type { GetInputPropsReturnType } from '@mantine/form'
import { IconTrash } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'

import type { AutomationHttpHeader } from '../generated/site/types.gen.ts'
import { zRuleAction } from '../generated/site/zod.gen.ts'
import { maxItemsOf } from '../utils/bounds.ts'
import { PasswordField } from './PasswordField.tsx'

// The most request headers an outgoing HTTP request carries, as the contract declares it: a
// Rule's http Action and an Automation's HTTP step alike.
const HTTP_HEADERS_LIMIT = maxItemsOf(zRuleAction.shape.headers.unwrap())

interface HttpHeaderRowsProps {
  // The headers as edited: the server returns only the name of a stored header, so a value left
  // empty keeps the stored one.
  headers: AutomationHttpHeader[]
  // Whether the headers were saved before: a header with no value then keeps its stored one.
  saved: boolean
  // The change of the whole list: a header added or removed.
  onChange: (headers: AutomationHttpHeader[]) => void
  // The form's props of a header's field (`0.name`, `0.value`): its change, its error and its
  // path, so a refusal shows under the field and a failed submit focuses it.
  inputProps: (field: string) => GetInputPropsReturnType
}

// The request headers of an outgoing HTTP call as rows of name and value, added up to the limit
// and removed one by one. A value is a secret (an API key, a bearer token), so it is masked.
export function HttpHeaderRows({ headers, saved, onChange, inputProps }: HttpHeaderRowsProps) {
  const { t } = useTranslation()

  return (
    <Stack gap="xs">
      {headers.map((header, index) => (
        // A row is a fieldset named by its place, so its fields and its Remove are told apart
        // from the other rows'.
        <Fieldset
          // oxlint-disable-next-line react/no-array-index-key -- a row holds only controlled fields, and the contract's headers carry no id
          key={index}
          variant="unstyled"
          m={0}
          aria-label={t(($) => $.httpHeaders.rowNumbered, { number: index + 1 })}
        >
          <Group align="flex-end" wrap="nowrap">
            <TextInput
              label={t(($) => $.httpHeaders.nameLabel)}
              {...inputProps(`${index}.name`)}
              value={header.name}
            />
            <PasswordField
              label={t(($) => $.httpHeaders.valueLabel)}
              description={saved && !header.value ? t(($) => $.httpHeaders.keepHint) : undefined}
              {...inputProps(`${index}.value`)}
              value={header.value}
            />
            <ActionIcon
              variant="subtle"
              color="red"
              aria-label={t(($) => $.httpHeaders.remove)}
              onClick={() => onChange(headers.filter((_, at) => at !== index))}
            >
              <IconTrash size={16} />
            </ActionIcon>
          </Group>
        </Fieldset>
      ))}
      {headers.length < HTTP_HEADERS_LIMIT ? (
        <Group>
          <Button
            variant="light"
            size="compact-sm"
            onClick={() => onChange([...headers, { name: '', value: '' }])}
          >
            {t(($) => $.httpHeaders.add)}
          </Button>
        </Group>
      ) : null}
    </Stack>
  )
}

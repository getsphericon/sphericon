import { Text } from '@mantine/core'

import { AutocompleteField, PasswordField, SelectField, TextField } from '../../forms/fields.tsx'
import { setupChoice, setupChoices } from './providerSetup.ts'
import type { SetupField } from './providerSetup.ts'

// The input of an account field, by what its manifest says the field takes.
export function AccountFieldInput({
  definition,
  ...props
}: {
  definition: SetupField
  label: string
  description: string | undefined
  withAsterisk?: boolean
}) {
  if (definition.writeOnly) {
    return <PasswordField {...props} />
  }
  if (definition.enum?.length) {
    return <SelectField {...props} data={setupChoices(definition)} allowDeselect={false} />
  }
  if (definition.examples?.length) {
    return (
      <AutocompleteField
        {...props}
        clearable
        data={definition.examples}
        // Mantine matches the value the field holds, and people look a region up by its name.
        filter={({ options, search }) =>
          options.filter(
            (option) =>
              'value' in option &&
              `${option.value} ${setupChoice(definition, option.value)}`
                .toLowerCase()
                .includes(search.trim().toLowerCase()),
          )
        }
        renderOption={({ option }) => (
          <div>
            <Text size="sm">{setupChoice(definition, option.value)}</Text>
            <Text size="xs" c="dimmed">
              {option.value}
            </Text>
          </div>
        )}
      />
    )
  }
  return <TextField {...props} />
}

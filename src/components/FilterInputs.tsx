import { MultiSelect, Select, TextInput } from '@mantine/core'
import type { MultiSelectProps, SelectProps, TextInputProps } from '@mantine/core'

type FilterProps<Props> = Omit<Props, 'size' | 'label' | 'placeholder'> & { placeholder: string }

export function FilterTextInput(props: FilterProps<TextInputProps>) {
  return <TextInput size="xs" w={168} miw={0} aria-label={props.placeholder} {...props} />
}

export function FilterSelect(props: FilterProps<SelectProps>) {
  return <Select size="xs" w={140} miw={0} aria-label={props.placeholder} {...props} />
}

// FilterMultiSelect is a filter that matches any of the values picked. Its placeholder shows only
// while nothing is picked, so it labels the field for a screen reader too.
export function FilterMultiSelect(props: FilterProps<MultiSelectProps>) {
  return <MultiSelect size="xs" w={180} miw={0} aria-label={props.placeholder} {...props} />
}

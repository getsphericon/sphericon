import { Select, TextInput } from '@mantine/core'
import type { SelectProps, TextInputProps } from '@mantine/core'

// Inside the data grid's toolbar a filter takes `size="grid-toolbar"`, the size of the grid's own
// filters; elsewhere Mantine's default.
type FilterProps<Props> = Omit<Props, 'label' | 'placeholder'> & { placeholder: string }

export function FilterTextInput(props: FilterProps<TextInputProps>) {
  return <TextInput w={168} miw={0} aria-label={props.placeholder} {...props} />
}

export function FilterSelect(props: FilterProps<SelectProps>) {
  return <Select w={140} miw={0} aria-label={props.placeholder} {...props} />
}

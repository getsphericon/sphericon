import { Select, TextInput } from '@mantine/core'
import type { SelectProps, TextInputProps } from '@mantine/core'

type FilterProps<Props> = Omit<Props, 'size' | 'label' | 'placeholder'> & { placeholder: string }

export function FilterTextInput(props: FilterProps<TextInputProps>) {
  return <TextInput size="xs" w={168} miw={0} aria-label={props.placeholder} {...props} />
}

export function FilterSelect(props: FilterProps<SelectProps>) {
  return <Select size="xs" w={140} miw={0} aria-label={props.placeholder} {...props} />
}

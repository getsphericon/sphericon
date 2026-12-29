import { Select, TextInput } from '@mantine/core'
import type { SelectProps, TextInputProps } from '@mantine/core'
import { DataGrid } from '@mantine/data-grid'
import { useDisclosure } from '@mantine/hooks'

// A text filter of a grid's toolbar, as wide as a table's text search (theme.tsx).
export function FilterTextInput(
  props: Omit<TextInputProps, 'label' | 'placeholder'> & { placeholder: string },
) {
  return <TextInput w="15rem" miw={0} aria-label={props.placeholder} {...props} />
}

// SelectChip is a filter chip that picks one of many options, for a filter that is not a column's
// (the grid's own `DataGrid.SelectFilter` is) or whose options are grouped or drawn in their own way:
// the chip opens a searchable select, and a pick closes it. `shown` is the picked option in words.
export function SelectChip({
  label,
  shown,
  onChange,
  ...props
}: Omit<
  SelectProps,
  'label' | 'aria-label' | 'searchable' | 'clearable' | 'comboboxProps' | 'onChange'
> & {
  label: string
  shown: string | null
  onChange: (value: string | null) => void
}) {
  const [opened, { toggle, close }] = useDisclosure(false)
  return (
    <DataGrid.FilterChip
      label={label}
      value={shown}
      onClear={() => onChange(null)}
      controlProps={{ onClick: toggle }}
      popoverProps={{ opened, onDismiss: close }}
    >
      <Select
        {...props}
        aria-label={label}
        searchable
        miw={320}
        // Inside the chip's popover, which a click outside it closes.
        comboboxProps={{ withinPortal: false }}
        onChange={(value) => {
          onChange(value)
          close()
        }}
      />
    </DataGrid.FilterChip>
  )
}

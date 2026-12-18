import { Autocomplete, Text } from '@mantine/core'
import { getWidgetDescription, labelValue, toInputValue, widgetDrawsLabel } from '@rjsf/utils'
import type { WidgetProps } from '@rjsf/utils'

// The widget of a field with `examples` (ADR 0307): a Mantine Autocomplete over them, each named by
// `x-labels`, found by its name or its value, and taking any other value as typed. It is our own
// because RJSF's Mantine theme draws `examples` as a browser `datalist`, which shows no names.
export function ExamplesWidget(props: WidgetProps) {
  const { id, htmlName, value, required, disabled, readonly, label, schema, onChange } = props
  const examples = Array.isArray(schema.examples)
    ? schema.examples.filter((example) => typeof example === 'string')
    : []
  const labels: unknown = Reflect.get(schema, 'x-labels')
  const nameOf = (example: string) => {
    const name = typeof labels === 'object' && labels !== null ? Reflect.get(labels, example) : null
    return typeof name === 'string' ? name : example
  }
  return (
    <Autocomplete
      id={id}
      name={htmlName ?? id}
      value={String(toInputValue(value))}
      data={examples}
      required={required ?? false}
      disabled={Boolean(disabled || readonly)}
      label={labelValue(label || undefined, !widgetDrawsLabel(props), false)}
      description={getWidgetDescription(props)?.text}
      onChange={(text) => onChange(text === '' ? undefined : text)}
      // Mantine matches the value the field holds, and people look a region up by its name.
      filter={({ options, search }) =>
        options.filter(
          (option) =>
            'value' in option &&
            `${option.value} ${nameOf(option.value)}`
              .toLowerCase()
              .includes(search.trim().toLowerCase()),
        )
      }
      renderOption={({ option }) => (
        <div>
          <Text size="sm">{nameOf(option.value)}</Text>
          <Text size="xs" c="dimmed">
            {option.value}
          </Text>
        </div>
      )}
    />
  )
}

import {
  Checkbox,
  ColorInput,
  MultiSelect,
  NativeSelect,
  NumberInput,
  Radio,
  SegmentedControl,
  Select,
  Switch,
  TagsInput,
  Textarea,
  TextInput,
} from '@mantine/core'
import type {
  CheckboxProps,
  ColorInputProps,
  MultiSelectProps,
  NativeSelectProps,
  NumberInputProps,
  PasswordInputProps,
  RadioGroupProps,
  SegmentedControlProps,
  SelectProps,
  SwitchProps,
  TagsInputProps,
  TextareaProps,
  TextInputProps,
} from '@mantine/core'
import { DateInput, TimeInput } from '@mantine/dates'
import type { DateInputProps, TimeInputProps } from '@mantine/dates'
import { useSelector } from '@tanstack/react-form'
import type { ComponentProps } from 'react'

import { OneTimeCodeInput } from '../components/OneTimeCodeInput.tsx'
import { PasswordField as PasswordInput } from '../components/PasswordField.tsx'
import { numberOrNull, shownError } from './fieldState.ts'
import { useFieldContext } from './formContext.ts'

// The Mantine inputs bound to a field of a TanStack form (ADR 0205), so that a page names a field
// and its label and wires nothing else. Each takes its value, its change, its blur and its error
// from the field of the `form.AppField` it is rendered in, and every other prop as Mantine has it.
// None takes a pending state: a form blocked by its Save is a `<fieldset disabled>` (Mantine
// `Fieldset`) around it, which disables every input inside.
type Bound<TProps> = Omit<
  TProps,
  'value' | 'defaultValue' | 'onChange' | 'onBlur' | 'error' | 'name'
>

// The field of the enclosing `form.AppField` and the error it shows (fieldState.ts). The field is
// read as the library's examples read it (`field.state`), which re-renders on each of its changes;
// whether a submit was tried is the form's, read from its store by a selector, since a component
// that reads `form.state` alone is not re-rendered by it.
function useBoundField<TValue>() {
  const field = useFieldContext<TValue>()
  const submitted = useSelector(field.form.store, (state) => state.submissionAttempts > 0)
  return { field, error: shownError(field.state.meta, submitted) }
}

export function TextField(props: Bound<TextInputProps>) {
  const { field, error } = useBoundField<string>()
  return (
    <TextInput
      {...props}
      name={field.name}
      value={field.state.value}
      onChange={(event) => field.handleChange(event.currentTarget.value)}
      onBlur={field.handleBlur}
      error={error}
    />
  )
}

export function TextareaField(props: Bound<TextareaProps>) {
  const { field, error } = useBoundField<string>()
  return (
    <Textarea
      {...props}
      name={field.name}
      value={field.state.value}
      onChange={(event) => field.handleChange(event.currentTarget.value)}
      onBlur={field.handleBlur}
      error={error}
    />
  )
}

// The app's password input (src/components/PasswordField.tsx), which marks a refused password
// invalid for a screen reader.
export function PasswordField(props: Bound<PasswordInputProps>) {
  const { field, error } = useBoundField<string>()
  return (
    <PasswordInput
      {...props}
      name={field.name}
      value={field.state.value}
      onChange={(event) => field.handleChange(event.currentTarget.value)}
      onBlur={field.handleBlur}
      error={error}
    />
  )
}

// An authenticator app's code, one box per digit (src/components/OneTimeCodeInput.tsx); its
// boxes take no blur of their own.
export function OneTimeCodeField(props: Bound<ComponentProps<typeof OneTimeCodeInput>>) {
  const { field, error } = useBoundField<string>()
  return (
    <OneTimeCodeInput
      {...props}
      value={field.state.value}
      onChange={(value) => field.handleChange(value)}
      error={error}
    />
  )
}

export function SelectField(props: Bound<SelectProps>) {
  const { field, error } = useBoundField<string | null>()
  return (
    <Select
      {...props}
      name={field.name}
      value={field.state.value}
      onChange={(value) => field.handleChange(value)}
      onBlur={field.handleBlur}
      error={error}
    />
  )
}

// A Select over values of the field that are not strings (a column's index, a column of an import):
// Mantine's options are strings, so the page gives the option each value shows as and the value
// each option stands for.
export function SelectOfField<TValue>({
  toOption,
  fromOption,
  ...props
}: Bound<SelectProps> & {
  toOption: (value: TValue) => string | null
  fromOption: (option: string | null) => TValue
}) {
  const { field, error } = useBoundField<TValue>()
  return (
    <Select
      {...props}
      name={field.name}
      value={toOption(field.state.value)}
      onChange={(option) => field.handleChange(fromOption(option))}
      onBlur={field.handleBlur}
      error={error}
    />
  )
}

// A color as the input writes it in its `format` (the page's: hex for the contract's `#rrggbb`).
export function ColorField(props: Bound<ColorInputProps>) {
  const { field, error } = useBoundField<string>()
  return (
    <ColorInput
      {...props}
      name={field.name}
      value={field.state.value}
      onChange={(value) => field.handleChange(value)}
      onBlur={field.handleBlur}
      error={error}
    />
  )
}

// A native select's value is one of its options, which the page gives as the field's own values.
export function NativeSelectField(props: Bound<NativeSelectProps>) {
  const { field, error } = useBoundField<string>()
  return (
    <NativeSelect
      {...props}
      name={field.name}
      value={field.state.value}
      onChange={(event) => field.handleChange(event.currentTarget.value)}
      onBlur={field.handleBlur}
      error={error}
    />
  )
}

export function MultiSelectField(props: Bound<MultiSelectProps>) {
  const { field, error } = useBoundField<string[]>()
  return (
    <MultiSelect
      {...props}
      name={field.name}
      value={field.state.value}
      onChange={(value) => field.handleChange(value)}
      onBlur={field.handleBlur}
      error={error}
    />
  )
}

export function TagsField(props: Bound<TagsInputProps>) {
  const { field, error } = useBoundField<string[]>()
  return (
    <TagsInput
      {...props}
      name={field.name}
      value={field.state.value}
      onChange={(value) => field.handleChange(value)}
      onBlur={field.handleBlur}
      error={error}
    />
  )
}

// A calendar date as the contract writes it (`YYYY-MM-DD`), or null while none is picked.
export function DateField(props: Bound<DateInputProps>) {
  const { field, error } = useBoundField<string | null>()
  return (
    <DateInput
      {...props}
      name={field.name}
      value={field.state.value}
      onChange={(value) => field.handleChange(value)}
      onBlur={field.handleBlur}
      error={error}
    />
  )
}

// A local time of day as the input writes it, HH:MM ('' while blank).
export function TimeField(props: Bound<TimeInputProps>) {
  const { field, error } = useBoundField<string>()
  return (
    <TimeInput
      {...props}
      name={field.name}
      value={field.state.value}
      onChange={(event) => field.handleChange(event.currentTarget.value)}
      onBlur={field.handleBlur}
      error={error}
    />
  )
}

// A number, or null while the input is blank (numberOrNull); Mantine shows null as ''.
export function NumberField(props: Bound<NumberInputProps>) {
  const { field, error } = useBoundField<number | null>()
  return (
    <NumberInput
      {...props}
      name={field.name}
      value={field.state.value ?? ''}
      onChange={(value) => field.handleChange(numberOrNull(value))}
      onBlur={field.handleBlur}
      error={error}
    />
  )
}

export function SwitchField(props: Bound<Omit<SwitchProps, 'checked'>>) {
  const { field, error } = useBoundField<boolean>()
  return (
    <Switch
      {...props}
      name={field.name}
      checked={field.state.value}
      onChange={(event) => field.handleChange(event.currentTarget.checked)}
      onBlur={field.handleBlur}
      error={error}
    />
  )
}

export function CheckboxField(props: Bound<Omit<CheckboxProps, 'checked'>>) {
  const { field, error } = useBoundField<boolean>()
  return (
    <Checkbox
      {...props}
      name={field.name}
      checked={field.state.value}
      onChange={(event) => field.handleChange(event.currentTarget.checked)}
      onBlur={field.handleBlur}
      error={error}
    />
  )
}

// One choice of the Radio children it is given, or null while none is picked.
export function RadioGroupField(props: Bound<RadioGroupProps>) {
  const { field, error } = useBoundField<string | null>()
  return (
    <Radio.Group
      {...props}
      name={field.name}
      value={field.state.value}
      onChange={(value) => field.handleChange(value)}
      onBlur={field.handleBlur}
      error={error}
    />
  )
}

// One of the segments it is given (`data`), which the field always holds: a segmented control
// has no blank. It takes no blur and shows no error of its own.
export function SegmentedControlField(props: Bound<SegmentedControlProps>) {
  const { field } = useBoundField<string>()
  return (
    <SegmentedControl
      {...props}
      name={field.name}
      value={field.state.value}
      onChange={(value) => field.handleChange(value)}
    />
  )
}

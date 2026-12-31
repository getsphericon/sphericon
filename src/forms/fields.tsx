import {
  Autocomplete,
  Checkbox,
  ColorInput,
  FileInput,
  Input,
  MultiSelect,
  NumberInput,
  PhoneInput,
  Radio,
  SegmentedControl,
  Select,
  TagsInput,
  Textarea,
  TextInput,
} from '@mantine/core'
import type {
  AutocompleteProps,
  CheckboxProps,
  ColorInputProps,
  FileInputProps,
  InputWrapperProps,
  MultiSelectProps,
  NumberInputProps,
  PhoneInputProps,
  RadioGroupProps,
  SegmentedControlProps,
  SelectProps,
  TagsInputProps,
  TextareaProps,
  TextInputProps,
} from '@mantine/core'
import { DateInput, DateTimePicker, TimeInput } from '@mantine/dates'
import type { DateInputProps, DateTimePickerProps, TimeInputProps } from '@mantine/dates'
import { useState } from 'react'
import type { ComponentProps } from 'react'

import { OneTimeCodeInput } from '../components/OneTimeCodeInput.tsx'
import { PasswordField as PasswordInput } from '../components/PasswordField.tsx'
import type { PasswordFieldProps } from '../components/PasswordField.tsx'
import { TopicSelect } from '../components/TopicSelect.tsx'
import { useCalendarLabels } from '../hooks/useCalendarLabels.ts'
import { numberOrNull } from './fieldState.ts'
import { useBoundField } from './useBoundField.ts'

// The Mantine inputs bound to a field of a TanStack form (ADR 0205), so that a page names a field
// and its label and wires nothing else. Each takes its value, its change and its error from the
// field of the `form.AppField` it is rendered in, and every other prop as Mantine has it. None tells
// the field of its blur: no form checks anything then (ADR 0205), and TanStack Form would take a
// refusal off the field, which stays until the field changes.
// None takes a pending state: a form blocked by its Save is a `<fieldset disabled>` (Mantine
// `Fieldset`) around it, which disables every input inside.
type Bound<TProps> = Omit<
  TProps,
  'value' | 'defaultValue' | 'onChange' | 'onBlur' | 'error' | 'name'
>

export function TextField(props: Bound<TextInputProps>) {
  const { field, error } = useBoundField<string>()
  return (
    <TextInput
      {...props}
      name={field.name}
      value={field.state.value}
      onChange={(event) => field.handleChange(event.currentTarget.value)}
      error={error}
    />
  )
}

// An optional text the contract holds as null while none is given (an address that may be unset):
// a blank input is null, never ''. This is the widget-shape exception to "no layer converts between
// the API and a form": a text input can only hold a string, so it shows null as blank and gives
// blank back as null, the one value the contract has for "none".
export function NullableTextField(props: Bound<TextInputProps>) {
  const { field, error } = useBoundField<string | null>()
  return (
    <TextInput
      {...props}
      name={field.name}
      value={field.state.value ?? ''}
      onChange={(event) => {
        const text = event.currentTarget.value
        field.handleChange(text === '' ? null : text)
      }}
      error={error}
    />
  )
}

// A phone number as E.164 ("+12025551234"), with its country picked from a list or read from the
// dial code; '' while the input is blank. The server refuses a number it cannot read at its field.
// The country's button shows its code alone, so its name holds the code too: a person who speaks to
// the page says what they see.
export function PhoneField(props: Bound<PhoneInputProps>) {
  const { field, error } = useBoundField<string>()
  return (
    <PhoneInput
      getCountryLabel={(country) => `${country.iso2.toUpperCase()} ${country.name}`}
      {...props}
      name={field.name}
      value={field.state.value}
      onChange={(value) => field.handleChange(value)}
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
      error={error}
    />
  )
}

// The app's password input (src/components/PasswordField.tsx), which marks a refused password
// invalid for a screen reader.
export function PasswordField(props: Bound<PasswordFieldProps>) {
  const { field, error } = useBoundField<string | undefined>()
  return (
    <PasswordInput
      {...props}
      name={field.name}
      value={field.state.value ?? ''}
      onChange={(event) => field.handleChange(event.currentTarget.value)}
      error={error}
    />
  )
}

// An authenticator app's code, one box per digit (src/components/OneTimeCodeInput.tsx); its
// boxes share a blur when focus leaves the code.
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
      error={error}
    />
  )
}

export function TopicSelectField({
  blankId = null,
  ...props
}: Bound<ComponentProps<typeof TopicSelect>> & { blankId?: string | null }) {
  const { field, error } = useBoundField<string | null>()
  return (
    <TopicSelect
      {...props}
      name={field.name}
      value={field.state.value}
      onChange={(topic) => field.handleChange(topic?.id ?? blankId)}
      error={error}
    />
  )
}

// A text with known values to pick from, which takes any other too.
export function AutocompleteField(props: Bound<AutocompleteProps>) {
  const { field, error } = useBoundField<string>()
  return (
    <Autocomplete
      {...props}
      name={field.name}
      value={field.state.value}
      onChange={(value) => field.handleChange(value)}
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
      error={error}
    />
  )
}

// One file, or null while none is picked: a write that sends a file whole as its body (a CSV
// import's upload).
export function FileField(props: Bound<FileInputProps>) {
  const { field, error } = useBoundField<File | null>()
  return (
    <FileInput
      {...props}
      name={field.name}
      value={field.state.value}
      onChange={(file) => field.handleChange(file)}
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
      error={error}
    />
  )
}

// A calendar date as the contract writes it (`YYYY-MM-DD`), or null while none is picked.
export function DateField(props: Bound<DateInputProps>) {
  const { field, error } = useBoundField<string | null>()
  const calendarLabels = useCalendarLabels()
  return (
    <DateInput
      ariaLabels={calendarLabels}
      {...props}
      name={field.name}
      value={field.state.value}
      onChange={(value) => field.handleChange(value)}
      error={error}
    />
  )
}

// The picker returns YYYY-MM-DD HH:mm:ss. The scheduling contract takes local minutes,
// YYYY-MM-DDTHH:mm, on the Workspace's clock.
export function DateTimeField(props: Bound<Omit<DateTimePickerProps, 'ref'>>) {
  const { field, error } = useBoundField<string>()
  const calendarLabels = useCalendarLabels()
  return (
    <DateTimePicker
      ariaLabels={calendarLabels}
      {...props}
      name={field.name}
      value={field.state.value || null}
      onChange={(value) => field.handleChange(value?.slice(0, 16).replace(' ', 'T') ?? '')}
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
      error={error}
    />
  )
}

// A number, or null while the input is blank (numberOrNull); Mantine shows null as ''.
// Mantine's NumberInput shows the value it is given, and hands a number not yet finished ('-', '1.')
// as text, which the form holds as null. The field keeps the text typed while the form holds the
// number it reads as, and shows the form's value once that is another (a reset, a value set).
export function NumberField(props: Bound<NumberInputProps>) {
  const { field, error } = useBoundField<number | null>()
  const [typed, setTyped] = useState<number | string>(field.state.value ?? '')
  const shown = numberOrNull(typed) === field.state.value ? typed : (field.state.value ?? '')
  return (
    <NumberInput
      {...props}
      name={field.name}
      value={shown}
      onChange={(value) => {
        setTyped(value)
        field.handleChange(numberOrNull(value))
      }}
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
      error={error}
    />
  )
}

// A Radio.Group over values of the field that are not strings (a lifetime in days, or none), as
// SelectOfField is a Select over them.
export function RadioGroupOfField<TValue>({
  toOption,
  fromOption,
  ...props
}: Bound<RadioGroupProps> & {
  toOption: (value: TValue) => string | null
  fromOption: (option: string) => TValue
}) {
  const { field, error } = useBoundField<TValue>()
  return (
    <Radio.Group
      {...props}
      name={field.name}
      value={toOption(field.state.value)}
      onChange={(option) => field.handleChange(fromOption(option))}
      error={error}
    />
  )
}

// One of the segments it is given (`data`), which the field always holds: a segmented control
// has no blank. Mantine's control has no label or error of its own: given a `label` (or a
// `description`) it is wrapped in an Input.Wrapper that shows them with the field's error, as an
// input does; without one the error shows under the bare control, which a Stack stretches, so no
// wrapper goes around it.
export function SegmentedControlField({
  label,
  description,
  withAsterisk,
  ...props
}: Bound<SegmentedControlProps> &
  Pick<InputWrapperProps, 'label' | 'description' | 'withAsterisk'>) {
  const { field, error } = useBoundField<string>()
  const control = (
    <SegmentedControl
      {...props}
      name={field.name}
      value={field.state.value}
      onChange={(value) => field.handleChange(value)}
    />
  )
  if (label === undefined && description === undefined) {
    return (
      <>
        {control}
        <ErrorText />
      </>
    )
  }
  return (
    <Input.Wrapper
      withBlockChildren
      label={label}
      description={description}
      withAsterisk={withAsterisk ?? false}
      error={error}
    >
      {control}
    </Input.Wrapper>
  )
}

// The error of a field no input of its own shows: a list's (`mode="array"`), whose rows are fields
// of their own, or a value one editor writes with another. It goes under what edits the field.
export function ErrorText() {
  const { error } = useBoundField<unknown>()
  return error === undefined ? null : <Input.Error>{error}</Input.Error>
}

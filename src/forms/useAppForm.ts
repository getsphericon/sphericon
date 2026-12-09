import { createFormHook } from '@tanstack/react-form'

import {
  CheckboxField,
  ColorField,
  DateField,
  DateTimeField,
  ErrorText,
  MultiSelectField,
  NativeSelectField,
  NumberField,
  OneTimeCodeField,
  PasswordField,
  PhoneField,
  RadioGroupField,
  SegmentedControlField,
  SelectField,
  SelectOfField,
  SwitchField,
  TagsField,
  TextareaField,
  TextField,
  TimeField,
} from './fields.tsx'
import { fieldContext, formContext } from './formContext.ts'

// The console's form (ADR 0205): TanStack Form's createFormHook with the Mantine inputs bound once,
// so a page renders `<form.AppField name="email">{(field) => <field.TextField label=… />}</form.AppField>`
// and never wires a value, a change or an error by hand. A part of a form shared by two pages (a
// create and an edit) takes the form through withForm.
export const { useAppForm, withForm, withFieldGroup } = createFormHook({
  fieldContext,
  formContext,
  fieldComponents: {
    TextField,
    PhoneField,
    TextareaField,
    PasswordField,
    OneTimeCodeField,
    RadioGroupField,
    SegmentedControlField,
    SelectField,
    SelectOfField,
    NativeSelectField,
    MultiSelectField,
    TagsField,
    DateField,
    DateTimeField,
    TimeField,
    NumberField,
    SwitchField,
    CheckboxField,
    ColorField,
    ErrorText,
  },
  formComponents: {},
})

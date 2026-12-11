import { createFormHook, revalidateLogic } from '@tanstack/react-form'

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
//
// Every form has one validation mode (ADR 0228): quiet until the first submit, then checked on each
// change. It is TanStack Form's own revalidation logic, set here for all, so a form's schema is its
// `validators: { onDynamic }` and no form, field or page sets a timing of its own.
const {
  useAppForm: useConfiguredForm,
  withForm,
  withFieldGroup,
} = createFormHook({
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

export { withFieldGroup, withForm }

const validationLogic = revalidateLogic()

export const useAppForm: typeof useConfiguredForm = (options) =>
  useConfiguredForm({ ...options, validationLogic })

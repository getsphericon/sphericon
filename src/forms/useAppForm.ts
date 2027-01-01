import { createFormHook, revalidateLogic } from '@tanstack/react-form'
import type { ValidationLogicFn } from '@tanstack/react-form'

import {
  AutocompleteField,
  CheckboxField,
  ColorField,
  DateField,
  DateTimeField,
  ErrorText,
  FileField,
  MultiSelectField,
  NullableTextField,
  NumberField,
  OneTimeCodeField,
  PasswordField,
  PhoneField,
  RadioGroupField,
  RadioGroupOfField,
  SegmentedControlField,
  SelectField,
  SelectOfField,
  TagsField,
  TextareaField,
  TextField,
  TimeField,
  TopicSelectField,
} from './fields.tsx'
import { fieldContext, formContext } from './formContext.ts'
import { LeaveGuard } from './LeaveGuard.tsx'
import { AuthorizationField, SchemaField, SettingsField } from './SchemaField.tsx'

// The frontend's form (ADR 0205): TanStack Form's createFormHook with the Mantine inputs bound once,
// so a page renders `<form.AppField name="email">{(field) => <field.TextField label=… />}</form.AppField>`
// and never wires a value, a change or an error by hand. A part of a form shared by two pages (a
// create and an edit) takes the form through withForm. A form a person can leave half-typed renders
// `<form.AppForm><form.LeaveGuard …/></form.AppForm>`.
//
// Every form has one validation mode (ADR 0205): quiet until the first submit, then checked on each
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
    NullableTextField,
    PhoneField,
    TextareaField,
    PasswordField,
    OneTimeCodeField,
    RadioGroupField,
    RadioGroupOfField,
    SegmentedControlField,
    SelectField,
    TopicSelectField,
    AutocompleteField,
    SelectOfField,
    SchemaField,
    AuthorizationField,
    SettingsField,
    MultiSelectField,
    TagsField,
    DateField,
    DateTimeField,
    TimeField,
    NumberField,
    CheckboxField,
    ColorField,
    FileField,
    ErrorText,
  },
  formComponents: { LeaveGuard },
})

export { withFieldGroup, withForm }

const revalidate = revalidateLogic()

// A refusal of the submit's write is the field errors its async validator returned (`refusedBy`),
// and TanStack Form takes such errors off a field only when a sync validator of the same kind runs
// at the next submit, or when that field itself changes. Without one, a list refused as a whole
// (`entries`), which changes only through the rows (fields of their own), keeps its error and its
// submit stops before sending. This validator checks nothing and gives every submit that run. It is
// needed together with `submitForm`, which runs the sync submit validation before `handleSubmit`
// (the form's own run of it comes after the fields', too late): without a sync submit validator
// that call has nothing to run (checked on @tanstack/form-core 1.33, forms.test.tsx).
const dropsRefusals = () => undefined

// Supply the default only when TanStack runs the form's sync submit validators. The
// page's own validator, if present, takes precedence.
const validationLogic: ValidationLogicFn = (props) => {
  const { event, group } = props
  if (event.type === 'submit' && !event.async && event.fieldName === undefined && !group) {
    return revalidate({ ...props, validators: { onSubmit: dropsRefusals, ...props.validators } })
  }
  return revalidate(props)
}

export const useAppForm: typeof useConfiguredForm = (options) =>
  useConfiguredForm({ ...options, validationLogic })

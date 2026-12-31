import { createFormHookContexts } from '@tanstack/react-form'

// The contexts createFormHook (useAppForm.ts) binds the frontend's field components through: a
// bound field (fields.tsx) reads the field of the `form.AppField` it is rendered in from here,
// rather than being handed it as a prop on every use.
export const { fieldContext, formContext, useFieldContext, useFormContext } =
  createFormHookContexts()

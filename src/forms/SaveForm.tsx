import { Fieldset } from '@mantine/core'
import type { AnyFormApi } from '@tanstack/react-form'
import type { ReactNode } from 'react'

import { submitForm } from './submitForm.ts'

// SaveForm is the `<form>` of a console form, written once so that every page submits and blocks
// alike (ADR 0205): its submit is submitForm, and while its Save is pending a disabled fieldset
// disables every input and button inside, which the bound fields leave to it. The page's buttons
// go inside, its Save a `type="submit"` button.
export function SaveForm({
  form,
  pending,
  children,
}: {
  form: AnyFormApi
  pending: boolean
  children: ReactNode
}) {
  return (
    <form
      onSubmit={(event) => {
        event.preventDefault()
        void submitForm(form)
      }}
    >
      <Fieldset variant="unstyled" disabled={pending}>
        {children}
      </Fieldset>
    </form>
  )
}

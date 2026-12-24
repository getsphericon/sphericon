import { Fieldset } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import type { AnyFormApi } from '@tanstack/react-form'
import type { ReactNode } from 'react'

import { useUnsavedInModal } from '../hooks/formModalContext.ts'
import { submitForm } from './submitForm.ts'

// SaveForm is the `<form>` of a console form, written once so that every page submits and blocks
// alike (ADR 0205): its submit is `submitForm`, and while its Save is pending a disabled fieldset
// disables every input and button inside, which the bound fields leave to it. The page's buttons
// go inside, its Save a `type="submit"` button. A row that also holds another form (the editor's
// test send) cannot go inside, since a form cannot nest: its Save names this form by `id` with the
// button's `form` attribute, and its buttons wait for the write themselves.
// The form takes no validation of the browser's (`noValidate`): a field's `required` or
// `type="email"` would stop the submit with the browser's own bubble before the form's schema
// runs, so the error under the field would never show. `required` still marks the field for a
// screen reader.
export function SaveForm({
  form,
  pending,
  id,
  children,
}: {
  form: AnyFormApi
  pending: boolean
  id?: string
  children: ReactNode
}) {
  // A form in a FormModal is asked about before the modal closes (ADR 0372): the same test as
  // LeaveGuard's, where isDirty would stay once a value was typed back.
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)
  useUnsavedInModal(changed && !pending)
  return (
    <form
      id={id}
      noValidate
      onSubmit={(event) => {
        // A form in an editor's portal bubbles through React's tree.
        if (event.target !== event.currentTarget) {
          return
        }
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

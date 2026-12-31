import { Fieldset } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import type { AnyFormApi } from '@tanstack/react-form'
import type { ReactNode } from 'react'

import { CloseGuard } from '../components/CloseGuard.tsx'
import { submitForm } from './submitForm.ts'

// SaveForm is the `<form>` of a frontend form, written once so that every page submits and blocks
// alike (ADR 0205): its submit is `submitForm`, and while its Save is pending a disabled fieldset
// disables every input and button inside, which the bound fields leave to it. The page's buttons
// go inside, its Save a `type="submit"` button. A row that also holds another form (the editor's
// test send) cannot go inside, since a form cannot nest: its Save names this form by `id` with the
// button's `form` attribute, and its buttons wait for the write themselves.
// The form takes no validation of the browser's (`noValidate`): a field's `required` or
// `type="email"` would stop the submit with the browser's own bubble before the form's schema
// runs, so the error under the field would never show. `required` still marks the field for a
// screen reader.
// In a modal it asks before the person closes it with edits (`CloseGuard`). `saving` is the write
// that carries them, where `pending` also blocks the form for another one. `savesNothing` is a
// form whose answer shows in the same modal (a lookup, a test send, a preview): there is nothing
// to lose, so it asks nothing. `onAsk` is called when it asks.
export function SaveForm({
  form,
  pending,
  saving = pending,
  savesNothing = false,
  onAsk,
  id,
  children,
}: {
  form: AnyFormApi
  pending: boolean
  saving?: boolean
  savesNothing?: boolean
  onAsk?: () => void
  id?: string
  children: ReactNode
}) {
  // Follows the values, as LeaveGuard does: isDirty stays once a value was typed back.
  const changed = useSelector(form.store, (state) => !state.isDefaultValue)
  return (
    <>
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
        <Fieldset variant="unstyled" m={0} disabled={pending}>
          {children}
        </Fieldset>
      </form>
      <CloseGuard unsaved={changed && !saving && !savesNothing} onAsk={onAsk} />
    </>
  )
}

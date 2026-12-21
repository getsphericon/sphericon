import type { AnyFormApi } from '@tanstack/react-form'

// submitForm is every write of a form: its `handleSubmit`, the action named in the submit's meta
// (ADR 0228). A refusal of the last write is the field errors its async validator returned
// (`refusedBy`), and TanStack Form takes those off a field only at the form's own validation,
// which `handleSubmit` reaches after it has stopped at a field that still holds one: a list refused
// as a whole (`entries`) changes through its rows, which are fields of their own, so its Save would
// never be sent again, and a second Save of the same values would stop without a word. The form's
// sync submit validation (`useAppForm` gives it one: without a sync validator `validateSync` has
// nothing to run) runs first and takes them off; whether they are still refused is the server's to
// say again.
export async function submitForm(form: AnyFormApi, meta?: unknown) {
  if (form.state.isSubmitting) {
    return
  }
  form.validateSync('submit')
  await form.handleSubmit(meta)
}

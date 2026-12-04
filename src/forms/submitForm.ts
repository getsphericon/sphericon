import type { AnyFormApi } from '@tanstack/react-form'

// submitForm is a form's Save: its handleSubmit, with the server's last refusal (showFieldErrors)
// taken off the fields first. handleSubmit stops at a field that holds an error, and a field with
// no validator of its own (the form's schema checks it) keeps the server's message until its own
// value changes: a second Save of the same values would stop there without a word. Whether they
// are still refused is the server's to say again.
export async function submitForm(form: AnyFormApi) {
  for (const name of Object.keys(form.fieldInfo)) {
    if (form.getFieldMeta(name)?.errorMap.onSubmit !== undefined) {
      form.setFieldMeta(name, (meta) => ({
        ...meta,
        errorMap: { ...meta.errorMap, onSubmit: undefined },
      }))
    }
  }
  await form.handleSubmit()
}

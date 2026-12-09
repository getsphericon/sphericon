import type { AnyFormApi } from '@tanstack/react-form'

// submitForm is a form's Save: its handleSubmit, with the server's last refusal (showFieldErrors)
// taken off the fields first. handleSubmit stops before sending at a field that holds an error,
// and a field with no validator of its own (the form's schema checks it) keeps a submit error until
// its own value changes, whichever route put it there (`onSubmitAsync`'s fields or setErrorMap
// alike). A list refused as a whole (`entries`) changes through its rows, which are fields of their
// own, so its Save would never be sent again (forms.test.tsx); a second Save of the same values
// would stop without a word too. Whether they are still refused is the server's to say again.
export async function submitForm(form: AnyFormApi) {
  for (const name of Object.keys(form.fieldInfo)) {
    if (form.getFieldMeta(name)?.errorMap.onSubmit !== undefined) {
      form.setFieldMeta(name, (meta) => ({
        ...meta,
        errorMap: { ...meta.errorMap, onSubmit: undefined },
      }))
    }
  }
  // Enter can submit a corrected value before its next blur. Refresh a stale
  // schema error before handleSubmit checks whether the form can submit.
  if (!form.state.isValid) {
    await form.validate('submit')
  }
  await form.handleSubmit()
}

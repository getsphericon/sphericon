import type { AnyFormApi } from '@tanstack/react-form'
import { useEffect } from 'react'
import type { RefObject } from 'react'

// The open panel's form as the editor's Save shows its errors: submitted, as TanStack Form submits
// (every field touched and checked, ADR 0205). The Save itself decides on every node's draft
// (nodeErrors.ts), the open one's among them.
export type StepValidator = RefObject<(() => void) | null>

// useValidator hands the editor the submit of the open panel's form, for as long as it is open. The
// form lives in the panel and the Save button in the editor's bar, so a ref joins the two.
export function useValidator(form: AnyFormApi, validatorRef: StepValidator) {
  useEffect(() => {
    validatorRef.current = () => {
      void form.handleSubmit()
    }
    return () => {
      validatorRef.current = null
    }
  }, [form, validatorRef])
}

// panelListeners are the listeners of a panel's form (TanStack Form's own): each change goes back
// to the flow as the form's values, the draft the canvas draws and a Save sends; and a node already
// checked (on blur or by a Save) opens as a submitted form, so each field shows its error at once.
export function panelListeners<TDraft>(onEdit: (draft: TDraft) => void, checked: boolean) {
  return {
    onMount: ({ formApi }: { formApi: AnyFormApi }) => {
      if (checked) {
        void formApi.handleSubmit()
      }
    },
    onChange: ({ formApi }: { formApi: { state: { values: TDraft } } }) => {
      onEdit(formApi.state.values)
    },
  }
}

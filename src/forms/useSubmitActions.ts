import type { AnyFormApi } from '@tanstack/react-form'
import { useRef } from 'react'

import { submitForm } from './submitForm.ts'

// A form with more than one write (a Broadcast's Save, its review and its Send, ADR 0228): each is
// a submit of the form that names its action in the submit's meta, `submit(form, { action })`, and
// a plain Save names none.
//
// A refusal reaches the fields only as the return of the form's async submit validator
// (`refusedBy`), and TanStack Form hands the validator no meta. So the action is held here as well,
// from the submit's start to its end, and the validator runs the write through `run`: the action's
// write if it names one (`handle` sets it, the component that owns the writes), else the form's
// own Save, `run`'s argument.
export function useSubmitActions<TMeta extends { action: string }>() {
  const meta = useRef<TMeta | undefined>(undefined)
  const writes = useRef<(meta: TMeta) => Promise<unknown>>(undefined)
  return {
    // Names what the component's writes are, on each render.
    handle: (write: (meta: TMeta) => Promise<unknown>) => {
      writes.current = write
    },
    run: async (save: () => Promise<unknown> | undefined) => {
      const action = meta.current
      await (action === undefined ? save() : writes.current?.(action))
    },
    submit: async (form: AnyFormApi, action: TMeta) => {
      if (form.state.isSubmitting) {
        return
      }
      meta.current = action
      await submitForm(form, action).finally(() => {
        meta.current = undefined
      })
    },
  }
}

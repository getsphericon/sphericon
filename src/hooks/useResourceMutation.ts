import { useMutation } from '@tanstack/react-query'
import type { UseMutationOptions } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { useApiErrorMessage } from './useApiErrorMessage.ts'
import { useNotify } from './useNotify.ts'

// Options layered on top of a generated mutation: the toasts every CRUD mutation of this app shows
// on success and on failure collapse into declarative fields. What a write changed is read again by
// the QueryClient (src/queryClient.ts), which invalidates every query, and so is what a refused one
// found stored (every query that holds data).
export interface ResourceMutationOptions<TData, TError, TVars, TCtx> {
  // The generated react-query mutation, e.g. siteTemplatesCreateMutation().
  mutation: UseMutationOptions<TData, TError, TVars, TCtx>
  // false for a mutation that changes nothing stored or ends the session: it invalidates nothing.
  invalidate?: false
  // Toast message shown on success, or the one the answer decides. Omit for no toast (the generic
  // "Success" title is supplied by the hook).
  successMessage?: string | ((data: TData) => string)
  // Title used for the error toast. The message is the API error detail, or a
  // generic fallback when the API gives none — never a copy of the title.
  errorTitle: string
  // Takes over a failure before the toast: true when it dealt with the error itself (no toast).
  handleError?: (error: TError) => boolean | Promise<boolean>
  // The form that sent the request: a refusal shows under the fields it names, and only what no
  // field shows is the toast (docs/standards/ui.md, Forms and validation). A TanStack form is
  // `{ showFieldErrors: (error) => showFieldErrors(form, error) }` (src/forms); a useSchemaForm form
  // is passed as it is, until the last one moves (ADR 0205).
  form?: { showFieldErrors: (error: unknown) => object | undefined }
  // Extra success work — navigation, form reset — run once the queries on screen have read the
  // change again (the QueryClient's invalidation is awaited first), so a navigation from here
  // finds the changed data. A refetch may also unmount the component that called `mutate` before
  // this runs: what must outlive it belongs to a hook of a component that stays mounted (the
  // Recovery codes of the security page).
  onDone?: (data: TData, variables: TVars) => void | Promise<void>
}

// useResourceMutation wraps a generated mutation with the app's standard
// success/error UX so call sites stay declarative. It keeps react-query's typing
// by inferring TData/TError/TVars from the passed mutation options.
export function useResourceMutation<TData, TError, TVars, TCtx>({
  mutation,
  invalidate,
  successMessage,
  errorTitle,
  handleError,
  form,
  onDone,
}: ResourceMutationOptions<TData, TError, TVars, TCtx>) {
  const { t } = useTranslation()
  const apiErrorMessage = useApiErrorMessage()
  const notify = useNotify()

  return useMutation({
    ...mutation,
    ...(invalidate === false && { meta: { ...mutation.meta, invalidates: false } }),
    onSuccess: async (data, variables) => {
      if (successMessage !== undefined) {
        notify({
          outcome: 'success',
          title: t(($) => $.notifications.successTitle),
          message: typeof successMessage === 'function' ? successMessage(data) : successMessage,
        })
      }
      await onDone?.(data, variables)
    },
    onError: async (error) => {
      if ((await handleError?.(error)) || (form && form.showFieldErrors(error) === undefined)) {
        return
      }
      // The API's detail says why, a refused Permission included (it names the Permission).
      notify({
        outcome: 'error',
        title: errorTitle,
        message: apiErrorMessage(
          error,
          t(($) => $.notifications.errorMessage),
        ),
      })
    },
  })
}

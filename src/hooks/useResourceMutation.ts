import { useMutation, useQueryClient } from '@tanstack/react-query'
import type { UseMutationOptions } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { isForbiddenError } from '../utils/apiErrors.ts'
import { useApiErrorMessage } from './useApiErrorMessage.ts'
import { useNotify } from './useNotify.ts'

// Options layered on top of a generated mutation: the toasts every CRUD mutation of this app shows
// on success and on failure collapse into declarative fields. What a success changed is read
// again by the QueryClient (src/queryClient.ts), which invalidates every query.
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
  // Message shown instead of the API detail when the API answers 403 (the action
  // is role-gated and the caller lacks the role) — localized, unlike the detail.
  forbiddenMessage?: string
  // A refused write still reads its data again: the queries a success refreshes are refreshed on a
  // failure too, before the toast, so the next attempt is made on what is stored (a switch made on
  // a revision the server no longer holds, ADR 0119).
  rereadOnError?: boolean
  // Takes over a failure before the toast: true when it dealt with the error itself (no toast).
  handleError?: (error: TError) => boolean | Promise<boolean>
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
  forbiddenMessage,
  rereadOnError = false,
  handleError,
  onDone,
}: ResourceMutationOptions<TData, TError, TVars, TCtx>) {
  const { t } = useTranslation()
  const queryClient = useQueryClient()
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
      if (rereadOnError) {
        await queryClient.invalidateQueries()
      }
      if (await handleError?.(error)) {
        return
      }
      notify({
        outcome: 'error',
        title: errorTitle,
        message:
          forbiddenMessage && isForbiddenError(error)
            ? forbiddenMessage
            : apiErrorMessage(
                error,
                t(($) => $.notifications.errorMessage),
              ),
      })
    },
  })
}

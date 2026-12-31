import type { UseMutationOptions } from '@tanstack/react-query'

// Orval calls this only for an imperative read. Preserve the caller's callbacks and other metadata.
export function readMutationOptions<TData, TError, TVariables, TContext>(
  options: UseMutationOptions<TData, TError, TVariables, TContext>,
): UseMutationOptions<TData, TError, TVariables, TContext> {
  return { ...options, meta: { ...options.meta, invalidates: false } }
}

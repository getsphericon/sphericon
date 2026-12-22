import { createContext, use } from 'react'

// How a dialog that is a child route hands what it made to the list under it: the list provides
// the context with what shows the result, and the dialog reads it with the hook. A dialog mounted
// without its list throws rather than losing the result.
export function createDialogResult<Result>() {
  const Context = createContext<((result: Result) => void) | null>(null)
  function useShowResult() {
    const show = use(Context)
    if (!show) {
      throw new Error('a dialog that hands on its result is mounted without its list')
    }
    return show
  }
  return [Context, useShowResult] as const
}

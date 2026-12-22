import { useNavigate } from '@tanstack/react-router'

import type { FileRouteTypes } from '../routeTree.gen.ts'

// Closes a dialog with an address of its own (ADR 0348): it goes to the path of the list under it,
// its search and page kept, past the form's leave guard, as closing a dialog drops what was typed
// without asking. A dialog closed by its own write passes `replace`, so Back does not return to the
// sent form. The page under the dialog stays where it was scrolled.
export function useCloseDialog(list: FileRouteTypes['to']) {
  const navigate = useNavigate()
  return ({ replace = false }: { replace?: boolean } = {}) =>
    void navigate({
      to: list,
      params: true,
      search: true,
      replace,
      ignoreBlocker: true,
      resetScroll: false,
    })
}

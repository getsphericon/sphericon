import { useMatch, useNavigate, useRouter } from '@tanstack/react-router'
import { omit } from 'es-toolkit'

import type { FileRouteTypes } from '#edition/routeTree.gen.ts'

// Closes a dialog with an address of its own (ADR 0348): it goes to the path of the list under it,
// its search and page kept, past the form's leave guard, as closing a dialog drops what was typed
// without asking. A dialog closed by its own write passes `replace`, so Back does not return to the
// sent form. `ownSearch` is the search params of the dialog itself, which the list's address does not
// keep. The page under the dialog stays where it was scrolled. With `returnFocus` the focus goes
// back to the list's link to the address closed (AppRoot), not to the page's heading. Once the person
// is at another address it does nothing: a write that succeeds after they left does not pull them back.
export function useCloseDialog(
  list: FileRouteTypes['to'],
  {
    ownSearch = [],
    returnFocus = false,
  }: { ownSearch?: string[] | undefined; returnFocus?: boolean } = {},
) {
  const navigate = useNavigate()
  const router = useRouter()
  // The dialog's own route, not the location: once the person leaves, the dialog is drawn again with the
  // new location before it is gone.
  const opened = useMatch({ strict: false, select: (match) => match.pathname })
  return ({ replace = false }: { replace?: boolean } = {}) => {
    if (router.state.location.pathname !== opened) {
      return
    }
    void navigate({
      to: list,
      params: true,
      search: (current: Record<string, unknown>) => omit(current, ownSearch),
      replace,
      ignoreBlocker: true,
      resetScroll: false,
      state: returnFocus
        ? { returnFocusTo: router.history.createHref(router.state.location.pathname) }
        : {},
    })
  }
}

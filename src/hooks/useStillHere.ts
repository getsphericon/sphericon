import { trimPathRight, useMatch, useRouter } from '@tanstack/react-router'

// An address opened with a slash at its end or in another case is the same page to the router, which
// leaves the location as it was typed.
const sameAddress = (path: string) => trimPathRight(path).toLowerCase()

// Tells whether the person is still at the page or the dialog that calls it, or at an address under it.
// What a write does next (close, open what it created, go to the list of what it deleted) asks it first:
// a write that succeeds after they left does not pull them back. It answers also once its component is
// gone, as a menu's item is after its click, or a page whose record was just deleted. A record whose tabs
// are routes of their own passes its `address`. A page of one record is keyed by its id: moved to another
// record, it would answer for that one.
export function useStillHere(address?: string) {
  const router = useRouter()
  // The caller's own route, not the location: once the person leaves, the page is drawn again with the
  // new location before it is gone.
  const route = useMatch({ strict: false, select: (match) => match.pathname })
  const own = sameAddress(address ?? route)
  return () => {
    const current = sameAddress(router.state.location.pathname)
    return current === own || current.startsWith(`${own}/`)
  }
}

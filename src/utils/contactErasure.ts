import type { SiteContactErasure } from '../generated/site-orval/models.ts'

// erasureActive reports whether the erasure still has Contacts to go through.
export function erasureActive(erasure: SiteContactErasure | undefined) {
  return erasure?.progressState === 'running' || erasure?.progressState === 'stopping'
}

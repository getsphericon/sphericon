import { useQuery } from '@tanstack/react-query'

import { getSiteInstanceGetReleaseQueryOptions } from '../generated/site-orval/site-instance/site-instance.ts'

// useInstanceRelease is the version the Instance runs and the newer release there is, for the help
// menu and the release banner. The server refuses it to a User who holds release:read in no live
// Workspace (most of them), so there is no data for them, and asking again would change nothing.
export function useInstanceRelease() {
  return useQuery({ ...getSiteInstanceGetReleaseQueryOptions(), retry: false }).data
}

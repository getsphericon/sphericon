import { defineConfig } from 'orval'

import { browserClient } from './orval-browser.ts'
import packages from './orval-packages.ts'

const infinite = { query: { useInfinite: true } }
// The job list is read by cursor, and CursorTable pages it: suspense infinite options, read from the empty cursor.
const cursorTable = {
  query: { useSuspenseInfiniteQuery: true },
}
const surface = (name: 'site' | 'staff', baseUrl: string) => ({
  name,
  spec: `./openapi/${name}.openapi.json`,
  directory: `./src/generated/${name}-orval`,
  baseUrl,
})

export default defineConfig({
  ...packages,
  ...browserClient(surface('site', '/ui'), {
    // A check stores the Provider's latest answers. Screens share it and control when it runs.
    SiteConnections_check: { query: { useQuery: true, useSuspenseQuery: true } },
    SiteAutomationEnrollmentTargets_list: infinite,
    SiteSegments_list: infinite,
    SiteSendingDomains_list: infinite,
  }),
  ...browserClient(surface('staff', '/ui-staff'), {
    StaffJobs_list: cursorTable,
  }),
})

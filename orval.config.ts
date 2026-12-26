import { defineConfig } from 'orval'

import { browserClient } from './orval-browser.ts'
import packages from './orval-packages.ts'

const readPost = { query: { useQuery: true, useMutation: false, useSuspenseQuery: true } }
const infinite = (parameter: string) => ({
  query: { useQuery: true, useInfinite: true, useInfiniteQueryParam: parameter },
})
// The job list is read by cursor, and CursorTable pages it: suspense infinite options, read from the empty cursor.
const cursorTable = {
  query: { useSuspenseInfiniteQuery: true, useInfiniteQueryParam: 'cursor' },
}
const download = { fetch: { includeHttpResponseReturnType: true } }
const surface = (name: 'site' | 'staff', baseUrl: string) => ({
  name,
  spec: `./openapi/${name}.openapi.json`,
  directory: `./src/generated/${name}-orval`,
  baseUrl,
})

export default defineConfig({
  ...packages,
  ...browserClient(surface('site', '/ui'), {
    SiteSegments_preview: readPost,
    SiteSendingWindowForecasts_create: readPost,
    SitePrivacyLookups_create: readPost,
    SiteAutomations_createUnknownPathCheck: readPost,
    SiteConnections_check: readPost,
    SiteAutomationEnrollmentTargets_list: infinite('page'),
    SiteSegments_list: infinite('page'),
    SiteSendingDomains_list: infinite('page'),
    SiteContactDataExports_create: download,
    SitePrivacyDataExports_create: download,
  }),
  ...browserClient(surface('staff', '/ui-staff'), {
    StaffActivation_lookupCreate: {
      query: { useQuery: true, useMutation: false, useSuspenseQuery: true },
    },
    StaffJobs_list: cursorTable,
  }),
  ...browserClient(
    {
      name: 'staffee',
      spec: './ee/openapi/staffee.openapi.json',
      directory: './ee/console/generated/staffee-orval',
      baseUrl: '/ui-staff',
    },
    {},
  ),
})

import { defineConfig, defineTransformer } from 'orval'
import type { OverrideOutput } from 'orval'
import { z } from 'zod'

import packages from './orval-packages.ts'

// Orval otherwise treats the OpenAPI 3.2 CSV upload as text and Zod's default
// email rule excludes internationalized domains accepted by the server (ADR 0244).
const browserInput = defineTransformer((document) => {
  const upload = document.paths?.['/workspaces/{workspaceId}/contact-imports']?.post?.requestBody
  if (upload && 'content' in upload) {
    const csv = upload.content['text/csv']
    if (csv) {
      csv.schema = { type: 'string', format: 'binary' }
    }
  }
  const logo =
    document.paths?.['/workspaces/{workspaceId}/provider-catalog/logos/{hash}']?.get?.responses?.[
      '200'
    ]
  if (logo && 'content' in logo && logo.content['image/png']) {
    logo.content['image/png'].schema = { type: 'string', format: 'binary' }
  }
  const email = document.components?.schemas?.EmailAddress
  if (email && typeof email === 'object' && 'format' in email) {
    delete email.format
    Object.assign(email, { pattern: z.regexes.unicodeEmail.source })
  }
  return document
})

// Recursive Zod members are lazy or typed as ZodType. Neither exposes a
// discriminator to Zod. A regular union still checks each member's literal tag.
const formsInput = defineTransformer(async (document) => {
  for (const [name, schema] of Object.entries(document.components?.schemas ?? {})) {
    if (
      /(?:ConditionNode|FilterNode|PathStep|AutomationStep)(?:Input)?$/u.test(name) &&
      typeof schema === 'object' &&
      'discriminator' in schema
    ) {
      delete schema.discriminator
    }
  }
  return browserInput(document)
})

const readPost = { query: { useQuery: true, useMutation: false, useSuspenseQuery: true } }
const infinite = (parameter: string) => ({
  query: { useQuery: true, useInfinite: true, useInfiniteQueryParam: parameter },
})
// A list CursorTable pages: suspense infinite options, read from the empty cursor.
const cursorTable = {
  query: { useSuspenseInfiniteQuery: true, useInfiniteQueryParam: 'cursor' },
}
const download = { fetch: { includeHttpResponseReturnType: true } }
const project = { tsconfig: './tsconfig.json', packageJson: './package.json' }

type ConsoleSurface = 'site' | 'staff' | 'staffee'

function browserClient(
  name: ConsoleSurface,
  operations: NonNullable<OverrideOutput['operations']>,
) {
  const baseUrl = name === 'site' ? '/site' : '/staff'
  const input = {
    target: `./openapi/${name}.openapi.json`,
    override: { transformer: browserInput },
  }
  const directory = `./src/generated/${name}-orval`
  return {
    [name]: {
      input,
      output: {
        ...project,
        mode: 'tags-split' as const,
        client: 'react-query' as const,
        httpClient: 'fetch' as const,
        baseUrl,
        target: `${directory}/client.ts`,
        schemas: { path: `${directory}/models.ts`, mode: 'single' as const },
        override: {
          operations,
          query: { useSuspenseQuery: true },
          mock: { exactOptional: true, format: { binary: () => new Blob() } },
          fetch: { forceSuccessResponse: true, includeHttpResponseReturnType: false },
        },
        mock: { generators: [{ type: 'msw' as const, baseUrl: `*${baseUrl}` }] },
      },
    },
    [`${name}Forms`]: {
      input: { ...input, override: { transformer: formsInput } },
      output: {
        ...project,
        client: 'zod' as const,
        target: `${directory}/forms.ts`,
        override: {
          zod: {
            generateReusableSchemas: true,
            generateDiscriminatedUnion: true,
            exactOptional: true,
          },
        },
      },
    },
  }
}

export default defineConfig({
  ...packages,
  ...browserClient('site', {
    SiteSendingWindowForecasts_create: readPost,
    SitePrivacyLookups_create: readPost,
    SiteAutomations_createUnknownPathCheck: readPost,
    SiteConnections_check: readPost,
    SiteAutomationEnrollmentTargets_list: infinite('page'),
    SiteSegments_list: infinite('page'),
    SiteSendingDomains_list: infinite('page'),
    SiteSegmentContacts_list: cursorTable,
    SiteAudit_list: cursorTable,
    SiteConnections_listStoreOrderEvents: cursorTable,
    SiteContactDataExports_create: download,
    SitePrivacyDataExports_create: download,
  }),
  ...browserClient('staff', {
    StaffActivation_lookupCreate: {
      query: { useQuery: true, useMutation: false, useSuspenseQuery: true },
    },
    StaffJobs_list: cursorTable,
    StaffInstance_listAuditEntries: cursorTable,
  }),
  ...browserClient('staffee', {
    StaffWorkspaceAudit_list: cursorTable,
  }),
})

import { defineConfig, defineTransformer } from 'orval'
import { z } from 'zod'

// Orval otherwise treats the OpenAPI 3.2 CSV upload as text and Zod's default
// email rule excludes internationalized domains accepted by the server (ADR 0244).
const siteInput = defineTransformer((document) => {
  const upload = document.paths?.['/workspaces/{workspaceId}/contact-imports']?.post?.requestBody
  if (upload && 'content' in upload) {
    const csv = upload.content['text/csv']
    if (csv) {
      csv.schema = { type: 'string', format: 'binary' }
    }
  }
  const email = document.components?.schemas?.EmailAddress
  if (email && typeof email === 'object' && 'format' in email) {
    delete email.format
    Object.assign(email, { pattern: z.regexes.unicodeEmail.source })
  }
  return document
})
const input = {
  target: './openapi/site.openapi.json',
  override: { transformer: siteInput },
}
const readPost = { query: { useQuery: true, useMutation: true } }
const infinite = (parameter: string) => ({
  query: { useQuery: true, useInfinite: true, useInfiniteQueryParam: parameter },
})
const download = { fetch: { includeHttpResponseReturnType: true } }
const project = { tsconfig: './tsconfig.json', packageJson: './package.json' }

export default defineConfig({
  site: {
    input,
    output: {
      ...project,
      mode: 'tags-split',
      client: 'react-query',
      httpClient: 'fetch',
      baseUrl: '/site',
      target: './src/generated/site-orval/client.ts',
      schemas: { path: './src/generated/site-orval/models.ts', mode: 'single' },
      override: {
        mock: { exactOptional: true },
        operations: {
          SiteSendingWindowForecasts_create: readPost,
          SiteAutomations_checkUnknownPath: readPost,
          SiteConnections_check: readPost,
          SiteAutomationEnrollmentTargets_list: infinite('page'),
          SiteSegments_list: infinite('page'),
          SiteSendingDomains_list: infinite('page'),
          SiteSegmentContacts_list: infinite('cursor'),
          SiteAudit_list: infinite('cursor'),
          SiteConnections_listStoreOrderEvents: infinite('before'),
          SiteContactDataExports_create: download,
          SitePrivacyDataExports_create: download,
          SiteConnections_logo: { mock: { data: () => new Blob() } },
        },
        fetch: { forceSuccessResponse: true, includeHttpResponseReturnType: false },
      },
      mock: { generators: [{ type: 'msw', baseUrl: '*/site' }] },
    },
  },
  forms: {
    input,
    output: {
      ...project,
      client: 'zod',
      target: './src/generated/site-orval/forms.ts',
      override: { zod: { generateReusableSchemas: true, exactOptional: true } },
    },
  },
})

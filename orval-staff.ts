import { defineConfig, defineTransformer } from 'orval'
import type { OverrideOutput } from 'orval'
import { z } from 'zod'

const project = { tsconfig: './tsconfig.json', packageJson: './package.json' }

const surface = (name: 'staff' | 'staffee', operations: OverrideOutput['operations'] = {}) => ({
  input: { target: `./openapi/${name}.openapi.json` },
  output: {
    ...project,
    mode: 'tags-split' as const,
    client: 'react-query' as const,
    httpClient: 'fetch' as const,
    baseUrl: '/staff',
    target: `./src/generated/${name}-orval/client.ts`,
    schemas: { path: `./src/generated/${name}-orval/models.ts`, mode: 'single' as const },
    override: {
      operations,
      mock: { exactOptional: true },
      fetch: { forceSuccessResponse: true, includeHttpResponseReturnType: false },
    },
    mock: { generators: [{ type: 'msw' as const, baseUrl: '*/staff' }] },
  },
})

// Zod's default email rule excludes internationalized domains accepted by the server (ADR 0244).
const formInput = defineTransformer((document) => {
  const email = document.components?.schemas?.EmailAddress
  if (email && typeof email === 'object' && 'format' in email) {
    delete email.format
    Object.assign(email, { pattern: z.regexes.unicodeEmail.source })
  }
  return document
})

const forms = (name: 'staff' | 'staffee') => ({
  input: { target: `./openapi/${name}.openapi.json`, override: { transformer: formInput } },
  output: {
    ...project,
    client: 'zod' as const,
    target: `./src/generated/${name}-orval/forms.ts`,
    override: { zod: { generateReusableSchemas: true, exactOptional: true } },
  },
})

export default defineConfig({
  staff: surface('staff', {
    StaffActivation_lookupCreate: { query: { useQuery: true, useMutation: false } },
    StaffJobs_list: { query: { useInfinite: true, useInfiniteQueryParam: 'cursor' } },
    StaffInstance_listAuditEntries: {
      query: { useInfinite: true, useInfiniteQueryParam: 'cursor' },
    },
  }),
  staffForms: forms('staff'),
  staffee: surface('staffee', {
    StaffWorkspaceAudit_list: { query: { useInfinite: true, useInfiniteQueryParam: 'cursor' } },
  }),
  staffeeForms: forms('staffee'),
})

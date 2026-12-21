import { defineConfig } from 'orval'

import { orvalSiteTags } from './orval-tags.ts'

const input = {
  target: './openapi/site.openapi.json',
  filters: { tags: orvalSiteTags },
}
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

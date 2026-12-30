import { defineTransformer } from 'orval'
import type { OverrideOutput } from 'orval'
import { z } from 'zod'

// Orval otherwise treats the OpenAPI 3.2 CSV upload as text and Zod's default
// email rule excludes internationalized domains accepted by the server (ADR 0244).
const browserInput = defineTransformer((document) => {
  for (const path of [
    '/workspaces/{workspaceId}/contact-imports',
    '/workspaces/{workspaceId}/ad-spend/preview-file',
    '/workspaces/{workspaceId}/ad-spend/load-file',
  ]) {
    const upload = document.paths?.[path]?.post?.requestBody
    if (upload && 'content' in upload) {
      const csv = upload.content['text/csv']
      if (csv) {
        csv.schema = { type: 'string', format: 'binary' }
      }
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

// The versions the clients are generated for are this directory's, wherever orval runs.
const project = {
  tsconfig: `${import.meta.dirname}/tsconfig.json`,
  packageJson: `${import.meta.dirname}/package.json`,
}

// A contract the browser calls: its name, its OpenAPI document, the directory its client is generated
// into and the prefix it is served under.
interface BrowserSurface {
  name: string
  spec: string
  directory: string
  baseUrl: string
}

/** The two generated clients of a browser surface, the core's or an Edition's: the queries and the form schemas. */
export function browserClient(
  { name, spec, directory, baseUrl }: BrowserSurface,
  operations: NonNullable<OverrideOutput['operations']>,
) {
  const input = { target: spec, override: { transformer: browserInput } }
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

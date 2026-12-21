import type { Options } from 'orval'

const analytics = {
  tsconfig: './packages/analytics/tsconfig.json',
  packageJson: './packages/analytics/package.json',
}

const packages: Record<string, Options> = {
  external: {
    input: './openapi/external.openapi.json',
    output: {
      tsconfig: './packages/node/tsconfig.json',
      packageJson: './packages/node/package.json',
      client: 'fetch',
      target: './packages/node/src/generated/external/client.ts',
      schemas: { path: './packages/node/src/generated/external/models.ts', mode: 'single' },
      headers: true,
      urlEncodeParameters: true,
      baseUrl: {
        runtime: 'externalConfig.baseUrl',
        imports: [{ name: 'externalConfig', importPath: '../../transport.ts' }],
      },
      override: {
        requestOptions: {
          headers: {
            Authorization: 'Bearer ${externalConfig.token}',
            'Sphericon-Version': '${externalConfig.version}',
          },
        },
        // The SDK exposes HTTP refusals with their status, body, and retry/version headers.
        fetch: { forceSuccessResponse: false },
      },
    },
  },
  collect: {
    input: './openapi/collect.openapi.json',
    output: {
      ...analytics,
      client: 'fetch',
      target: './packages/analytics/src/generated/collect/client.ts',
      schemas: { path: './packages/analytics/src/generated/collect/models.ts', mode: 'single' },
      baseUrl: '/collect',
      override: { fetch: { httpClientInjection: 'factory', forceSuccessResponse: true } },
    },
  },
  publicForms: {
    input: './openapi/forms.openapi.json',
    output: {
      ...analytics,
      client: 'fetch',
      target: './packages/analytics/src/generated/forms/client.ts',
      schemas: { path: './packages/analytics/src/generated/forms/models.ts', mode: 'single' },
      baseUrl: '/forms',
      override: { fetch: { httpClientInjection: 'factory' } },
    },
  },
  emailEditor: {
    input: {
      target: './openapi/site.openapi.json',
      override: {
        transformer: (spec) => ({
          openapi: spec.openapi,
          info: spec.info,
          paths: {},
          components: {
            schemas: Object.fromEntries(
              Object.entries(spec.components?.schemas ?? {}).filter(([name]) =>
                ['EmailBlock', 'MessageStyle', 'FontFamily', 'HexColor'].includes(name),
              ),
            ),
          },
        }),
      },
    },
    output: {
      tsconfig: './tsconfig.json',
      packageJson: './package.json',
      schemas: { path: './libs/email-editor/editor/src/generated/models.ts', mode: 'single' },
    },
  },
}

export default packages

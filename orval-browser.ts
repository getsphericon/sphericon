import { faker } from '@faker-js/faker'
import { defineTransformer } from 'orval'
import type { GeneratorVerbOptions, OverrideOutput, QueryHookPredicate } from 'orval'
import { z } from 'zod'

// Orval otherwise treats the OpenAPI 3.2 CSV upload as text and Zod's default
// email rule excludes internationalized domains accepted by the server (ADR 0244).
const browserInput = defineTransformer((document) => {
  for (const path of Object.values(document.paths ?? {})) {
    const upload = path.post?.requestBody
    if (upload && 'content' in upload && upload.content['text/csv']) {
      upload.content['text/csv'].schema = { type: 'string', format: 'binary' }
    }
    const image = path.get?.responses?.['200']
    if (image && 'content' in image && image.content['image/png']) {
      image.content['image/png'].schema = { type: 'string', format: 'binary' }
    }
  }
  const email = document.components?.schemas?.EmailAddress
  if (email && typeof email === 'object' && 'format' in email) {
    delete email.format
    Object.assign(email, { pattern: z.regexes.unicodeEmail.source })
  }
  return document
})

// The values of the contract's scalars that a random string does not stand for: a time zone, a locale,
// and those with a pattern. Orval fills a pattern through
// `faker.helpers.fromRegExp`, which writes anchors and groups out as text, so the mock would break the
// contract it was made from. Orval picks a mock by format, so each scalar gets its own name as one.
const scalarMocks = {
  CountryCode: () => faker.location.countryCode(),
  CurrencyCode: () => faker.finance.currencyCode(),
  EmailAddress: () => faker.internet.email(),
  EntityId: () => faker.string.numeric({ length: 12, allowLeadingZeros: false }),
  EventSourceInputLabel: () => faker.lorem.word(),
  FontFamily: () => faker.lorem.word(),
  HexColor: () => faker.color.rgb(),
  ImageUrl: () => faker.internet.url({ protocol: 'https' }),
  LocalDateTime: () => faker.date.past().toISOString().slice(0, 16),
  LocalTime: () => faker.date.past().toISOString().slice(11, 16),
  LocaleTag: () => faker.location.language().alpha2,
  MoneyAmount: () => faker.finance.amount(),
  RegionalFormat: () => faker.helpers.arrayElement(['en-US', 'en-GB', 'es-ES']),
  SigningSecret: () => `whsec_${faker.string.alphanumeric(32)}`,
  SignupItemKey: () => faker.string.alpha({ length: 12, casing: 'lower' }),
  SiteExcludedTopicId: () => faker.string.numeric({ length: 12, allowLeadingZeros: false }),
  SiteHoldActionUrl: () => faker.internet.url({ protocol: 'https' }),
  StepName: () => faker.string.alpha({ length: 12, casing: 'lower' }),
  TimeZoneName: () => faker.location.timeZone(),
}

// The same for a pattern written on a field, which has no name of its own.
const patternMocks = new Map([
  [String.raw`^\d+(\.\d+)?$`, 'MoneyAmount'],
  ['^[a-z0-9_]+$', 'StepName'],
])

// A record is a kept one with nothing wrong with it unless its test says otherwise: a random hold or
// refusal would put a warning on a page whose test is about something else. An empty list says so too.
const none = () => null
const no = () => false
const url = () => faker.internet.url({ protocol: 'https' })
const quietProperties = {
  archivedAt: none,
  cancelRequestedAt: none,
  connectionHold: none,
  discardedAt: none,
  hold: none,
  holdReason: none,
  optedOutBy: none,
  quotaUnavailableSince: none,
  refusedAt: none,
  secondFactorGraceEndsAt: none,
  secondFactorRequirementGraceEndsAt: none,
  senderHold: none,
  settingsFault: none,
  settingsStoppedAt: none,
  suppression: none,
  suspendedAt: none,
  suspensionReason: none,
  templateHold: none,
  verificationLostAt: none,
  needsAttention: no,
  quotaNotReported: no,
  sandbox: no,
  secondFactorWithheld: no,
  signupSurveyDue: no,
  totalItems: () => 0,
  // Plain strings in the contract, which a page parses as addresses.
  apiUrl: url,
  formUrl: url,
  hookUrl: url,
  mcpUrl: url,
  trackerUrl: url,
}

const clientInput = defineTransformer(async (document) => {
  const browser = await browserInput(document)
  for (const [name, schema] of Object.entries(browser.components?.schemas ?? {})) {
    if (typeof schema !== 'object') {
      continue
    }
    if (name in scalarMocks) {
      Object.assign(schema, { format: name })
    }
    for (const property of Object.values('properties' in schema ? (schema.properties ?? {}) : {})) {
      const format =
        typeof property === 'object' &&
        'pattern' in property &&
        patternMocks.get(property.pattern ?? '')
      if (format) {
        Object.assign(property, { format })
      }
    }
  }
  return browser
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

// Only reads that screens observe as data belong in the query cache. A click can
// still run a read as a mutation (a render, a file preview or a dry run).
const observedReads = new Set([
  'SiteSegments_preview',
  'SiteSendingWindowForecasts_create',
  'SitePrivacyLookups_create',
  'SiteAutomations_createUnknownPathCheck',
  'StaffActivation_lookupCreate',
])
const isQuery: QueryHookPredicate = (operation, verb) =>
  verb === 'get' ||
  (operation['x-effect'] === 'read' && observedReads.has(operation.operationId ?? ''))

function browserOperation(operation: GeneratorVerbOptions) {
  const { originalOperation, override, verb } = operation
  if (verb !== 'post') {
    return operation
  }
  // POST queries share an in-flight request. Neither that nor a read effect authorizes retry.
  const query = { ...override.query, options: { ...override.query.options, retry: false } }
  if (originalOperation['x-effect'] === 'read' && !isQuery(originalOperation, verb)) {
    query.mutationOptions = {
      path: `${import.meta.dirname}/src/readMutationOptions.ts`,
      name: 'readMutationOptions',
      useHooks: false,
      default: false,
    }
  }
  // A JSON attachment needs its filename. The browser handles the streamed CSV links itself.
  const success = originalOperation.responses?.['200']
  const attachment =
    success &&
    'content' in success &&
    success.content['application/json'] &&
    Object.keys(success.headers ?? {}).some(
      (header) => header.toLowerCase() === 'content-disposition',
    )
  const fetch = attachment
    ? { ...override.fetch, includeHttpResponseReturnType: true }
    : override.fetch
  return { ...operation, override: { ...override, query, fetch } }
}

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
  const input = { target: spec, override: { transformer: clientInput } }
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
          transformer: browserOperation,
          // Orval picks the parameter the operation declares (ADR 0342).
          query: { isQuery, useSuspenseQuery: true, useInfiniteQueryParam: ['page', 'cursor'] },
          mock: {
            exactOptional: true,
            format: { binary: () => new Blob(), ...scalarMocks },
            // A list is empty unless the contract needs an item or its test names them: a condition
            // holds conditions, so a random length never ends.
            arrayMin: 0,
            arrayMax: 0,
            properties: quietProperties,
          },
          fetch: { forceSuccessResponse: true, includeHttpResponseReturnType: false },
        },
        mock: {
          generators: [
            { type: 'msw' as const, baseUrl: `*${baseUrl}` },
            // A factory for each schema of the contract: a test names the fields it is about.
            {
              type: 'faker' as const,
              schemas: true,
              operationResponses: false,
              schemasPath: `${directory}/factories`,
            },
          ],
        },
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

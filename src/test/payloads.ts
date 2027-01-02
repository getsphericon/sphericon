import { cloneDeepWith, omit } from 'es-toolkit'

import { automationStartSelection } from '../components/matcher/eventSelection.ts'
import {
  getAutomationPeriodResultsMock,
  getAutomationReportMock,
  getAutomationVersionMock,
  getBrandKitResourceMock,
  getBroadcastFiguresMock,
  getChannelConsentMock,
  getConnectionStandingMock,
  getContactConsentMock,
  getContactExportContactMock,
  getContactExportDocumentMock,
  getContactImportCountsMock,
  getContactImportMappingMock,
  getCustomFieldConditionTestsMock,
  getSendingDomainResourceMock,
  getSiteApiTokenResourceMock,
  getSiteAttentionItemMock,
  getSiteAutomationResourceMock,
  getSiteBroadcastSummaryMock,
  getSiteContactHoldingsMock,
  getSiteContactImportMock,
  getSiteEmailBroadcastFiguresMock,
  getSiteEmailBroadcastResourceMock,
  getSiteEmailBroadcastVariantMock,
  getSiteEmailTemplateResourceMock,
  getSiteEventActionsResultMock,
  getSiteEventResourceMock,
  getSiteIntegrationResourceMock,
  getSiteProviderCatalogEntryMock,
  getSiteRuleActionMock,
  getSiteRuleResourceMock,
  getSiteSecondFactorStatusMock,
  getSiteSmsBroadcastFiguresMock,
  getSiteSmsBroadcastResourceMock,
  getSiteSmsBroadcastVariantMock,
  getSiteTelegramBroadcastFiguresMock,
  getSiteTelegramBroadcastResourceMock,
  getSiteTelegramBroadcastVariantMock,
  getSiteUserResourceMock,
  getSiteWhatsAppBroadcastFiguresMock,
  getSiteWhatsAppBroadcastResourceMock,
  getSiteWhatsAppBroadcastVariantMock,
  getSiteWorkspaceResourceMock,
  getStandingOptOutMock,
} from '../generated/site-orval/factories/index.faker.ts'
import { ProviderSetupStep } from '../generated/site-orval/models.ts'
import type {
  Author,
  SendingDomainResource,
  SiteEmailBroadcastResource,
  SiteSplitTestDefaults,
  SiteSmsBroadcastResource,
  SiteTelegramBroadcastResource,
  SiteWhatsAppBroadcastResource,
  IntegrationChannel,
  AutomationStep,
  AutomationTrigger,
  AutomationVersion,
  ChannelConsent,
  ConnectionResource,
  ConnectionStanding,
  SiteApiTokenResource,
  ContactConsent,
  SiteAutomationDraftReview,
  AutomationPeriodResults,
  ContactImportCounts,
  ContactImportMapping,
  AutomationReport,
  AutomationResults,
  BrandKitResource,
  EmailBlock,
  MessageStyle,
  SiteEmailTemplateResource,
  SiteProviderCatalogEntry,
  RevenuePerRecipient,
  RuleCondition,
  SegmentCondition,
  SiteContactImport,
  SiteContactHoldings,
  SiteContactListItem,
  SendingSource,
  StandingOptOut,
  ContactExportDocument,
  SiteContactResource,
  SiteEventActionsResult,
  SiteIntegrationResource,
  SiteAttentionItem,
  SiteAttentionSubject,
  SiteAutomationResource,
  SiteBroadcastSummary,
  SiteRuleAction,
  SiteRuleResource,
  SiteWorkspaceResource,
  SiteSecondFactorStatus,
  SiteUserResource,
  SiteEventResource,
} from '../generated/site-orval/models.ts'
import { StaffPermission } from '../generated/staff-orval/models.ts'
import type { StaffLicense, StaffMeResource } from '../generated/staff-orval/models.ts'

// Typed building blocks for the contract-typed `{ body }` responses of the generated MSW handlers.

// A JSON Schema of an adapter's secret, as its manifest carries it: required text properties.
function secretSchema(properties: Record<string, { title: string; writeOnly?: boolean }>) {
  return JSON.stringify({
    $schema: 'https://json-schema.org/draft/2020-12/schema',
    type: 'object',
    required: Object.keys(properties),
    properties: Object.fromEntries(
      Object.entries(properties).map(([name, keywords]) => [name, { type: 'string', ...keywords }]),
    ),
  })
}

// The Inbound adapters a manifest lists, as an Integration reads them (ADR 0319).
const SNS_ADAPTER = {
  name: 'sns',
  signingScheme: 'sns-signature',
  secretSchema: secretSchema({ topic: { title: 'SNS topic ARN' } }),
}
const POSTMARK_ADAPTER = {
  name: 'postmark',
  signingScheme: 'basic-auth',
  secretSchema: secretSchema({
    user: { title: 'Webhook username' },
    password: { title: 'Webhook password', writeOnly: true },
  }),
}
const MAILGUN_ADAPTER = {
  name: 'mailgun',
  signingScheme: 'hmac-sha256',
  secretSchema: secretSchema({ signingKey: { title: 'Webhook signing key', writeOnly: true } }),
}

export function contactConsent(
  channels: ChannelConsent[],
  names: Partial<ContactConsent> = {},
): ContactConsent {
  return getContactConsentMock({ channels, emailVerifiedThrough: null, ...names })
}

// A Contact's consent read with no Channel: a Contact without any Destination.
export const NO_CONSENT = contactConsent([])

// One Channel of a Contact's consent read: a reachable email address with nothing recorded and no
// Consent history, unless the fields given say otherwise.
export function channelConsent(fields: Partial<ChannelConsent>): ChannelConsent {
  return getChannelConsentMock({
    channel: 'email',
    destination: 'ada@example.com',
    state: 'may_receive',
    confirmation: null,
    ...fields,
  })
}

export const openFigure = (value: number) => ({ value, confidence: 'low' as const })

// atZero is a record of which nothing is counted yet: every number of it is 0.
function atZero<T>(record: T): T {
  return cloneDeepWith(record, (value) => (typeof value === 'number' ? 0 : undefined))
}

export const TIMESTAMPS = { createdAt: '2026-01-01T00:00:00Z', updatedAt: '2026-01-01T00:00:00Z' }

// The properties of a Contact that may have no value, as /ui returns them (ADR 0203): a text is
// '', the rest null. A contact payload spreads it first and states the ones the test is about.
export const NO_CONTACT_FIELDS = {
  subjectId: null,
  email: '',
  emailVerification: null,
  phone: '',
  firstName: '',
  lastName: '',
  timeZone: null,
  country: null,
  locale: '',
  birthday: null,
  city: '',
  avatar: '',
  customFields: null,
  firstSource: null,
  lastSource: null,
} satisfies Partial<SiteContactResource>

// The Channel states of a Contact in the list that has no Destination on any Channel (ADR 0213).
export const NO_CHANNEL_STATES = {
  emailState: 'none',
  smsState: 'none',
  telegramState: 'none',
  whatsappState: 'none',
} satisfies Partial<SiteContactListItem>

// page wraps items in the paginated list envelope every list endpoint returns.
export function page<T>(items: T[], totalItems = items.length, number = 1) {
  return { items, page: number, pageSize: 25, totalItems, totalPages: Math.ceil(totalItems / 25) }
}

// The empty Condition a Segment or a Rule version holds when it tests nothing: it matches every
// Contact.
export const EMPTY_CONDITION = {
  kind: 'group',
  combinator: 'and',
  entries: [],
} satisfies SegmentCondition & RuleCondition

type RuleVersions = Omit<
  Partial<SiteRuleResource>,
  'triggerEvents' | 'condition' | 'actions' | 'publicationDecision'
>

// A Rule as /ui reads it (ADR 0206): its Trigger events, Condition and Actions are those an edit
// starts from, its draft's, else its live version's. A payload gives the versions; this fills them.
// When it last fired is read on the list only: null unless the payload gives it.
export function ruleRead(fields: RuleVersions): SiteRuleResource {
  const rule = getSiteRuleResourceMock({
    activityState: 'inactive',
    activatedAt: null,
    lastFiredAt: null,
    live: null,
    draft: null,
    ...fields,
  })
  const edited = rule.draft ?? rule.live
  return {
    ...rule,
    publicationDecision: ruleDecision(rule),
    triggerEvents: edited?.triggerEvents ?? [],
    condition: edited?.condition ?? EMPTY_CONDITION,
    actions: edited?.actions ?? [],
  }
}

function ruleDecision(rule: RuleVersions): SiteRuleResource['publicationDecision'] {
  if (rule.discardedAt) {
    return 'discarded'
  }
  if (rule.draft) {
    return 'publish'
  }
  if (rule.activityState === 'inactive' && rule.live) {
    return 'resume'
  }
  return 'nothingToPublish'
}

// A Rule's Action as /ui reads it (ADR 0206): the fields of every kind, blank but for the ones
// given. Its URL, header values and secret always read blank.
export function ruleAction(
  action: Pick<SiteRuleAction, 'type'> & Partial<SiteRuleAction>,
): SiteRuleAction {
  return {
    ...omit(getSiteRuleActionMock(), ['literal']),
    tag: '',
    automationId: null,
    text: '',
    field: '',
    valueKind: 'literal',
    propertyKey: '',
    optOutChannel: 'email',
    optOutSourceKind: 'everything',
    optOutAutomationId: null,
    optOutTopicId: null,
    id: '',
    url: '',
    body: '',
    secret: '',
    clearSecret: false,
    hasSecret: false,
    ...action,
  }
}

// The event actions a Workspace has seen, as the pickers read them: none of them a message's
// System event, unless the test says otherwise.
export function eventActions(
  actions: string[] = [],
  extra: Partial<SiteEventActionsResult> = {},
): SiteEventActionsResult {
  return getSiteEventActionsResultMock({ actions, ...extra })
}

// What a Custom field's Condition tests are to a page that does not offer them.
export const NO_CONDITION_TESTS = getCustomFieldConditionTestsMock({ withinLast: false })

// A brand color from its hex digits. A Brand kit's colors are data of the Workspace, not the
// app's own palette, so a test builds them here rather than writing color literals.
export const hex = (digits: string) => `#${digits}`

// The default footer a Workspace that has set none has (ADR 0255): the unsubscribe sentence with its
// link, then the Postal address, as paragraphs of Email blocks.
export const DEFAULT_FOOTER: EmailBlock[] = [
  {
    id: 'footer-1',
    type: 'paragraph',
    props: {},
    content: [
      { type: 'text', text: 'If you no longer wish to receive these emails, ', styles: {} },
      {
        type: 'link',
        href: '{{ unsubscribe_url }}',
        content: [{ type: 'text', text: 'unsubscribe', styles: {} }],
      },
      { type: 'text', text: '.', styles: {} },
    ],
    children: [],
  },
  {
    id: 'footer-2',
    type: 'paragraph',
    props: {},
    content: [{ type: 'variable', props: { name: 'postal_address' } }],
    children: [],
  },
]

// The Brand kit of a Workspace that has not saved one: the defaults, `saved` false.
export const UNSAVED_BRAND_KIT: BrandKitResource = getBrandKitResourceMock({
  saved: false,
  accentColor: hex('2563eb'),
  textColor: hex('111827'),
  backgroundColor: hex('ffffff'),
  headingFont: 'Arial, Helvetica, sans-serif',
  bodyFont: 'Arial, Helvetica, sans-serif',
  logoUrl: '',
  websiteUrl: '',
  buttonTextColor: hex('ffffff'),
  buttonRadius: 4,
  footer: DEFAULT_FOOTER,
  defaultFooter: DEFAULT_FOOTER,
  updatedAt: null,
  revision: 1,
})

// The style a message starts with in a Workspace that has not saved a Brand kit: the defaults'.
export const DEFAULT_STYLE: MessageStyle = {
  backgroundColor: UNSAVED_BRAND_KIT.backgroundColor,
  textColor: UNSAVED_BRAND_KIT.textColor,
  accentColor: UNSAVED_BRAND_KIT.accentColor,
  buttonTextColor: UNSAVED_BRAND_KIT.buttonTextColor,
  headingFont: UNSAVED_BRAND_KIT.headingFont,
  bodyFont: UNSAVED_BRAND_KIT.bodyFont,
  buttonRadius: UNSAVED_BRAND_KIT.buttonRadius,
}

// A document of Email blocks (ADR 0218) of one paragraph of text, as the editor stores it.
export function paragraphBlocks(text: string): EmailBlock[] {
  return [
    {
      id: 'p1',
      type: 'paragraph',
      props: { backgroundColor: 'default', textColor: 'default', textAlignment: 'left' },
      content: [{ type: 'text', text, styles: {} }],
      children: [],
    },
  ]
}

// The Workspace 101 as the API lists it to its Owner, with a postal address (ADR 0156)
// unless the test says otherwise.
export function workspace(extra: Partial<SiteWorkspaceResource> = {}): SiteWorkspaceResource {
  return {
    ...omit(getSiteWorkspaceResourceMock(), ['trackingTarget']),
    id: '101',
    name: 'Acme',
    organization: { id: '1', name: 'Acme Group' },
    revision: 1,
    consentStatement: null,
    consentStatementRequired: false,
    postalAddress: {
      country: 'DE',
      line1: '1 Test Street',
      line2: '',
      line3: '',
      sublocality: '',
      locality: 'Berlin',
      region: '',
      postalCode: '10115',
    },
    requireVerifiedAddress: true,
    engagementTrackingDefault: 'track',
    requireTrackerConsent: false,
    linkIdentityEnabled: false,
    timezone: 'UTC',
    imageUploadAvailable: true,
    shortLinkLength: 35,
    smsMaxLength: { gsm7: 1600, ucs2: 700 },
    role: 'owner',
    supportEmail: null,
    secondFactorRequiredAt: null,
    marketingEmailArmedAt: null,
    sendCap: null,
    ...extra,
  }
}

// The steps an email Provider with an Inbound adapter takes.
export const ALL_SETUP_STEPS = Object.values(ProviderSetupStep)

// A catalog entry as the API returns it: the fields every entry carries, with the defaults of a
// plain account-schema Provider; a test names only what it asserts on.
export function siteProvider(entry: Partial<SiteProviderCatalogEntry>): SiteProviderCatalogEntry {
  return {
    ...omit(getSiteProviderCatalogEntryMock(), [
      'adAudiences',
      'adSpend',
      'canAddEventSourceInput',
      'canAuthorizeAccount',
      'canCreateConnection',
      'dataSource',
      'eventSourceSetup',
      'eventSourceUrls',
      'iconUrl',
      'maturity',
      'sendQuotaPermission',
      'setupInstructions',
      'setupSections',
      'unsupported',
    ]),
    providerId: 'example',
    displayName: 'Example',
    description: '',
    documentationUrl: '',
    setup: 'accountSchema',
    accountSchema: '',
    useSchemas: {},
    sendersPerAccount: 'one',
    accountNoun: 'account',
    accountNounPlural: 'accounts',
    builtIn: false,
    setupKind: 'accountSchema',
    logoHash: '',
    sendingChannels: sendingChannelsOf(entry.capabilities ?? []),
    sends: (entry.capabilities?.length ?? 0) > 0,
    // A Data source that only forwards events or is a guide sets its own.
    takesConnections: (entry.capabilities?.length ?? 0) === 0,
    ...entry,
  }
}

// The Channels the server reports for a Provider with these Capabilities.
function sendingChannelsOf(capabilities: SiteProviderCatalogEntry['capabilities']) {
  const channels: Partial<Record<(typeof capabilities)[number], IntegrationChannel>> = {
    emailSend: 'email',
    smsSend: 'sms',
    telegramBot: 'telegram',
    whatsappSend: 'whatsapp',
  }
  return capabilities.flatMap((capability) => channels[capability] ?? [])
}

// A generic email sender's config as the API returns it: its Provider's use schema values, shown
// by the address (ADR 0319).
export function genericEmailConfig(
  connectionId: string | undefined,
  from: string,
  fromName = '',
): Extract<SiteIntegrationResource['config'], { kind: 'generic' }> {
  return {
    kind: 'generic',
    providerId: 'smtp',
    channel: 'email',
    ...(connectionId === undefined ? {} : { connectionId }),
    values: fromName ? { from, fromName } : { from },
    address: from,
  }
}

// An enabled SMTP Integration of the email Channel, not the default, as the API returns it.
export function emailIntegration(
  id: string,
  name: string,
  extra: Partial<SiteIntegrationResource> = {},
): SiteIntegrationResource {
  return {
    ...omit(getSiteIntegrationResourceMock(), ['attachmentSettings', 'editableSettings']),
    id,
    name,
    channel: 'email',
    provider: 'smtp',
    enabled: true,
    isDefault: false,
    throughputPerSecond: null,
    config: genericEmailConfig('900', 'a@acme.com'),
    inbound: null,
    lastDeliveryNoticeAt: null,
    builtIn: false,
    inboundAdapters: [SNS_ADAPTER, POSTMARK_ADAPTER, MAILGUN_ADAPTER],
    ...extra,
  }
}

// testId is an id of the contract's form (EntityId: a key as a decimal string) for test data.
export const testId = (n: number) => String(n)

export function apiToken(over: Partial<SiteApiTokenResource> = {}): SiteApiTokenResource {
  return getSiteApiTokenResourceMock({
    id: testId(7),
    name: 'CRM sync',
    scopes: ['contacts:write'],
    lastUsedAt: null,
    expiresAt: null,
    revokedAt: null,
    ...over,
  })
}

// An Event as the feed answers it: anonymous, with nothing its row names resolved.
export function siteEvent(over: Partial<SiteEventResource> = {}): SiteEventResource {
  return {
    ...omit(getSiteEventResourceMock(), ['channel', 'system']),
    id: testId(1),
    subjectId: 's',
    email: null,
    contactId: null,
    emailSubject: null,
    tag: null,
    customField: null,
    automation: null,
    topic: null,
    broadcast: null,
    action: 'page_view',
    properties: {},
    occurredAt: '2026-01-02T00:00:00Z',
    createdAt: '2026-01-02T00:00:00Z',
    ...over,
  }
}

// A Template as /ui reads it (ADR 0218): its preview text, style and document, and the body the
// server rendered from them.
export function emailTemplate(
  fields: Partial<SiteEmailTemplateResource> = {},
): SiteEmailTemplateResource {
  return getSiteEmailTemplateResourceMock({
    id: testId(7),
    name: 'Welcome',
    purpose: 'marketing',
    subject: 'Hi',
    previewText: '',
    style: DEFAULT_STYLE,
    body: '<p>Hello there</p>',
    doc: paragraphBlocks('Hello there'),
    revision: 1,
    ...fields,
  })
}

// A Step's or a path's id: a UUID in its lowercase text form, as the canvas and the server mint them.
export const stepId = (n: number) => `00000000-0000-4000-8000-${String(n).padStart(12, '0')}`

const NO_REVENUE = { reportingCurrency: 'USD', orders: 0, amount: '0.00' }

// The Revenue per recipient of a set of messages none of which is tracked.
export const NO_REVENUE_PER_RECIPIENT: RevenuePerRecipient = {
  reportingCurrency: null,
  amount: '0.00',
  trackedMessages: 0,
  value: null,
  creditClosesAt: null,
}

// What an Automation's Enrollments did from `from` to `to`, days of a period in which nothing
// happened.
function nothingDone(from: string, to: string): AutomationPeriodResults {
  return {
    ...atZero(getAutomationPeriodResultsMock()),
    from,
    to,
    averageDurationSeconds: null,
    revenue: NO_REVENUE,
    revenuePerRecipient: NO_REVENUE_PER_RECIPIENT,
  }
}

// A period in which an Automation's Enrollments did nothing, nor in the one before.
const NO_AUTOMATION_RESULTS: AutomationResults = {
  current: nothingDone('2026-02-16', '2026-03-17'),
  previous: nothingDone('2026-01-17', '2026-02-15'),
  series: [],
}

// The report of an Automation nothing went through: no message, no Enrollment, no path taken.
export const NO_AUTOMATION_REPORT: AutomationReport = getAutomationReportMock({
  revenue: NO_REVENUE,
  revenuePerRecipient: NO_REVENUE_PER_RECIPIENT,
  results: NO_AUTOMATION_RESULTS,
  workspaceResults: [],
  goalResultId: null,
})

// A Contact import as the API returns it: uploaded with one `email` column and one row, mapped to
// the email key, not started. A test gives what its import differs by; `mapping` and `counts` are
// merged into the defaults field by field.
export function contactImport({
  mapping,
  counts,
  ...extra
}: Partial<Omit<SiteContactImport, 'mapping' | 'counts'>> & {
  mapping?: Partial<ContactImportMapping>
  counts?: Partial<ContactImportCounts>
} = {}): SiteContactImport {
  return getSiteContactImportMock({
    id: testId(7),
    progressState: 'uploaded',
    delimiter: 'comma',
    header: ['email'],
    rows: 1,
    malformedRows: 0,
    emailVerifiedAnsweredBy: null,
    mapping: getContactImportMappingMock({
      columns: [{ kind: 'key', key: 'email' }],
      decimalSeparator: 'point',
      defaultCountry: null,
      tag: '',
      onlyAddNew: false,
      asNewSignUps: false,
      emailVerified: null,
      ...mapping,
    }),
    counts: { ...atZero(getContactImportCountsMock()), ...counts },
    reportRows: 0,
    startedAt: null,
    endedAt: null,
    ...extra,
  })
}

// The review of a draft no one wrote and that reaches no host (ADR 0132): what an Automation's or
// a Rule's Publish confirmation reads when a test is not about the review.
export const EMPTY_PUBLICATION_REVIEW: SiteAutomationDraftReview = {
  revision: 1,
  authors: [],
  hosts: [],
  publicationDecision: 'publish',
}

export const WRITES = { firstWriteAt: '2030-01-01T10:00:00Z', lastWriteAt: '2030-01-02T10:00:00Z' }

// A User who wrote in the app, as a review names them.
export const inAppAuthor = (name: string): Author => ({ kind: 'user', user: { name }, ...WRITES })

// An Agent connection acting for Lena Park, its client declaring itself Example Agent at `host`.
export const agentConnectionAuthor = (host: string | null): Author => ({
  kind: 'agent_connection',
  user: { id: testId(5), name: 'Lena Park' },
  token: { id: testId(6), name: 'Example Agent' },
  client: { name: 'Example Agent', host },
  ...WRITES,
})

// The figures every Channel's Broadcast reports, as its summary answers them, of one that sent nothing
// yet; a test overrides those it reads.
export const SUMMARY_FIGURES = atZero(getBroadcastFiguresMock())

// What every Channel's Broadcast reports beside its counts, of one that sent nothing yet.
const NOTHING_SENT = {
  firstDueAt: null,
  lastDueAt: null,
  revenue: { ...NO_REVENUE, reportingCurrency: null },
  revenuePerRecipient: NO_REVENUE_PER_RECIPIENT,
  results: [],
  variants: [],
}

export const EMAIL_BROADCAST_FIGURES = atZero(
  getSiteEmailBroadcastFiguresMock({
    ...NOTHING_SENT,
    openedCount: openFigure(0),
    machineOpenedCount: openFigure(0),
    openRate: openFigure(0),
    clickToOpenRate: openFigure(0),
  }),
)

export const SMS_BROADCAST_FIGURES = atZero(getSiteSmsBroadcastFiguresMock(NOTHING_SENT))

// A Broadcast as /broadcasts reads it and its shared writes answer it (ADR 0210): no content, and
// the figures every Channel reports; a test overrides the fields it reads.
export function broadcastSummary(fields: Partial<SiteBroadcastSummary> = {}): SiteBroadcastSummary {
  return {
    ...omit(getSiteBroadcastSummaryMock(), ['recipients', 'testRecipients', 'unsent']),
    id: testId(7),
    name: 'Launch',
    channel: 'email',
    segment: null,
    topicId: null,
    sendState: 'draft',
    segmentVersion: null,
    schedule: null,
    testEndsAt: null,
    winnerVariantId: null,
    winnerVerdict: null,
    sentAt: null,
    failedAt: null,
    revision: 1,
    stats: SUMMARY_FIGURES,
    ...fields,
  }
}

// What a Split test takes for a setting left empty, as every Broadcast carries it (ADR 0152).
const SPLIT_TEST_DEFAULTS = {
  testShare: 20,
  winnerMetric: 'click_rate',
  testDuration: { onClickRate: 4, onRevenue: 24 },
} satisfies SiteSplitTestDefaults

// A draft of any Channel as its endpoint reads it (ADR 0210), before its content and its figures.
const DRAFT = {
  id: testId(7),
  name: 'Launch',
  sendState: 'draft' as const,
  segmentVersion: null,
  schedule: null,
  testShare: null,
  winnerMetric: null,
  testDuration: null,
  testEndsAt: null,
  winnerVariantId: null,
  winnerVerdict: null,
  winnerPickable: false,
  splitTestDefaults: SPLIT_TEST_DEFAULTS,
  sentAt: null,
  failedAt: null,
  progress: null,
  revision: 1,
  segmentId: testId(8),
  topicId: null,
  integrationId: null,
}

export function emailBroadcast(fields: Partial<SiteEmailBroadcastResource> = {}) {
  return getSiteEmailBroadcastResourceMock({
    ...DRAFT,
    stats: EMAIL_BROADCAST_FIGURES,
    variants: [
      getSiteEmailBroadcastVariantMock({
        id: testId(9),
        subject: 'Hello',
        previewText: '',
        style: DEFAULT_STYLE,
        fromName: 'Ada',
        body: '<p></p>',
        doc: null,
      }),
    ],
    fromEmail: 'ada@example.com',
    ...fields,
  })
}

export function smsBroadcast(fields: Partial<SiteSmsBroadcastResource> = {}) {
  return {
    ...omit(getSiteSmsBroadcastResourceMock(), ['contentHeldAt']),
    ...DRAFT,
    stats: SMS_BROADCAST_FIGURES,
    variants: [
      getSiteSmsBroadcastVariantMock({ id: testId(9), text: 'Hello', linkTracking: true }),
    ],
    ...fields,
  }
}

export function telegramBroadcast(fields: Partial<SiteTelegramBroadcastResource> = {}) {
  return getSiteTelegramBroadcastResourceMock({
    ...DRAFT,
    stats: atZero(getSiteTelegramBroadcastFiguresMock(NOTHING_SENT)),
    variants: [
      getSiteTelegramBroadcastVariantMock({
        id: testId(9),
        text: 'Hello',
        imageUrl: '',
        linkPreview: true,
        unsubscribeButton: '',
      }),
    ],
    ...fields,
  })
}

export function whatsAppBroadcast(fields: Partial<SiteWhatsAppBroadcastResource> = {}) {
  return getSiteWhatsAppBroadcastResourceMock({
    ...DRAFT,
    stats: atZero(getSiteWhatsAppBroadcastFiguresMock(NOTHING_SENT)),
    variants: [
      getSiteWhatsAppBroadcastVariantMock({
        id: testId(9),
        content: { templateName: 'spring_sale', templateLanguage: 'en_US', body: [], buttons: [] },
      }),
    ],
    ...fields,
  })
}

// The License of a Staff console with the free core: no License feature in effect.
export function staffLicense(over: Partial<StaffLicense> = {}): StaffLicense {
  return { features: [], ...over }
}

type AttentionSubjectType = SiteAttentionSubject['type']

// The type of the object an attention item of each kind is about, null for one about the Workspace
// as a whole.
const ATTENTION_SUBJECT_TYPE = {
  sendingDomainVerificationLost: 'sendingDomain',
  sendingDomainEnvelopeBroken: 'sendingDomainEnvelope',
  connectionProviderStopped: 'connection',
  connectionProviderRefused: 'connection',
  integrationProviderRefused: 'integration',
  connectionSettingsUnusable: 'connection',
  connectionImportStreamNotOffered: 'connection',
  connectionTopicNotOffered: 'connection',
  broadcastHeld: 'broadcast',
  broadcastSeriesFeedUnreadable: 'broadcastSeries',
  automationCannotSend: 'automation',
  automationTriggerQuiet: 'automation',
  deliverabilityWarning: null,
  sendCapSpent: null,
  notifyCapReached: null,
  providerLimitSpent: 'connection',
  scheduledBroadcastOverSendCap: 'broadcast',
  scheduledBroadcastOverProviderLimit: 'broadcast',
  connectionProviderProbation: 'connection',
  connectionProviderSandbox: 'connection',
  connectionProviderSilent: 'connection',
  integrationNoInboundAdapter: 'integration',
  integrationSilentIngestHook: 'integration',
  integrationNumberlessMessages: 'integration',
  enrollmentsFailed: 'automation',
  broadcastFailed: 'broadcast',
  webhookDisabled: 'webhookEndpoint',
  webhookDeliveriesLate: 'webhookEndpoint',
  warehouseFeedFailing: 'connection',
  adSpendReadingFailing: 'connection',
  adSpendOverlap: 'connection',
  sendingDomainNotBulkReady: 'sendingDomain',
  postalAddressMissing: null,
  consentStatementMissing: null,
  verifiedAddressRuleHeldBack: null,
  mailboxProviderRejectsSendingDomain: 'sendingDomain',
  eventSourceQuiet: 'eventSource',
} as const satisfies Record<SiteAttentionItem['kind'], AttentionSubjectType | null>

// An item of the Needs attention read with no figures, about the object given (a Broadcast and an
// Integration are email ones, an Event source is Segment's and has no name); a kind about the Workspace as a whole has no subject. A test spreads
// only what differs: `{ ...attentionItem(...), count: 2 }`.
export function attentionItem(
  { kind, severity }: Pick<SiteAttentionItem, 'kind' | 'severity'>,
  id = '',
  name = '',
): SiteAttentionItem {
  const type = ATTENTION_SUBJECT_TYPE[kind]
  let subject: SiteAttentionSubject | null = null
  if (type === 'broadcast' || type === 'integration') {
    subject = { type, id, name, channel: 'email' }
  } else if (type === 'eventSource') {
    subject = { type, id, platform: 'segment', inputId: id, inputName: name || 'Default' }
  } else if (type !== null) {
    subject = { type, id, name }
  }
  return {
    ...omit(getSiteAttentionItemMock(), [
      'affectedAutomations',
      'contentRefusals',
      'providerLimit',
      'streamId',
      'streamName',
      'topicId',
      'topicName',
    ]),
    kind,
    severity,
    since: null,
    bounces: null,
    abuse: null,
    estimatedCompletionAt: null,
    mailboxProvider: null,
    statusCode: null,
    providerAnswer: null,
    subject,
    count: 1,
  }
}

// The signed-in Staff member `/ui-staff/me` answers: every permission unless some are given.
export function staffMe(
  permissions: StaffPermission[] = Object.values(StaffPermission),
  over: Partial<StaffMeResource> = {},
): StaffMeResource {
  return { id: testId(1), email: 'staff@example.test', permissions, ...over }
}
// An Event trigger that enrolls a Contact once, then not again for an hour.
export function eventTrigger(action: string): Extract<AutomationTrigger, { kind: 'event' }> {
  return {
    kind: 'event',
    selection: automationStartSelection(action),
    entryPolicy: 'once',
    cooldownHours: 1,
    enrollmentKey: '',
  }
}

// A live Automation as /ui reads it: "Welcome series", Active, its one version live over no steps
// and triggered by the creation of a Contact; `fields` overrides the Automation's own.
export function liveAutomation(
  fields: Partial<SiteAutomationResource> = {},
): SiteAutomationResource {
  return {
    ...omit(getSiteAutomationResourceMock(), ['ended']),
    id: testId(6),
    name: 'Welcome series',
    publicName: 'Welcome messages',
    activityState: 'active',
    publicationDecision: automationDecision(fields),
    topicId: null,
    live: automationVersion([], 'contact.created'),
    draft: null,
    counts: null,
    revision: 1,
    ...fields,
  }
}

function automationDecision(
  fields: Partial<SiteAutomationResource>,
): SiteAutomationResource['publicationDecision'] {
  if (fields.archivedAt) {
    return 'archived'
  }
  if (fields.draft) {
    return 'publish'
  }
  if (fields.activityState === 'inactive') {
    return 'resume'
  }
  return 'nothingToPublish'
}

// A Condition group of the entries given, matching when all of them do: a Segment's or a Rule's
// Condition, or the filter of an Event or Order test, by the entries it is given.
export const and = <Entry>(...entries: Entry[]) => ({
  kind: 'group' as const,
  combinator: 'and' as const,
  entries,
})

// A Condition entry testing that a text property equals a value.
export const propertyIs = <Key extends string>(key: Key, value: string) => ({
  kind: 'property' as const,
  key,
  test: { kind: 'text' as const, operator: 'eq' as const, value },
})

// A standing opt-out of a Sending source, made by hand at the start of 2026 unless the fields given
// say otherwise.
export function optOut(
  sendingSource: SendingSource,
  over: Partial<StandingOptOut> = {},
): StandingOptOut {
  return getStandingOptOutMock({
    sendingSource,
    optedOutAt: TIMESTAMPS.createdAt,
    via: 'manual',
    message: null,
    returnedByCapture: false,
    ...over,
  })
}

// What a lookup holds for an address, from an all-zero baseline: a Contact not held, nothing counted,
// no refusal standing.
export function holdings(over: Partial<SiteContactHoldings> = {}): SiteContactHoldings {
  return {
    ...atZero(getSiteContactHoldingsMock({ addressKind: 'email_address', contactHeld: false })),
    ...over,
  }
}

export const FORWARDED_DATA_SOURCE = {
  receiveEvents: { mode: 'forwarded' as const, accountConsentForms: false, settingsSchema: '' },
  subscriptionTopics: [],
  importStreams: [],
}

export const SHOPIFY_DATA_SOURCE = {
  receiveEvents: { mode: 'direct', accountConsentForms: false, settingsSchema: '' },
  subscriptionTopics: [{ id: 'orders', displayName: 'Orders', parametersSchema: '' }],
  importStreams: [
    {
      id: 'customers',
      displayName: 'Customers',
      parametersSchema: '',
      reader: 'customers',
      syncModes: ['all', 'manual'],
    },
    {
      id: 'orders',
      displayName: 'Orders',
      parametersSchema: '',
      reader: 'orders',
      syncModes: ['backfill'],
    },
  ],
} satisfies NonNullable<SiteProviderCatalogEntry['dataSource']>

export const SHOPIFY_SETUP_PROVIDER = siteProvider({
  providerId: 'shopify',
  displayName: 'Shopify',
  dataSource: SHOPIFY_DATA_SOURCE,
  categories: [{ id: 'commerce', title: 'Commerce' }],
  setup: 'oauth',
  setupKind: 'oauth',
  sendersPerAccount: 'many',
  maturity: 'stable',
})

// A Connection with no Provider limit set and none reported (ADR 0327): the fields a Connection
// carries for it, spread into its payload.
export function noProviderLimit(): Pick<
  ConnectionResource,
  'maxPerSecond' | 'maxPerDay' | 'providerLimit'
> {
  return {
    maxPerSecond: null,
    maxPerDay: null,
    providerLimit: {
      perSecond: { limit: null, source: null },
      perDay: { limit: null, source: null },
      sentLast24h: 0,
      warnings: ['unlimited'],
    },
  }
}

// What the provider says of an account when it says nothing (ADR 0327).
export function standing(extra: Partial<ConnectionStanding> = {}): ConnectionStanding {
  return getConnectionStandingMock({
    reportedMaxPerSecond: null,
    reportedMaxPerDay: null,
    enforcement: null,
    quotaCheckedAt: null,
    ...extra,
  })
}

export function contactExport(email: string): ContactExportDocument {
  return getContactExportDocumentMock({
    contact: getContactExportContactMock({ id: testId(9), email }),
  })
}

export function sendingDomain(over: Partial<SendingDomainResource> = {}): SendingDomainResource {
  return getSendingDomainResourceMock({
    id: testId(1),
    domain: 'mail.acme.com',
    defaultReplyTo: null,
    verified: false,
    dkimRecord: { type: 'TXT', host: 'om1._domainkey.mail.acme.com', value: 'v=DKIM1; p=KEY' },
    dmarcRecord: { type: 'TXT', host: '_dmarc.mail.acme.com', value: 'v=DMARC1; p=none' },
    dmarcCheckedAt: null,
    dmarcFoundAt: null,
    lastCheckedAt: null,
    verifiedAt: null,
    ...over,
  })
}

// The signed-in User, with a password and a Verified email unless overridden.
export function siteUser(over: Partial<SiteUserResource> = {}): SiteUserResource {
  return getSiteUserResourceMock({
    id: testId(1),
    name: 'John',
    email: 'info@getsphericon.com',
    emailVerified: true,
    timezone: null,
    regionalFormat: null,
    ...over,
  })
}

// The Second factor status of a User who has a password and no Second factor.
export function secondFactorStatus(
  over: Partial<SiteSecondFactorStatus> = {},
): SiteSecondFactorStatus {
  return getSiteSecondFactorStatusMock({
    enabled: false,
    pending: false,
    recoveryCodesRemaining: 0,
    passwordSet: true,
    identityProofFresh: false,
    ...over,
  })
}

// A version-4 UUID, the form of the ids the app mints for the Steps and paths it adds.
export const UUID = /^[\da-f]{8}-[\da-f]{4}-4[\da-f]{3}-[89ab][\da-f]{3}-[\da-f]{12}$/

// The first version of an Automation a `paid` event starts, over `steps` as its root path.
export function automationVersion(steps: AutomationStep[], action = 'paid'): AutomationVersion {
  return getAutomationVersionMock({
    number: 1,
    trigger: eventTrigger(action),
    goalEvent: null,
    steps: { id: stepId(1), steps },
  })
}

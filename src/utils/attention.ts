import type { CustomTypeOptions, TFunction } from 'i18next'
import type { And, IsUnion } from 'type-fest'

import type { AttentionKind, SiteAttentionItem } from '../generated/site-orval/models.ts'
import type { useFormat } from '../hooks/useFormat.ts'
import { holdExplanation } from './hold.ts'

// nameOf is the name of the object an item is about; an Event source has none, its platform names it.
export const nameOf = ({ subject }: SiteAttentionItem) =>
  subject !== null && 'name' in subject ? subject.name : ''

type Format = ReturnType<typeof useFormat>

// RowText is what a row says: its title, what is wrong in one short sentence, and its detail, what
// follows and how to fix it (ADR 0209).
interface RowText {
  title: string
  detail: string
}

type Items = AttentionRow['items']

interface RowContext {
  format: Format
  // The name of an Event source's platform, from the Connections catalog.
  platformName?: ((providerId: string) => string | undefined) | undefined
}

type Say = (t: TFunction, items: Items, context: RowContext) => RowText

type Kinds = CustomTypeOptions['resources']['translation']['attention']['kinds']

// ObjectKind is a kind whose title and detail both have a plural form (the generated types give
// such a translation as a union of its forms): they differ only by how many objects its row holds
// and the name of the first. The type is read from the translations so that it repeats no list of
// the contract's kinds.
type ObjectKind = {
  [K in keyof Kinds]: Kinds[K] extends { title: infer T; detail: infer D }
    ? And<IsUnion<T>, IsUnion<D>> extends true
      ? K
      : never
    : never
}[keyof Kinds]

// byObjects says a row of an ObjectKind: its title and detail, given its objects' count and the
// first one's name.
const byObjects =
  (kind: ObjectKind): Say =>
  (t, items) => {
    const options = { count: items.length, name: nameOf(items[0]) }
    return {
      title: t(($) => $.attention.kinds[kind].title, options),
      detail: t(($) => $.attention.kinds[kind].detail, options),
    }
  }

// plain says a row of a kind whose words name nothing of its item.
const plain =
  (
    kind:
      | 'notifyCapReached'
      | 'sendCapSpent'
      | 'postalAddressMissing'
      | 'consentStatementMissing'
      | 'verifiedAddressRuleHeldBack',
  ): Say =>
  (t) => ({
    title: t(($) => $.attention.kinds[kind].title),
    detail: t(($) => $.attention.kinds[kind].detail),
  })

// ACTION_LABELS is every place an item is fixed, each with its label in words: a lookup of one
// `t` call per action, so that the translation extractor sees every key. The page says where each
// opens (ACTIONS). The keys are the closed set of Action; a list of them as string literals would
// match the values of a contract enum by chance (rule 6).
export const ACTION_LABELS = {
  domains: (t: TFunction) => t(($) => $.attention.actions.domains),
  channel: (t: TFunction) => t(($) => $.attention.actions.channel),
  connection: (t: TFunction) => t(($) => $.attention.actions.connection),
  inbound: (t: TFunction) => t(($) => $.attention.actions.inbound),
  checkInbound: (t: TFunction) => t(($) => $.attention.actions.checkInbound),
  sender: (t: TFunction) => t(($) => $.attention.actions.sender),
  broadcast: (t: TFunction) => t(($) => $.attention.actions.broadcast),
  broadcastSeries: (t: TFunction) => t(($) => $.attention.actions.broadcastSeries),
  automation: (t: TFunction) => t(($) => $.attention.actions.automation),
  postalAddress: (t: TFunction) => t(($) => $.attention.actions.postalAddress),
  consentStatement: (t: TFunction) => t(($) => $.attention.actions.consentStatement),
  confirmationEmail: (t: TFunction) => t(($) => $.settings.confirmationEmail.setUpLink),
  verifiedAddress: (t: TFunction) => t(($) => $.attention.actions.verifiedAddress),
  webhooks: (t: TFunction) => t(($) => $.attention.actions.webhooks),
  suppressions: (t: TFunction) => t(($) => $.attention.actions.suppressions),
  eventSources: (t: TFunction) => t(($) => $.attention.actions.eventSources),
}

export type Action = keyof typeof ACTION_LABELS

export interface Kind {
  grouped: boolean
  action: Action | null
  // The second place of a fix in two steps, opened after the first.
  next?: Action
  say: Say
}

// KINDS is everything a kind of item says, in one place: whether its items are said once for several
// objects (`grouped`), where it is fixed (`action`, null for the Send cap, which refills by itself)
// and its row in words (`say`). A grouped kind is said once for its row's objects: with one
// object the title names it, with several it counts them and the row lists them below. An instant
// it names is shown in the User time zone.
export const KINDS = {
  sendingDomainEnvelopeBroken: {
    grouped: false,
    action: 'domains',
    say: (t, [item]) => ({
      title: t(($) => $.attention.kinds.sendingDomainEnvelopeBroken.title, { name: nameOf(item) }),
      detail:
        item.severity === 'blocked'
          ? t(($) => $.attention.kinds.sendingDomainEnvelopeBroken.detailReject)
          : t(($) => $.attention.kinds.sendingDomainEnvelopeBroken.detailFallback),
    }),
  },
  sendingDomainVerificationLost: {
    grouped: true,
    action: 'domains',
    say: byObjects('sendingDomainVerificationLost'),
  },
  connectionProviderStopped: {
    grouped: true,
    action: 'connection',
    say: byObjects('connectionProviderStopped'),
  },
  connectionProviderRefused: {
    grouped: true,
    action: 'connection',
    say: byObjects('connectionProviderRefused'),
  },
  integrationProviderRefused: {
    grouped: true,
    action: 'sender',
    say: byObjects('integrationProviderRefused'),
  },
  connectionSettingsUnusable: {
    grouped: true,
    action: 'connection',
    say: byObjects('connectionSettingsUnusable'),
  },
  // A stream or a topic the adapter no longer offers stops alone, so each has its own row.
  connectionImportStreamNotOffered: {
    grouped: false,
    action: 'connection',
    say: (t, [item]) => {
      const options = { name: nameOf(item), stream: item.streamName ?? '' }
      return {
        title: t(($) => $.attention.kinds.connectionImportStreamNotOffered.title, options),
        detail: t(($) => $.attention.kinds.connectionImportStreamNotOffered.detail),
      }
    },
  },
  connectionTopicNotOffered: {
    grouped: false,
    action: 'connection',
    say: (t, [item]) => {
      const options = { name: nameOf(item), topic: item.topicName ?? '' }
      return {
        title: t(($) => $.attention.kinds.connectionTopicNotOffered.title, options),
        detail: t(($) => $.attention.kinds.connectionTopicNotOffered.detail),
      }
    },
  },
  // A hold's detail is what lifts it, and without a reason what follows from it.
  broadcastHeld: {
    grouped: true,
    action: 'broadcast',
    say: (t, items) => {
      const options = { count: items.length, name: nameOf(items[0]) }
      const reason = items[0].holdReason
      const { bounces, contentRefusals } = items[0]
      // A hold for bounces says how many bounced, out of how many sent, and how many wait (ADR 0269).
      let detail: string = t(($) => $.attention.kinds.broadcastHeld.detail, options)
      if (bounces) {
        detail = t(($) => $.attention.kinds.broadcastHeld.detailBounces, { ...bounces })
      } else if (contentRefusals) {
        detail = t(($) => $.attention.kinds.broadcastHeld.detailContentRefusals, {
          ...contentRefusals,
        })
      } else if (reason) {
        detail = holdExplanation(t, reason, items[0].templateHold)
      }
      return { title: t(($) => $.attention.kinds.broadcastHeld.title, options), detail }
    },
  },
  broadcastSeriesFeedUnreadable: {
    grouped: true,
    action: 'broadcastSeries',
    say: byObjects('broadcastSeriesFeedUnreadable'),
  },
  automationCannotSend: {
    grouped: true,
    action: 'automation',
    say: (t, items) => {
      const options = { count: items.length, name: nameOf(items[0]) }
      const { holdReason: reason, templateHold } = items[0]
      return {
        title: t(($) => $.attention.kinds.automationCannotSend.title, options),
        detail: reason
          ? t(($) => $.attention.kinds.automationCannotSend.detailWithReason, {
              reason: holdExplanation(t, reason, templateHold),
            })
          : t(($) => $.attention.kinds.automationCannotSend.detail),
      }
    },
  },
  automationTriggerQuiet: {
    grouped: false,
    action: 'automation',
    say: (t, [item]) => ({
      title: t(($) => $.attention.kinds.automationTriggerQuiet.title, { name: nameOf(item) }),
      detail: t(($) => $.attention.kinds.automationTriggerQuiet.detail),
    }),
  },
  deliverabilityWarning: {
    grouped: false,
    action: 'suppressions',
    say: (t, [item], { format }) => {
      const metric = item.abuse?.metric ?? 'bounce'
      return {
        title: t(($) => $.attention.kinds.deliverabilityWarning.title, {
          metric: t(($) => $.attention.metrics[metric]),
          rate: format.formatPercent(item.abuse?.rate ?? 0),
          events: item.abuse?.count ?? 0,
          total: item.abuse?.total ?? 0,
          domain: item.abuse?.domain ?? '',
        }),
        detail: t(($) => $.attention.kinds.deliverabilityWarning.detail),
      }
    },
  },
  notifyCapReached: {
    grouped: false,
    action: null,
    say: plain('notifyCapReached'),
  },
  sendCapSpent: {
    grouped: false,
    action: null,
    say: plain('sendCapSpent'),
  },
  scheduledBroadcastOverSendCap: {
    grouped: false,
    action: 'broadcast',
    say: (t, [item], { format }) => ({
      title: t(($) => $.attention.kinds.scheduledBroadcastOverSendCap.title, {
        name: nameOf(item),
      }),
      detail: t(($) => $.attention.kinds.scheduledBroadcastOverSendCap.detail, {
        count: item.count,
        finish: item.estimatedCompletionAt ? format.formatDateTime(item.estimatedCompletionAt) : '',
      }),
    }),
  },
  scheduledBroadcastOverProviderLimit: {
    grouped: false,
    action: 'broadcast',
    say: (t, [item], { format }) => ({
      title: t(($) => $.attention.kinds.scheduledBroadcastOverProviderLimit.title, {
        name: nameOf(item),
        connection: item.providerLimit?.connectionName ?? '',
      }),
      detail: t(($) => $.attention.kinds.scheduledBroadcastOverProviderLimit.detail, {
        count: item.count,
        perDay: item.providerLimit?.perDay ?? 0,
        finish: item.estimatedCompletionAt ? format.formatDateTime(item.estimatedCompletionAt) : '',
      }),
    }),
  },
  providerLimitSpent: {
    grouped: true,
    action: 'connection',
    say: byObjects('providerLimitSpent'),
  },
  connectionProviderProbation: {
    grouped: true,
    action: 'connection',
    say: byObjects('connectionProviderProbation'),
  },
  connectionProviderSandbox: {
    grouped: true,
    action: 'connection',
    say: byObjects('connectionProviderSandbox'),
  },
  connectionProviderSilent: {
    grouped: true,
    action: 'connection',
    say: byObjects('connectionProviderSilent'),
  },
  integrationNoInboundAdapter: {
    grouped: true,
    action: 'inbound',
    say: byObjects('integrationNoInboundAdapter'),
  },
  integrationSilentIngestHook: {
    grouped: true,
    action: 'checkInbound',
    say: byObjects('integrationSilentIngestHook'),
  },
  integrationNumberlessMessages: {
    grouped: true,
    action: 'checkInbound',
    say: byObjects('integrationNumberlessMessages'),
  },
  enrollmentsFailed: {
    grouped: false,
    action: 'automation',
    say: (t, [item]) => ({
      title: t(($) => $.attention.kinds.enrollmentsFailed.title, {
        count: item.count,
        name: nameOf(item),
      }),
      detail: t(($) => $.attention.kinds.enrollmentsFailed.detail),
    }),
  },
  broadcastFailed: {
    grouped: true,
    action: 'broadcast',
    say: byObjects('broadcastFailed'),
  },
  webhookDisabled: {
    grouped: true,
    action: 'webhooks',
    say: byObjects('webhookDisabled'),
  },
  webhookDeliveriesLate: {
    grouped: true,
    action: 'webhooks',
    say: byObjects('webhookDeliveriesLate'),
  },
  warehouseFeedFailing: {
    grouped: true,
    action: 'connection',
    say: byObjects('warehouseFeedFailing'),
  },
  adSpendReadingFailing: {
    grouped: true,
    action: 'connection',
    say: byObjects('adSpendReadingFailing'),
  },
  adSpendOverlap: {
    grouped: true,
    action: 'connection',
    say: byObjects('adSpendOverlap'),
  },
  sendingDomainNotBulkReady: {
    grouped: true,
    action: 'domains',
    say: byObjects('sendingDomainNotBulkReady'),
  },
  // One row per Mailbox provider and Sending domain. `other` is worded as "other providers".
  mailboxProviderRejectsSendingDomain: {
    grouped: false,
    action: 'domains',
    say: (t, [item]) => {
      const provider = item.mailboxProvider ?? 'other'
      const options = {
        name: nameOf(item),
        provider: t(($) => $.mailboxProviders.provider[provider]),
      }
      return {
        title:
          provider === 'other'
            ? t(($) => $.attention.kinds.mailboxProviderRejectsSendingDomain.titleOther, options)
            : t(($) => $.attention.kinds.mailboxProviderRejectsSendingDomain.title, options),
        detail: t(($) => $.attention.kinds.mailboxProviderRejectsSendingDomain.detail, {
          rejections: item.count,
          code: item.statusCode ?? t(($) => $.attention.notGiven),
          answer: item.providerAnswer ?? t(($) => $.attention.notGiven),
        }),
      }
    },
  },
  // One row per Event source input: each has its own last delivery.
  eventSourceQuiet: {
    grouped: false,
    action: 'eventSources',
    say: (t, [{ subject, since }], { format, platformName }) => {
      const source = subject?.type === 'eventSource' ? subject : null
      const platform = source ? (platformName?.(source.platform) ?? source.platform) : ''
      const input = source?.inputName ?? ''
      return {
        title: t(($) => $.attention.kinds.eventSourceQuiet.title, { platform, input }),
        detail: t(($) => $.attention.kinds.eventSourceQuiet.detail, {
          since: since ? format.formatDateTime(since) : '',
        }),
      }
    },
  },
  postalAddressMissing: {
    grouped: false,
    action: 'postalAddress',
    say: plain('postalAddressMissing'),
  },
  consentStatementMissing: {
    grouped: false,
    action: 'consentStatement',
    say: plain('consentStatementMissing'),
  },
  verifiedAddressRuleHeldBack: {
    grouped: false,
    action: 'confirmationEmail',
    next: 'verifiedAddress',
    say: plain('verifiedAddressRuleHeldBack'),
  },
} as const satisfies Record<AttentionKind, Kind>

// AttentionRow is one row of Needs attention: one item, or several of a grouped kind (and hold
// reason) in the read's order. `key` tells the rows apart.
export interface AttentionRow {
  key: string
  items: [SiteAttentionItem, ...SiteAttentionItem[]]
}

// attentionRows groups the items of the read into rows: one per grouped kind (and hold reason),
// one per item of any other kind. A row stands where its first item stood, so the most urgent and
// the oldest still come first. The navigation's badge, the overview's sentence and the page all
// count these rows, so their counts agree (ADR 0209).
export function attentionRows(items: SiteAttentionItem[]): AttentionRow[] {
  // The expanded row keeps its identity when a fresh read changes the order.
  const groups = Map.groupBy(items, (item) => {
    if (KINDS[item.kind].grouped) {
      return `${item.kind}:${item.holdReason ?? ''}:${item.templateHold ?? ''}`
    }
    if (item.abuse) {
      return `${item.kind}:${item.abuse.domain}:${item.abuse.metric}`
    }
    const id = item.subject?.type === 'eventSource' ? item.subject.inputId : item.subject?.id
    const part = item.mailboxProvider ?? item.streamId ?? item.topicId ?? ''
    return `${item.kind}:${id ?? ''}:${part}`
  })
  return [...groups].flatMap(([key, [first, ...rest]]) =>
    first === undefined ? [] : [{ key, items: [first, ...rest] }],
  )
}

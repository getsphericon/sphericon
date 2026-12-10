import type { AttentionKind, SiteAttentionItem } from '../generated/site/types.gen.ts'

// GROUPED is, per kind of Needs attention item, whether its items differ only by the object they
// are about, and so are said once for several of them: one row names the objects. A held Broadcast
// and an Automation that cannot send are grouped by their reason too. A kind whose items say more
// than their object (a count, a rate, a finish time, a broken envelope's effect, which its severity
// decides) is never grouped, and nor is one about the Workspace as a whole.
const GROUPED = {
  sendingDomainEnvelopeBroken: false,
  sendingDomainVerificationLost: true,
  integrationProviderStopped: true,
  integrationProviderRefused: true,
  broadcastHeld: true,
  automationCannotSend: true,
  deliverabilityWarning: false,
  sendCapSpent: false,
  scheduledBroadcastOverSendCap: false,
  providerLimitSpent: true,
  integrationProviderProbation: true,
  integrationProviderSandbox: true,
  integrationNoPreset: true,
  enrollmentsFailed: false,
  broadcastFailed: true,
  webhookDisabled: true,
  sendingDomainNotBulkReady: true,
  postalAddressMissing: false,
} as const satisfies Record<AttentionKind, boolean>

// GroupedKind is a kind whose items are said once for several objects.
type GroupedKind = {
  [K in AttentionKind]: (typeof GROUPED)[K] extends true ? K : never
}[AttentionKind]

const isGroupedKind = (kind: AttentionKind): kind is GroupedKind => GROUPED[kind]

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
    if (isGroupedKind(item.kind)) {
      return `${item.kind}:${item.holdReason ?? ''}`
    }
    if (item.abuse) {
      return `${item.kind}:${item.abuse.domain}:${item.abuse.metric}`
    }
    return `${item.kind}:${item.subject?.id ?? ''}`
  })
  return [...groups].flatMap(([key, [first, ...rest]]) =>
    first === undefined ? [] : [{ key, items: [first, ...rest] }],
  )
}

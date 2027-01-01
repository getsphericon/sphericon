import type { DocsLinkId } from '../utils/docs.ts'

// The guide each concept is explained in: the link after the line that says what the concept is
// (docs/standards/ui.md, "Page header"). The lines are `pageConcepts` in the translations, and the
// guides' names `guides`.
export const conceptGuides = {
  adLinks: 'guide-contact-sources',
  adSpend: 'guide-ad-spend',
  automations: 'guide-sending',
  brandKit: 'guide-app',
  broadcastSeries: 'guide-sending',
  broadcasts: 'guide-sending',
  capturedMessages: 'guide-sending',
  contacts: 'guide-tracking',
  customFields: 'guide-tracking',
  dataSources: 'guide-tracking',
  domains: 'guide-deliverability',
  enrollments: 'guide-sending',
  integrations: 'guide-tracking',
  liveEvents: 'guide-tracking',
  messages: 'guide-sending',
  onsiteForms: 'guide-tracking',
  rules: 'guide-sending',
  segments: 'guide-segments',
  sendingProviders: 'guide-sending',
  skippedEntries: 'guide-sending',
  suppressions: 'guide-deliverability',
  tags: 'guide-app',
  templates: 'guide-sending',
  topics: 'guide-deliverability',
  webhooks: 'guide-webhooks',
} as const satisfies Record<string, DocsLinkId>

export type PageConcept = keyof typeof conceptGuides

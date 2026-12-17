import { siteSetupChecklistGetOptions } from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteIntegrationResource, TemplatePurpose } from '../../generated/site/types.gen.ts'

export type EmailSendingUse = TemplatePurpose

export function senderSetupOptions(
  workspaceId: string,
): ReturnType<typeof siteSetupChecklistGetOptions> {
  return {
    ...siteSetupChecklistGetOptions({ path: { workspaceId } }),
    // DNS and route health can change independently of console writes.
    staleTime: 0,
  }
}

export function missingSenderFeedback(sender: SiteIntegrationResource) {
  return sender.channel === 'email' && sender.provider !== 'inbox' && sender.inbound === null
}

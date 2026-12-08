import type { IntegrationChannel } from '../generated/site/types.gen.ts'
import { Route as emailRoute } from '../routes/workspaces/$workspaceId/settings/email.tsx'
import { Route as smsRoute } from '../routes/workspaces/$workspaceId/settings/sms.tsx'
import { Route as telegramRoute } from '../routes/workspaces/$workspaceId/settings/telegram.tsx'

export const channelRoutes = {
  email: emailRoute.to,
  sms: smsRoute.to,
  telegram: telegramRoute.to,
} as const satisfies Record<IntegrationChannel, string>

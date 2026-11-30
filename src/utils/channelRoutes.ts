import { Route as emailRoute } from '../routes/workspaces/$workspaceId/settings/channels/email.tsx'
import { Route as smsRoute } from '../routes/workspaces/$workspaceId/settings/channels/sms.tsx'
import { Route as telegramRoute } from '../routes/workspaces/$workspaceId/settings/channels/telegram.tsx'

export const channelRoutes = {
  email: emailRoute.to,
  sms: smsRoute.to,
  telegram: telegramRoute.to,
} as const

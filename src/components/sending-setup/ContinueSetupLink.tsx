import type { ButtonProps } from '@mantine/core'
import type { ReactNode } from 'react'

import { Route as sendingProvidersRoute } from '../../routes/workspaces/$workspaceId/settings/sending-providers.tsx'
import { Route as accountRoute } from '../../routes/workspaces/$workspaceId/settings/sending-providers_/accounts/$connectionId.tsx'
import { ButtonLink } from '../RouterLink.tsx'

// Where a sender's setup is finished: the page of the account it sends through. A sender with no
// Connection opens its own settings until it is attached to an account.
export function ContinueSetupLink({
  workspaceId,
  senderId,
  connectionId,
  children,
  ...button
}: ButtonProps & {
  workspaceId: string
  senderId: string
  connectionId: string | undefined
  target?: '_blank'
  rel?: string
  children: ReactNode
}) {
  if (connectionId === undefined) {
    return (
      <ButtonLink
        {...button}
        to={sendingProvidersRoute.to}
        params={{ workspaceId }}
        search={{ sender: senderId }}
      >
        {children}
      </ButtonLink>
    )
  }
  return (
    <ButtonLink {...button} to={accountRoute.to} params={{ workspaceId, connectionId }}>
      {children}
    </ButtonLink>
  )
}

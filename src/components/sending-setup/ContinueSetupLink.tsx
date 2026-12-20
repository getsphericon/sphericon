import type { ButtonProps } from '@mantine/core'
import type { ReactNode } from 'react'

import type { ConnectionResource, SiteIntegrationResource } from '../../generated/site/types.gen.ts'
import { ButtonLink } from '../RouterLink.tsx'
import { senderPageLink } from './senderLink.ts'

// Where a sender's setup is finished: the page of the account it sends through (a Built-in
// provider's sender has none, and leads to the Provider's page).
export function ContinueSetupLink({
  workspaceId,
  sender,
  connections,
  children,
  ...button
}: ButtonProps & {
  workspaceId: string
  sender: SiteIntegrationResource
  connections: ConnectionResource[]
  target?: '_blank'
  rel?: string
  children: ReactNode
}) {
  return (
    <ButtonLink {...button} {...senderPageLink(workspaceId, sender, connections)}>
      {children}
    </ButtonLink>
  )
}

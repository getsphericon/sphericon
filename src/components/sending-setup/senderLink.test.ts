import { expect, test } from 'vitest'

import {
  SHOPIFY_DATA_SOURCE,
  emailIntegration,
  genericEmailConfig,
  siteProvider,
  testId,
} from '../../test/payloads.ts'
import { connection } from '../../test/sendingProviders.ts'
import { connectionPageLink } from './senderLink.ts'

const account = connection(7, 'example')
const ownSender = emailIntegration(testId(1), 'Newsletter', {
  config: genericEmailConfig(account.id, 'news@example.com'),
})
const otherSender = emailIntegration(testId(2), 'Receipts', {
  config: genericEmailConfig(testId(8), 'receipts@example.com'),
})
const adAudiences = { minimumMembers: 100 }

const SENDING = {
  to: '/workspaces/$workspaceId/settings/sending-providers/$providerId/accounts/$accountId',
  params: { workspaceId: '101', providerId: 'example', accountId: account.id },
}
const INTEGRATION = {
  to: '/workspaces/$workspaceId/settings/integrations/$providerId/connections/$connectionId',
  params: { workspaceId: '101', providerId: 'example', connectionId: account.id },
}

// The server decides by the same rule (internal/domain/sending/stateless/connectionpage): a Notice
// leads where the frontend does.
test.each([
  {
    name: 'one that sends',
    provider: siteProvider({ capabilities: ['emailSend'] }),
    page: SENDING,
  },
  {
    name: 'one that sends, brings events and takes audiences',
    provider: siteProvider({
      capabilities: ['emailSend'],
      dataSource: SHOPIFY_DATA_SOURCE,
      adAudiences,
    }),
    page: SENDING,
  },
  {
    name: 'one that sends on a channel the app does not have',
    provider: siteProvider({ sends: true }),
    page: SENDING,
  },
  {
    name: 'a data source and ad platform',
    provider: siteProvider({ dataSource: SHOPIFY_DATA_SOURCE, adAudiences }),
    page: INTEGRATION,
  },
  { name: 'an ad platform', provider: siteProvider({ adAudiences }), page: INTEGRATION },
  { name: 'one with neither role', provider: siteProvider({}), page: INTEGRATION },
  { name: 'one not listed, with a sender', senders: [ownSender], page: SENDING },
  {
    name: 'one not listed, with no sender of its own',
    senders: [otherSender],
    page: INTEGRATION,
  },
])('an account of $name has its page by whether it sends', ({ provider, senders = [], page }) => {
  expect(connectionPageLink('101', account, { provider, senders })).toEqual(page)
})

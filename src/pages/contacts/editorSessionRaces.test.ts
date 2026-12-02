import { handleSiteContactsGet, handleSiteContactsUpdate } from '../../generated/site/msw.gen.ts'
import { siteContactsGet, siteContactsUpdate } from '../../generated/site/sdk.gen.ts'
import type { SiteContactResource } from '../../generated/site/types.gen.ts'
import { zSiteUpdateContactInput } from '../../generated/site/zod.gen.ts'
import { resourceEditorAdapter, withRevision } from '../../resources/resourceEditor.ts'
import {
  editorSessionRaces,
  resourceSessionRig,
  revisionedServer,
} from '../../test/editorSessionRaces.ts'
import { TIMESTAMPS, testId, NO_CONTACT_FIELDS } from '../../test/payloads.ts'
import { contactSchema } from './contactSchema.ts'

// The Contact's editor session, as its edit page assembles it (defineResource).
const adapter = resourceEditorAdapter({
  id: 'contactId',
  schema: contactSchema,
  update: withRevision(siteContactsUpdate),
  operations: {},
})
const PATH = { workspaceId: 'TestWs01', id: testId(7) }
const RESOURCE: SiteContactResource = {
  ...NO_CONTACT_FIELDS,
  id: testId(7),
  email: 'ada@example.com',
  firstName: 'Ada',
  tags: [],
  revision: 1,
  ...TIMESTAMPS,
}

const serve = revisionedServer({
  initial: RESOURCE,
  get: handleSiteContactsGet,
  update: handleSiteContactsUpdate,
  parse: (body) => zSiteUpdateContactInput.parse(body),
  merge: (server, { firstName }) => ({ ...server, ...(firstName !== undefined && { firstName }) }),
  elsewhere: { firstName: 'Saved elsewhere' },
})

async function stored() {
  const { data } = await siteContactsGet({ path: PATH, throwOnError: true })
  return data
}

const { races, conflicts } = resourceSessionRig(adapter, {
  path: PATH,
  resource: RESOURCE,
  stored,
})

editorSessionRaces(({ refuse }) =>
  races(serve({ refuse }).gate, {
    edit: (content) => ({ ...content, firstName: `${content.firstName} (edited)` }),
  }),
)
conflicts('firstName', serve)

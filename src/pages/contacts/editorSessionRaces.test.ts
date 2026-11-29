import { HttpResponse } from 'msw'

import { handleSiteContactsGet, handleSiteContactsUpdate } from '../../generated/site/msw.gen.ts'
import { siteContactsGet, siteContactsUpdate } from '../../generated/site/sdk.gen.ts'
import type { SiteContactResource } from '../../generated/site/types.gen.ts'
import { zSiteUpdateContactInput } from '../../generated/site/zod.gen.ts'
import { resourceEditorAdapter, withRevision } from '../../resources/resourceEditor.ts'
import { editorSessionRaces, resourceSessionRig } from '../../test/editorSessionRaces.ts'
import { TIMESTAMPS, testId, NO_CONTACT_FIELDS } from '../../test/payloads.ts'
import { problem } from '../../test/problem.ts'
import { requestGate } from '../../test/requestGate.ts'
import { worker } from '../../test/worker.ts'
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

// The server keeps what it is sent when the revision is the stored one and moves it by one; a
// stale revision is a 409 revision_changed and changes nothing (ADR 0119). `elsewhere` is another
// writer's save.
function serve({ refuse }: { refuse: boolean }) {
  const gate = requestGate()
  let server = RESOURCE
  const sent: number[] = []
  worker.use(
    handleSiteContactsGet(() => HttpResponse.json(server)),
    handleSiteContactsUpdate(async ({ request }) => {
      const { revision, firstName } = zSiteUpdateContactInput.parse(await request.json())
      sent.push(revision)
      await gate.hold()
      if (refuse) {
        return problem(422, 'Refused contact')
      }
      if (revision !== server.revision) {
        return problem(409, { title: 'Changed', code: 'revision_changed' })
      }
      server = {
        ...server,
        ...(firstName !== undefined && { firstName }),
        revision: server.revision + 1,
      }
      return HttpResponse.json(server)
    }),
  )
  return {
    gate,
    sent,
    elsewhere: () => {
      server = { ...server, firstName: 'Saved elsewhere', revision: server.revision + 1 }
      return server
    },
  }
}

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

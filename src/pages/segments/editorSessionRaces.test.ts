import { HttpResponse } from 'msw'

import { handleSiteSegmentsGet, handleSiteSegmentsUpdate } from '../../generated/site/msw.gen.ts'
import { siteSegmentsGet, siteSegmentsUpdate } from '../../generated/site/sdk.gen.ts'
import type { SiteSegmentResource } from '../../generated/site/types.gen.ts'
import { zUpdateSegmentInput } from '../../generated/site/zod.gen.ts'
import { resourceEditorAdapter, withRevision } from '../../resources/resourceEditor.ts'
import { editorSessionRaces, resourceSessionRig } from '../../test/editorSessionRaces.ts'
import { EMPTY_CONDITION, TIMESTAMPS, testId } from '../../test/payloads.ts'
import { problem } from '../../test/problem.ts'
import { requestGate } from '../../test/requestGate.ts'
import { worker } from '../../test/worker.ts'
import { segmentSchema } from './segmentSchema.ts'

// The Segment's editor session, as its edit page assembles it (defineResource).
const adapter = resourceEditorAdapter({
  id: 'segmentId',
  schema: segmentSchema,
  update: withRevision(siteSegmentsUpdate),
  operations: {},
})
const PATH = { workspaceId: 'TestWs01', id: testId(7) }
const RESOURCE: SiteSegmentResource = {
  id: testId(7),
  name: 'Pros',
  condition: EMPTY_CONDITION,
  archivedAt: null,
  authors: [],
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
    handleSiteSegmentsGet(() => HttpResponse.json(server)),
    handleSiteSegmentsUpdate(async ({ request }) => {
      const { revision, name, condition } = zUpdateSegmentInput.parse(await request.json())
      sent.push(revision)
      await gate.hold()
      if (refuse) {
        return problem(422, 'Refused segment')
      }
      if (revision !== server.revision) {
        return problem(409, { title: 'Changed', code: 'revision_changed' })
      }
      server = {
        ...server,
        name: (name ?? server.name).trim(),
        ...(condition && { condition }),
        revision: server.revision + 1,
      }
      return HttpResponse.json(server)
    }),
  )
  return {
    gate,
    sent,
    elsewhere: () => {
      server = { ...server, name: 'Saved elsewhere', revision: server.revision + 1 }
      return server
    },
  }
}

async function stored() {
  const { data } = await siteSegmentsGet({ path: PATH, throwOnError: true })
  return data
}

const rig = resourceSessionRig(adapter, { path: PATH, resource: RESOURCE, stored })

editorSessionRaces(
  ({ refuse }) =>
    rig.races(serve({ refuse }).gate, {
      edit: (content) => ({ ...content, name: `${content.name} (edited)` }),
    }),
  { operations: false },
)
rig.conflicts('name', serve)

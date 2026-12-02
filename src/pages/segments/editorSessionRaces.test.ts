import { handleSiteSegmentsGet, handleSiteSegmentsUpdate } from '../../generated/site/msw.gen.ts'
import { siteSegmentsGet, siteSegmentsUpdate } from '../../generated/site/sdk.gen.ts'
import type { SiteSegmentResource } from '../../generated/site/types.gen.ts'
import { zUpdateSegmentInput } from '../../generated/site/zod.gen.ts'
import { resourceEditorAdapter, withRevision } from '../../resources/resourceEditor.ts'
import {
  editorSessionRaces,
  resourceSessionRig,
  revisionedServer,
} from '../../test/editorSessionRaces.ts'
import { EMPTY_CONDITION, TIMESTAMPS, testId } from '../../test/payloads.ts'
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
const serve = revisionedServer({
  initial: RESOURCE,
  get: handleSiteSegmentsGet,
  update: handleSiteSegmentsUpdate,
  parse: (body) => zUpdateSegmentInput.parse(body),
  merge: (server, { name, condition }) => ({
    ...server,
    name: (name ?? server.name).trim(),
    ...(condition && { condition }),
  }),
  elsewhere: { name: 'Saved elsewhere' },
})

async function stored() {
  const { data } = await siteSegmentsGet({ path: PATH, throwOnError: true })
  return data
}

const rig = resourceSessionRig(adapter, { path: PATH, resource: RESOURCE, stored })

editorSessionRaces(({ refuse }) =>
  rig.races(serve({ refuse }).gate, {
    edit: (content) => ({ ...content, name: `${content.name} (edited)` }),
  }),
)
rig.conflicts('name', serve)

import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { waitFor } from 'xstate'

import {
  handleSiteRulesGet,
  handleSiteRulesPublish,
  handleSiteRulesRevert,
  handleSiteRulesUpdate,
} from '../../generated/site/msw.gen.ts'
import { siteRulesGet, siteRulesUpdate } from '../../generated/site/sdk.gen.ts'
import type { SiteRuleResource } from '../../generated/site/types.gen.ts'
import { zUpdateRuleInput } from '../../generated/site/zod.gen.ts'
import { resourceEditorAdapter, withRevision } from '../../resources/resourceEditor.ts'
import { editorSessionRaces, resourceSessionRig } from '../../test/editorSessionRaces.ts'
import { EMPTY_CONDITION, testId, TIMESTAMPS } from '../../test/payloads.ts'
import { problem } from '../../test/problem.ts'
import { requestGate } from '../../test/requestGate.ts'
import { worker } from '../../test/worker.ts'
import { editedRule, ruleOperations, ruleSchema } from './ruleEditor.ts'

type OperationEvent = { type: 'PUBLISH'; current: string } | { type: 'REVERT' }

// The Rule's editor session, as its edit page assembles it (defineResource).
const adapter = resourceEditorAdapter({
  id: 'ruleId',
  schema: ruleSchema,
  editedValues: editedRule,
  update: withRevision(siteRulesUpdate),
  operations: ruleOperations,
})
const PATH = { workspaceId: 'TestWs01', id: testId(7) }
// Published as version 1, with a draft above it.
const RESOURCE: SiteRuleResource = {
  id: testId(7),
  name: 'Tag signups',
  status: 'active',
  live: {
    number: 1,
    condition: EMPTY_CONDITION,
    triggerEvents: ['signed_up'],
    actions: [{ type: 'apply_tag', tag: 'live' }],
  },
  draft: {
    number: 2,
    condition: EMPTY_CONDITION,
    triggerEvents: ['signed_up'],
    actions: [{ type: 'apply_tag', tag: 'drafted' }],
  },
  revision: 1,
  ...TIMESTAMPS,
}

async function stored() {
  const { data } = await siteRulesGet({ path: PATH, throwOnError: true })
  return data
}

// The server keeps the draft it is sent, and normalizes the name it is sent: it trims it.
function serve({ refuse }: { refuse: boolean }) {
  const gate = requestGate()
  let server = RESOURCE
  worker.use(
    handleSiteRulesGet(() => HttpResponse.json(server)),
    handleSiteRulesUpdate(async ({ request }) => {
      const { name, ...definition } = zUpdateRuleInput.parse(await request.json())
      await gate.hold()
      if (refuse) {
        return problem(422, 'Refused definition')
      }
      server = {
        ...server,
        name: (name ?? server.name).trim(),
        draft: {
          number: server.draft?.number ?? 2,
          condition: definition.condition ?? EMPTY_CONDITION,
          triggerEvents: definition.triggerEvents ?? [],
          actions: definition.actions ?? [],
        },
        updatedAt: '2026-01-02T00:00:00Z',
      }
      return HttpResponse.json(server)
    }),
    handleSiteRulesPublish(() => {
      server = { ...server, live: server.draft, draft: null }
      return HttpResponse.json(server)
    }),
    handleSiteRulesRevert(() => {
      server = { ...server, draft: null }
      return HttpResponse.json(server)
    }),
  )
  return gate
}

const { startForm, capture, races } = resourceSessionRig(adapter, {
  path: PATH,
  resource: RESOURCE,
  stored,
})

editorSessionRaces(({ refuse }) =>
  races(serve({ refuse }), {
    edit: (content) => ({ ...content, name: `${content.name} (edited)` }),
    operations: (current): OperationEvent[] => [{ type: 'PUBLISH', current }, { type: 'REVERT' }],
  }),
)

test('a Save the form still holds takes the normalized response and leaves the form clean', async () => {
  const gate = serve({ refuse: false })
  gate.release()
  const form = startForm(RESOURCE)
  form.edit((content) => ({ ...content, name: '  Tag new signups  ' }))
  form.actor.send({ type: 'SAVE', submission: capture(form.read()) })
  const { context } = await waitFor(form.actor, (state) => state.matches('idle'))
  expect(form.read().name).toBe('Tag new signups')
  expect(adapter.fingerprint(form.read())).toBe(context.saved)
  expect(context.content.revision).toBe(1)
})

test('Revert replaces the form with the live version, which becomes the acknowledged content', async () => {
  serve({ refuse: false })
  const form = startForm(RESOURCE)
  form.actor.send({ type: 'REVERT' })
  const { context } = await waitFor(form.actor, (state) => state.matches('idle'))
  expect(form.read().actions).toEqual([{ type: 'apply_tag', tag: 'live' }])
  expect(adapter.fingerprint(form.read())).toBe(context.saved)
  expect(form.page.toasts).toEqual(['accepted REVERT'])
})

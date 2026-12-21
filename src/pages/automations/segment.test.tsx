import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import type {
  SegmentCondition,
  SegmentObservation,
  SiteAutomationResource,
  SiteSegmentResource,
  SiteUpdateAutomationInput,
  RevisionInput,
  SitePreviewSegmentInput,
} from '../../generated/site-orval/models.ts'
import {
  getSiteAutomationsGetUrl,
  getSiteAutomationsUpdateUrl,
  getSiteAutomationsReviewUrl,
  getSiteAutomationsPublishUrl,
} from '../../generated/site-orval/site-automations/site-automations.ts'
import {
  getSiteSegmentsGetMockHandler,
  getSiteSegmentsListMockHandler,
  getSiteSegmentVersionsGetMockHandler,
} from '../../generated/site-orval/site-segments/site-segments.msw.ts'
import { getSiteSegmentsPreviewUrl } from '../../generated/site-orval/site-segments/site-segments.ts'
import {
  draftAutomation,
  nodeButton,
  panelOf,
  renderEditor,
  save,
} from '../../test/automationEditor.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { EMPTY_PUBLICATION_REVIEW, page, testId, TIMESTAMPS } from '../../test/payloads.ts'

const EDITED: SiteSegmentResource = {
  id: testId(12),
  name: 'New audience',
  revision: 2,
  version: 1,
  condition: { kind: 'group', combinator: 'and', entries: [] },
  archivedAt: null,
  authors: [],
  ...TIMESTAMPS,
}

const NEWER: SiteSegmentResource = { ...EDITED, version: 2 }

const PINNED: SegmentCondition = {
  kind: 'group',
  combinator: 'and',
  entries: [{ kind: 'tag', name: 'buyers', operator: 'has' }],
}

function segmentTrigger(version: number | null, name = 'Live audience', latest = NEWER.version) {
  return {
    kind: 'segment' as const,
    segment: { id: EDITED.id, name, archivedAt: null, version: latest },
    segmentVersion: version,
    entryPolicy: 'once' as const,
    cooldownHours: 1,
  }
}

test('shows the pinned version with a newer-version mark and no refresh, and the draft follows the latest', async () => {
  const updates: SiteUpdateAutomationInput[] = []
  const previews: unknown[] = []
  const initial = draftAutomation([], { trigger: segmentTrigger(1) })
  const followed = draftAutomation([], { trigger: segmentTrigger(null, EDITED.name) })
  let stored: SiteAutomationResource = {
    ...initial,
    activityState: 'active',
    live: initial.draft,
    publicationDecision: 'nothingToPublish',
    draft: null,
  }
  const publications: unknown[] = []
  const { screen } = await renderEditor(
    stored,
    http.get<{ workspaceId: string; automationId: string }>(
      getSiteAutomationsGetUrl(':workspaceId', ':automationId'),
      () => HttpResponse.json(stored),
    ),
    http.put<{ workspaceId: string; automationId: string }, SiteUpdateAutomationInput>(
      getSiteAutomationsUpdateUrl(':workspaceId', ':automationId'),
      async ({ request }) => {
        updates.push(await request.json())
        stored = {
          ...stored,
          publicationDecision: 'publish',
          draft: followed.draft && { ...followed.draft, number: 2 },
          revision: 2,
        }
        return HttpResponse.json(stored)
      },
    ),
    http.get<{ workspaceId: string; automationId: string }>(
      getSiteAutomationsReviewUrl(':workspaceId', ':automationId'),
      () => HttpResponse.json({ ...EMPTY_PUBLICATION_REVIEW, revision: stored.revision }),
    ),
    http.post<{ workspaceId: string; automationId: string }, RevisionInput>(
      getSiteAutomationsPublishUrl(':workspaceId', ':automationId'),
      async ({ request }) => {
        publications.push(await request.json())
        stored = {
          ...stored,
          live: stored.draft && {
            ...stored.draft,
            trigger: segmentTrigger(NEWER.version, EDITED.name),
          },
          publicationDecision: 'nothingToPublish',
          draft: null,
          revision: 3,
          segmentObservation: { startedAt: TIMESTAMPS.updatedAt },
        }
        return HttpResponse.json(stored)
      },
    ),
    getSiteSegmentsGetMockHandler(NEWER),
    getSiteSegmentsListMockHandler(page([NEWER])),
    getSiteSegmentVersionsGetMockHandler({
      number: 1,
      condition: PINNED,
      author: null,
      createdAt: TIMESTAMPS.createdAt,
    }),
    http.post<{ workspaceId: string }, SitePreviewSegmentInput>(
      getSiteSegmentsPreviewUrl(':workspaceId'),
      async ({ request }) => {
        previews.push(await request.json())
        return HttpResponse.json({ count: 4, unknownEngagement: 0 })
      },
    ),
  )

  await nodeButton(screen, 'Trigger', 'Live audience').click()
  const trigger = panelOf(screen, 'Trigger')
  await expect
    .element(trigger.getByText('Observing version 1 of the segment, pinned at Publish'))
    .toBeVisible()
  await expect
    .element(
      trigger.getByText('The segment has a newer version (2). Publishing the draft adopts it.'),
    )
    .toBeVisible()
  await expect.element(trigger.getByRole('button', { name: /refresh/i })).not.toBeInTheDocument()
  await expectAccessible()
  await trigger.getByRole('button', { name: 'Preview segment' }).click()
  await expect.element(trigger.getByText(/4 matching contacts/)).toBeVisible()
  expect(previews).toEqual([{ condition: PINNED }])
  await save(screen)
  await expect
    .poll(() => updates)
    .toEqual([expect.objectContaining({ trigger: expect.objectContaining({ kind: 'segment' }) })])
  expect(JSON.stringify(updates)).not.toContain('refresh')
  await expect.element(screen.getByText('Unpublished changes')).toBeVisible()
  await expect
    .element(trigger.getByText('Follows the latest version of the segment; publishing pins it'))
    .toBeVisible()
  expect(publications).toEqual([])

  await screen.getByRole('button', { name: 'Publish' }).click()
  await screen
    .getByRole('dialog', { name: 'Publish this automation?' })
    .getByRole('button', { name: 'Publish' })
    .click()
  await expect.poll(() => publications).toEqual([{ revision: 2 }])
  await expect.element(screen.getByText('Live version 2')).toBeVisible()
  await expect
    .element(screen.getByText('Establishing the Segment baseline', { exact: false }))
    .toBeVisible()
})

test('selects a saved segment and names it by its current name after saving', async () => {
  const selected: SiteUpdateAutomationInput[] = []
  const reviewed = draftAutomation([], { trigger: segmentTrigger(null, EDITED.name) })
  const { screen } = await renderEditor(
    draftAutomation([]),
    getSiteSegmentsListMockHandler(page([EDITED])),
    getSiteSegmentsGetMockHandler(EDITED),
    http.put<{ workspaceId: string; automationId: string }, SiteUpdateAutomationInput>(
      getSiteAutomationsUpdateUrl(':workspaceId', ':automationId'),
      async ({ request }) => {
        selected.push(await request.json())
        return HttpResponse.json({ ...reviewed, revision: 2 })
      },
    ),
  )

  await nodeButton(screen, 'Trigger').click()
  const trigger = panelOf(screen, 'Trigger')
  await trigger.getByText('Segment entry', { exact: true }).click()
  await trigger.getByRole('combobox', { name: 'Segment', exact: true }).click()
  await screen.getByRole('option', { name: EDITED.name }).click()
  await save(screen)

  await expect
    .poll(() => selected)
    .toMatchObject([{ trigger: { kind: 'segment', segmentId: EDITED.id, entryPolicy: 'once' } }])
  await expect.element(nodeButton(screen, 'Trigger', EDITED.name)).toBeVisible()
})

const observationCases: {
  name: string
  observation: SegmentObservation
  announcement: string
}[] = [
  {
    name: 'initialization',
    observation: { startedAt: TIMESTAMPS.createdAt },
    announcement: 'Establishing the Segment baseline',
  },
  {
    name: 'a missed interval',
    observation: {
      startedAt: TIMESTAMPS.createdAt,
      observedAt: TIMESTAMPS.updatedAt,
      gapAt: TIMESTAMPS.updatedAt,
    },
    announcement: 'Segment observation reset after a gap',
  },
]

test.each(observationCases)(
  'shows $name for the live segment trigger',
  async ({ observation, announcement }) => {
    const draft = draftAutomation([], {
      trigger: segmentTrigger(1),
    })
    const { screen } = await renderEditor(
      {
        ...draft,
        activityState: 'active',
        live: draft.draft,
        publicationDecision: 'nothingToPublish',
        draft: null,
        segmentObservation: observation,
      },
      getSiteSegmentsGetMockHandler(EDITED),
      getSiteSegmentsListMockHandler(page([EDITED])),
    )
    await expect.element(screen.getByText(announcement, { exact: false })).toBeVisible()
  },
)

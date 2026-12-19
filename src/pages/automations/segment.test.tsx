import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import {
  handleSiteAutomationsGet,
  handleSiteAutomationsPublish,
  handleSiteAutomationsReview,
  handleSiteAutomationsUpdate,
  handleSiteSegmentsGet,
  handleSiteSegmentsList,
  handleSiteSegmentsPreview,
} from '../../generated/site/msw.gen.ts'
import type {
  SegmentCondition,
  SegmentObservation,
  SiteAutomationResource,
  SiteSegmentResource,
  SiteUpdateAutomationInput,
} from '../../generated/site/types.gen.ts'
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
  condition: { kind: 'group', combinator: 'and', entries: [] },
  archivedAt: null,
  authors: [],
  ...TIMESTAMPS,
}

const REVIEWED: SegmentCondition = {
  kind: 'group',
  combinator: 'and',
  entries: [{ kind: 'tag', name: 'buyers', operator: 'has' }],
}

test('keeps the live Segment copy until the refreshed draft is published', async () => {
  const updates: SiteUpdateAutomationInput[] = []
  const previews: unknown[] = []
  const initial = draftAutomation([], {
    trigger: {
      kind: 'segment',
      segmentId: EDITED.id,
      segmentName: 'Reviewed audience',
      segmentRevision: 1,
      condition: REVIEWED,
      entryPolicy: 'once',
      cooldownHours: 1,
    },
  })
  const revised = draftAutomation([], {
    trigger: {
      kind: 'segment',
      segmentId: EDITED.id,
      segmentName: EDITED.name,
      segmentRevision: EDITED.revision,
      condition: EDITED.condition,
      entryPolicy: 'once',
      cooldownHours: 1,
    },
  })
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
    handleSiteAutomationsGet(() => HttpResponse.json(stored)),
    handleSiteAutomationsUpdate(async ({ request }) => {
      updates.push(await request.json())
      stored = {
        ...stored,
        publicationDecision: 'publish',
        draft: revised.draft && { ...revised.draft, number: 2 },
        revision: 2,
      }
      return HttpResponse.json(stored)
    }),
    handleSiteAutomationsReview(() =>
      HttpResponse.json({ ...EMPTY_PUBLICATION_REVIEW, revision: stored.revision }),
    ),
    handleSiteAutomationsPublish(async ({ request }) => {
      publications.push(await request.json())
      stored = {
        ...stored,
        live: stored.draft,
        publicationDecision: 'nothingToPublish',
        draft: null,
        revision: 3,
        segmentObservation: { startedAt: TIMESTAMPS.updatedAt },
      }
      return HttpResponse.json(stored)
    }),
    handleSiteSegmentsGet({ body: EDITED }),
    handleSiteSegmentsList({ body: page([EDITED]) }),
    handleSiteSegmentsPreview(async ({ request }) => {
      previews.push(await request.json())
      return HttpResponse.json({ count: 4, unknownEngagement: 0 })
    }),
  )

  await nodeButton(screen, 'Trigger', 'Reviewed audience').click()
  const trigger = panelOf(screen, 'Trigger')
  await expect.element(trigger.getByText('The source segment has changed.')).toBeVisible()
  await expect
    .element(trigger.getByRole('button', { name: 'Refresh reviewed segment' }))
    .toBeVisible()
  await expectAccessible()
  await trigger.getByRole('button', { name: 'Preview segment' }).click()
  await expect.element(trigger.getByText(/4 matching contacts/)).toBeVisible()
  expect(previews).toEqual([{ condition: REVIEWED }])
  await trigger.getByRole('button', { name: 'Refresh reviewed segment' }).click()
  await save(screen)
  await expect
    .poll(() => updates)
    .toMatchObject([{ trigger: { kind: 'segment', segmentId: EDITED.id, refresh: true } }])
  await expect.element(nodeButton(screen, 'Trigger', EDITED.name)).toBeVisible()
  await expect.element(screen.getByText('Live version 1')).toBeVisible()
  await expect.element(screen.getByText('Unpublished changes')).toBeVisible()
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

test('selects a saved segment and displays its reviewed copy after saving', async () => {
  const selected: SiteUpdateAutomationInput[] = []
  const reviewed = draftAutomation([], {
    trigger: {
      kind: 'segment',
      segmentId: EDITED.id,
      segmentName: EDITED.name,
      segmentRevision: EDITED.revision,
      condition: EDITED.condition,
      entryPolicy: 'once',
      cooldownHours: 1,
    },
  })
  const { screen } = await renderEditor(
    draftAutomation([]),
    handleSiteSegmentsList({ body: page([EDITED]) }),
    handleSiteSegmentsGet({ body: EDITED }),
    handleSiteAutomationsUpdate(async ({ request }) => {
      selected.push(await request.json())
      return HttpResponse.json({ ...reviewed, revision: 2 })
    }),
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
      trigger: {
        kind: 'segment',
        segmentId: EDITED.id,
        segmentName: 'Reviewed audience',
        segmentRevision: 1,
        condition: REVIEWED,
        entryPolicy: 'once',
        cooldownHours: 1,
      },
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
      handleSiteSegmentsGet({ body: EDITED }),
      handleSiteSegmentsList({ body: page([EDITED]) }),
    )
    await expect.element(screen.getByText(announcement, { exact: false })).toBeVisible()
  },
)

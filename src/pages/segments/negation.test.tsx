import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import {
  handleSiteCustomFieldsList,
  handleSiteEventsActions,
  handleSiteSegmentsGet,
  handleSiteSegmentsUpdate,
  handleSiteSegmentUsesList,
} from '../../generated/site/msw.gen.ts'
import type {
  LineFilterNode,
  SegmentCondition,
  SegmentConditionNode,
  SiteSegmentResource,
} from '../../generated/site/types.gen.ts'
import { zSegmentConditionInput } from '../../generated/site/zod.gen.ts'
import { Route as editRoute } from '../../routes/workspaces/$workspaceId/segments/$segmentId/edit.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { and, eventActions, page, propertyIs, testId, TIMESTAMPS } from '../../test/payloads.ts'
import type { Screen } from '../../test/renderWithProviders.tsx'
import { appShell, renderApp } from '../../test/renderWithRouter.tsx'
import { revisioned } from '../../test/revisioned.ts'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'

const id = testId(7)
const { initialPath } = routeMount(editRoute, { workspaceId: '101', segmentId: id })

function segmentCondition(value: string, not: boolean): SegmentCondition {
  return {
    ...and<SegmentConditionNode>(
      {
        ...and<SegmentConditionNode>({
          kind: 'attribute',
          attribute: 'email',
          test: { kind: 'text', operator: 'contains', value },
        }),
        not,
      },
      { ...and<SegmentConditionNode>({ kind: 'tag', name: 'vip', operator: 'has' }), not: true },
    ),
    not: true,
  }
}

function orderCondition(value: string, not: boolean): SegmentCondition {
  return and<SegmentConditionNode>({
    kind: 'order',
    test: {
      measure: 'count',
      operator: 'atLeast',
      times: 1,
      line: {
        ...and<LineFilterNode>(
          { ...and<LineFilterNode>(propertyIs('sku', value)), not },
          { ...and<LineFilterNode>(propertyIs('category', 'accessories')), not: true },
        ),
        not: true,
      },
    },
  })
}

const editors = [
  {
    name: 'Segment',
    condition: segmentCondition,
    value: '@example.com',
    editedValue: '@example.org',
    open: (screen: Screen) => screen,
    save: saveSegment,
  },
  {
    name: 'Order line',
    condition: orderCondition,
    value: 'ABC',
    editedValue: 'DEF',
    open: async (screen: Screen) => {
      await screen.getByRole('button', { name: 'Lines (2 tests)' }).click()
      return screen.getByRole('dialog', { name: 'Orders with a line that matches' })
    },
    save: async (screen: Screen) => {
      await screen.getByRole('button', { name: 'Done' }).click()
      await saveSegment(screen)
    },
  },
]

async function saveSegment(screen: Screen) {
  await screen.getByRole('button', { name: 'Save' }).click()
  await expect.element(screen.getByText('Segment updated')).toBeVisible()
}

test.each(editors)(
  'keeps and clears a saved group negation in the $name editor',
  async (editor) => {
    const saved = revisioned<SiteSegmentResource>({
      id,
      name: 'Buyers',
      condition: editor.condition(editor.value, true),
      authors: [],
      archivedAt: null,
      revision: 1,
      version: 1,
      ...TIMESTAMPS,
    })
    worker.use(
      ...appShell(),
      handleSiteCustomFieldsList({ body: page([]) }),
      handleSiteEventsActions({ body: eventActions() }),
      handleSiteSegmentUsesList({ body: { items: [] } }),
      handleSiteSegmentsGet(() => HttpResponse.json(saved.current)),
      handleSiteSegmentsUpdate(async ({ request }) => {
        const body: { condition?: unknown } = await request.json()
        const condition = zSegmentConditionInput.parse(body.condition)
        return saved.write(() => ({ condition }))
      }),
    )

    const open = async () => {
      const { screen } = await renderApp(initialPath)
      const controls = await editor.open(screen)
      const negations = controls.getByRole('switch', { name: 'Negate group' })
      return {
        screen,
        value: controls.getByRole('textbox', { name: 'Value', exact: true }).first(),
        outer: negations.nth(0),
        nested: negations.nth(1),
        sibling: negations.nth(2),
      }
    }

    const first = await open()
    await expect.element(first.value).toHaveValue(editor.value)
    await expect.element(first.outer).toBeChecked()
    await expect.element(first.nested).toBeChecked()
    await expect.element(first.sibling).toBeChecked()
    await expectAccessible()
    await first.value.fill(editor.editedValue)
    await editor.save(first.screen)
    expect(saved.current.condition).toEqual(editor.condition(editor.editedValue, true))
    await first.screen.unmount()

    const second = await open()
    await expect.element(second.value).toHaveValue(editor.editedValue)
    await expect.element(second.nested).toBeChecked()
    await second.nested.click()
    await expect.element(second.nested).not.toBeChecked()
    await expect.element(second.sibling).toBeChecked()
    await editor.save(second.screen)
    expect(saved.current.condition).toEqual(editor.condition(editor.editedValue, false))
    await second.screen.unmount()

    const reopened = await open()
    await expect.element(reopened.value).toHaveValue(editor.editedValue)
    await expect.element(reopened.outer).toBeChecked()
    await expect.element(reopened.nested).not.toBeChecked()
    await expect.element(reopened.sibling).toBeChecked()
  },
)

import { Button } from '@mantine/core'
import { expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import {
  handleSiteCustomFieldsList,
  handleSiteEventsActions,
  handleSiteEventsList,
  handleSiteRulesDryRun,
  handleSiteRulesGet,
  handleSiteRulesUpdate,
} from '../../generated/site/msw.gen.ts'
import type { SiteEventResource, SiteRuleResource } from '../../generated/site/types.gen.ts'
import { useSchemaForm } from '../../resources/schemaForm.ts'
import { Route as rulesEditRoute } from '../../routes/workspaces/$workspaceId/rules/$ruleId/edit.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { EMPTY_CONDITION, eventActions, page, testId, TIMESTAMPS } from '../../test/payloads.ts'
import { problem } from '../../test/problem.ts'
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { RuleEditPage } from './resource.tsx'
import { editedRule, ruleSchema } from './ruleEditor.ts'
import { RuleForm } from './RuleForm.tsx'

const EDIT_ROUTE = routeMount(rulesEditRoute, { workspaceId: '101', ruleId: testId(7) })

const STORED: SiteRuleResource = {
  activatedAt: null,
  discardedAt: null,
  id: testId(7),
  name: 'Tag signups',
  status: 'inactive',
  live: null,
  draft: {
    number: 1,
    condition: EMPTY_CONDITION,
    triggerEvents: ['signed_up'],
    actions: [{ type: 'apply_tag', tag: 'new' }],
  },
  revision: 1,
  ...TIMESTAMPS,
}

const SIGNED_UP: SiteEventResource = {
  email: null,
  properties: null,
  contactId: null,
  emailSubject: null,
  tag: null,
  customField: null,
  automation: null,
  broadcast: null,
  id: testId(55),
  subjectId: 's',
  action: 'signed_up',
  occurredAt: '2026-01-02T00:00:00Z',
  createdAt: '2026-01-02T00:00:00Z',
}

const HTTP_ID = '01J00000000000000000000001'

function serve(rule: SiteRuleResource, events: SiteEventResource[] = []) {
  worker.use(
    handleSiteEventsActions({
      body: eventActions(['signed_up', 'purchased']),
    }),
    handleSiteCustomFieldsList({ body: page([]) }),
    handleSiteEventsList({ body: page(events) }),
    handleSiteRulesGet({ body: rule }),
  )
}

test('a dry run that would not fire says why and lists no actions', async () => {
  serve(STORED, [SIGNED_UP])
  worker.use(handleSiteRulesDryRun({ body: { outcome: 'not_triggered', actions: [] } }))

  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)
  await screen.getByRole('combobox', { name: 'Event' }).click()
  await screen.getByRole('option', { name: /signed_up/ }).click()
  await screen.getByRole('button', { name: 'Try the rule' }).click()

  await expect
    .element(screen.getByText('Would not fire: the event is not one of the trigger events'))
    .toBeInTheDocument()
  await expectAccessible()
  await expect.element(screen.getByRole('listitem')).not.toBeInTheDocument()
})

test('a failed dry run shows the problem', async () => {
  serve(STORED, [SIGNED_UP])
  worker.use(handleSiteRulesDryRun(() => problem(404, { detail: 'event not found' })))

  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)
  await screen.getByRole('combobox', { name: 'Event' }).click()
  await screen.getByRole('option', { name: /signed_up/ }).click()
  await screen.getByRole('button', { name: 'Try the rule' }).click()

  await expect.element(screen.getByText('Failed to try the rule')).toBeInTheDocument()
  await expect.element(screen.getByText('event not found')).toBeInTheDocument()
})

test('removing the last trigger event is refused before anything is sent', async () => {
  const bodies: unknown[] = []
  serve(STORED)
  worker.use(handleSiteRulesUpdate(recording(bodies, STORED)))

  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)
  await expect.element(screen.getByLabelText('Name', { exact: false })).toHaveValue('Tag signups')
  await screen.getByRole('combobox', { name: 'Trigger events' }).click()
  await userEvent.keyboard('{Backspace}')
  // Leaving the field shows its error, which moves the button down: a click must not chase it.
  await userEvent.tab()
  await expect.element(screen.getByText('This field is required')).toBeInTheDocument()
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect.element(screen.getByRole('combobox', { name: 'Trigger events' })).toHaveFocus()
  expect(bodies).toEqual([])
})

test('switching an action to a URL call shows its fields and saves the headers kept', async () => {
  const bodies: unknown[] = []
  serve(STORED)
  worker.use(handleSiteRulesUpdate(recording(bodies, STORED)))

  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)
  await expect.element(screen.getByLabelText('Tag')).toHaveValue('new')
  await screen.getByRole('combobox', { name: 'Action' }).click()
  await screen.getByRole('option', { name: 'Call a URL' }).click()

  await screen.getByLabelText('URL', { exact: true }).fill('https://hooks.example.com/a')
  await screen.getByRole('button', { name: 'Add header' }).click()
  await screen.getByLabelText('Header name').fill('X-One')
  await screen.getByLabelText('Header value').fill('1')
  await screen.getByRole('button', { name: 'Add header' }).click()
  // The header rows are identical and unnamed: the second is the one just added.
  await screen.getByLabelText('Header name').nth(1).fill('X-Two')
  await screen.getByRole('button', { name: 'Remove header' }).nth(1).click()
  await screen.getByLabelText('Request body').fill('{"a":1}')
  await screen.getByRole('button', { name: 'Save' }).click()

  await expect
    .poll(() => bodies)
    .toMatchObject([
      {
        actions: [
          {
            type: 'http',
            url: 'https://hooks.example.com/a',
            headers: [{ name: 'X-One', value: '1' }],
            body: '{"a":1}',
          },
        ],
      },
    ])
})

test('the add header button disappears at the limit of five headers', async () => {
  serve({
    ...STORED,
    draft: {
      number: 1,
      condition: EMPTY_CONDITION,
      triggerEvents: ['signed_up'],
      actions: [
        { type: 'http', id: HTTP_ID, headers: ['a', 'b', 'c', 'd', 'e'].map((name) => ({ name })) },
      ],
    },
  })

  const { screen } = await renderWithRouter(<RuleEditPage />, EDIT_ROUTE)

  await expect
    .poll(() =>
      screen
        .getByLabelText('Header name')
        .elements()
        .filter((field) => field instanceof HTMLInputElement)
        .map((field) => field.value),
    )
    .toEqual(['a', 'b', 'c', 'd', 'e'])
  await expect.element(screen.getByRole('button', { name: 'Add header' })).not.toBeInTheDocument()
})

const refuseLabel = 'Refuse'

// RefusedRuleForm is the rule form over a stored rule, with a button that hands it a refusal
// naming fields, the way a page places a server's refusal on its form.
function RefusedRuleForm({ rule, refusal }: { rule: SiteRuleResource; refusal: unknown }) {
  const form = useSchemaForm(ruleSchema.update, ruleSchema.toValues(editedRule(rule)))
  return (
    <>
      <RuleForm form={form} isPending={false} onSubmit={() => undefined} />
      <Button
        onClick={() => {
          form.showFieldErrors(refusal)
        }}
      >
        {refuseLabel}
      </Button>
    </>
  )
}

test("a refusal of an action's fields shows under them and focuses the first", async () => {
  const rule: SiteRuleResource = {
    ...STORED,
    draft: {
      number: 1,
      condition: EMPTY_CONDITION,
      triggerEvents: ['signed_up'],
      actions: [
        { type: 'apply_tag', tag: 'new' },
        { type: 'http', id: HTTP_ID, headers: [{ name: 'X-One' }] },
      ],
    },
  }
  serve(rule)
  const refusal = {
    status: 422,
    errors: {
      'actions[0].tag': ['Tag is too long.'],
      'actions[1].headers[0].name': ['Header name is not valid.'],
    },
  }

  const { screen } = await renderWithRouter(
    <RefusedRuleForm rule={rule} refusal={refusal} />,
    EDIT_ROUTE,
  )
  await screen.getByRole('button', { name: refuseLabel }).click()

  await expect.element(screen.getByLabelText('Tag')).toHaveAccessibleDescription('Tag is too long.')
  await expect.element(screen.getByLabelText('Tag')).toHaveFocus()
  await expect
    .element(screen.getByLabelText('Header name'))
    .toHaveAccessibleDescription('Header name is not valid.')
})

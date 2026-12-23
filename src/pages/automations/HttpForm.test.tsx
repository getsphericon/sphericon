import { http } from 'msw'
import { beforeEach, expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import type { DryRunHttpStepInput } from '../../generated/site-orval/models.ts'
import { getSiteAutomationsCreateHttpStepPreviewMockHandler } from '../../generated/site-orval/site-automations/site-automations.msw.ts'
import { getSiteAutomationsCreateHttpStepPreviewUrl } from '../../generated/site-orval/site-automations/site-automations.ts'
import { getSiteContactsListMockHandler } from '../../generated/site-orval/site-contacts/site-contacts.msw.ts'
import { AUTOMATION_EDIT } from '../../test/automationEditor.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import {
  stepId,
  testId,
  TIMESTAMPS,
  NO_CHANNEL_STATES,
  NO_CONTACT_FIELDS,
  page,
} from '../../test/payloads.ts'
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { automationTags } from '../../utils/mergeTags.ts'
import type { StepDrafts } from './definition.ts'
import { HttpForm } from './StepForms.tsx'

type StepData = StepDrafts['http']

const NEW: StepData = {
  stored: false,
  name: 'notify',
  url: '',
  headers: [],
  body: '{}',
  secret: '',
}

// The HTTP step's form as the side panel renders it, over the draft the flow holds.
function StepField({ data, onChange }: { data: StepData; onChange?: (data: StepData) => void }) {
  return (
    <HttpForm
      step={{ id: stepId(11), kind: 'http', draft: data }}
      onEdit={(step) => onChange?.(step.draft)}
      bound={automationTags([], [])}
      storedName={undefined}
    />
  )
}

// The list of one Contact of the id, without an email unless the fields give one.
function contactList(id: string, fields: { email?: string } = {}) {
  return getSiteContactsListMockHandler(
    page([
      {
        ...NO_CONTACT_FIELDS,
        ...NO_CHANNEL_STATES,
        id,
        ...fields,
        tags: [],
        revision: 1,
        ...TIMESTAMPS,
      },
    ]),
  )
}

const contacts = contactList(testId(11), { email: 'alice@example.com' })

// The dry run under the body offers the Workspace's Contacts.
beforeEach(() => {
  worker.use(contacts)
})

// Renders the new Step's form and keeps what it was last edited to.
async function renderEditable() {
  let latest = NEW
  const { screen } = await renderWithRouter(
    <StepField
      data={latest}
      onChange={(next) => {
        latest = next
      }}
    />,
    AUTOMATION_EDIT,
  )
  return { screen, latest: () => latest }
}

test('headers are rows: added, edited and removed, at most five', async () => {
  const { screen, latest } = await renderEditable()

  await screen.getByRole('button', { name: 'Add header' }).click()
  await screen.getByLabelText('Header name').fill('Authorization')
  await screen.getByLabelText('Header value').fill('Bearer x')
  await expect.poll(() => latest().headers).toEqual([{ name: 'Authorization', value: 'Bearer x' }])
  await expectAccessible()

  const addHeader = screen.getByRole('button', { name: 'Add header' })
  const names = ['X-Region', 'X-Contact', 'X-Campaign', 'X-Source']
  // Adds a header and names it, in the row of its place.
  const addNamedHeader = async (row: string, name: string) => {
    await addHeader.click()
    await screen.getByRole('group', { name: row }).getByLabelText('Header name').fill(name)
  }
  await addNamedHeader('Header 2', 'X-Region')
  await addNamedHeader('Header 3', 'X-Contact')
  await addNamedHeader('Header 4', 'X-Campaign')
  await addNamedHeader('Header 5', 'X-Source')
  // At the limit Add stays in view and adds nothing.
  await expect.element(addHeader).toHaveAttribute('aria-disabled', 'true')
  addHeader.element().focus()
  await userEvent.keyboard('{Enter}')
  await expect.element(screen.getByRole('group', { name: 'Header 6' })).not.toBeInTheDocument()
  // The first row is Authorization's.
  await screen
    .getByRole('group', { name: 'Header 1' })
    .getByRole('button', { name: 'Remove header' })
    .click()
  await expect.poll(() => latest().headers).toEqual(names.map((name) => ({ name, value: '' })))
})

test('removing the last header by keyboard keeps the focus in the list', async () => {
  const { screen } = await renderEditable()
  const addHeader = screen.getByRole('button', { name: 'Add header' })
  await addHeader.click()
  await addHeader.click()
  const removeOf = (header: string) =>
    screen.getByRole('group', { name: header }).getByRole('button', { name: 'Remove header' })
  const second = removeOf('Header 2')
  await expect.element(second).toBeVisible()

  second.element().focus()
  await userEvent.keyboard('{Enter}')
  await expect.element(second).not.toBeInTheDocument()
  await expect.element(removeOf('Header 1')).toHaveFocus()

  await userEvent.keyboard('{Enter}')
  await expect.element(removeOf('Header 1')).not.toBeInTheDocument()
  await expect.element(addHeader).toHaveFocus()
})

test('a dry run renders the body being edited for a contact, sending nothing', async () => {
  const asked: unknown[] = []
  worker.use(
    http.post<{ workspaceId: string }, DryRunHttpStepInput>(
      getSiteAutomationsCreateHttpStepPreviewUrl(':workspaceId'),
      recording(asked, { body: '{"email":"alice@example.com"}' }),
    ),
  )
  const { screen } = await renderWithRouter(
    <StepField data={{ ...NEW, body: '{"email":"{{ email }}"}' }} />,
    AUTOMATION_EDIT,
  )

  await screen.getByRole('combobox', { name: 'Render for contact' }).click()
  await screen.getByRole('option', { name: 'alice@example.com' }).click()
  await screen.getByRole('button', { name: 'Dry run' }).click()

  await expect.element(screen.getByText('{"email":"alice@example.com"}')).toBeInTheDocument()
  expect(asked).toEqual([{ body: '{"email":"{{ email }}"}', contactId: testId(11) }])
})

test('a contact without an email is offered by its id, and a dry run says why it refused the body or failed', async () => {
  worker.use(
    contactList(testId(12)),
    getSiteAutomationsCreateHttpStepPreviewMockHandler({
      errorKind: 'invalid_body',
      detail: 'the body is not valid JSON',
    }),
  )
  const { screen } = await renderWithRouter(
    <StepField data={{ ...NEW, body: '{' }} />,
    AUTOMATION_EDIT,
  )

  await screen.getByRole('combobox', { name: 'Render for contact' }).click()
  await screen.getByRole('option', { name: testId(12) }).click()
  await screen.getByRole('button', { name: 'Dry run' }).click()

  await expect.element(screen.getByText('The body is not valid')).toBeInTheDocument()
  await expect.element(screen.getByText('the body is not valid JSON')).toBeInTheDocument()

  worker.use(
    http.post<{ workspaceId: string }, DryRunHttpStepInput>(
      getSiteAutomationsCreateHttpStepPreviewUrl(':workspaceId'),
      () => siteRefusal(500, { fields: {}, form: 'renderer down' }),
    ),
  )
  await screen.getByRole('button', { name: 'Dry run' }).click()

  await expect.element(screen.getByText('Dry run failed')).toBeInTheDocument()
  await expect.element(screen.getByText('renderer down')).toBeInTheDocument()
})

// The dry run's Contact is a small form of its own: none chosen is required, and nothing is sent;
// a refusal of the Contact shows under it.
test('a dry run with no contact chosen says one is needed, and a refusal of it shows under it', async () => {
  const asked: unknown[] = []
  worker.use(
    http.post<{ workspaceId: string }, DryRunHttpStepInput>(
      getSiteAutomationsCreateHttpStepPreviewUrl(':workspaceId'),
      async ({ request }) => {
        asked.push(await request.json())
        return siteRefusal(400, { fields: { contactId: 'the contact is no longer stored' } })
      },
    ),
  )
  const { screen } = await renderWithRouter(<StepField data={NEW} />, AUTOMATION_EDIT)

  await screen.getByRole('button', { name: 'Dry run' }).click()

  await expect
    .element(screen.getByRole('combobox', { name: 'Render for contact' }))
    .toHaveAccessibleDescription('This field is required')
  expect(asked).toEqual([])
  await screen.getByRole('combobox', { name: 'Render for contact' }).click()
  await screen.getByRole('option', { name: 'alice@example.com' }).click()
  await screen.getByRole('button', { name: 'Dry run' }).click()

  await expect
    .element(screen.getByRole('combobox', { name: 'Render for contact' }))
    .toHaveAccessibleDescription('the contact is no longer stored')
  expect(asked).toEqual([{ body: '{}', contactId: testId(11) }])
})

test('the signing secret is typed masked', async () => {
  const { screen, latest } = await renderEditable()

  const secret = screen.getByLabelText('Signing secret')
  await expect.element(secret).toHaveAttribute('type', 'password')
  await secret.fill('a-signing-secret')
  await expect.poll(() => latest().secret).toBe('a-signing-secret')
})

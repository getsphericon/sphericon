import { http } from 'msw'
import { beforeEach, expect, test } from 'vitest'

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

const contacts = getSiteContactsListMockHandler({
  items: [
    {
      ...NO_CONTACT_FIELDS,
      ...NO_CHANNEL_STATES,
      id: testId(11),
      email: 'alice@example.com',
      tags: [],
      revision: 1,
      ...TIMESTAMPS,
    },
  ],
  page: 1,
  pageSize: 50,
  totalItems: 1,
  totalPages: 1,
})

// The dry run under the body offers the Workspace's Contacts.
beforeEach(() => {
  worker.use(contacts)
})

test('headers are rows: added, edited and removed, at most five', async () => {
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

  await screen.getByRole('button', { name: 'Add header' }).click()
  await screen.getByLabelText('Header name').fill('Authorization')
  await screen.getByLabelText('Header value').fill('Bearer x')
  await expect.poll(() => latest.headers).toEqual([{ name: 'Authorization', value: 'Bearer x' }])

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
  await expect.element(screen.getByRole('button', { name: 'Add header' })).not.toBeInTheDocument()
  // The first row is Authorization's.
  await screen
    .getByRole('group', { name: 'Header 1' })
    .getByRole('button', { name: 'Remove header' })
    .click()
  await expect.poll(() => latest.headers).toEqual(names.map((name) => ({ name, value: '' })))
})

test('a header of a stored step shows its name and keeps its value when left empty', async () => {
  const { screen } = await renderWithRouter(
    <StepField data={{ ...NEW, stored: true, headers: [{ name: 'X-Key', value: '' }] }} />,
    AUTOMATION_EDIT,
  )

  await expect.element(screen.getByLabelText('Header name')).toHaveValue('X-Key')
  await expectAccessible()
  await expect.element(screen.getByText('Stored. Leave empty to keep it.')).toBeInTheDocument()
})

test('a dry run renders the body being edited for a contact, sending nothing', async () => {
  const asked: unknown[] = []
  worker.use(
    contacts,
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
    getSiteContactsListMockHandler({
      items: [
        {
          ...NO_CONTACT_FIELDS,
          ...NO_CHANNEL_STATES,
          id: testId(12),
          tags: [],
          revision: 1,
          ...TIMESTAMPS,
        },
      ],
      page: 1,
      pageSize: 50,
      totalItems: 1,
      totalPages: 1,
    }),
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

  const secret = screen.getByLabelText('Signing secret')
  await expect.element(secret).toHaveAttribute('type', 'password')
  await secret.fill('a-signing-secret')
  await expect.poll(() => latest.secret).toBe('a-signing-secret')
})

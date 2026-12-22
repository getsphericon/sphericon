import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import type {
  ContactImportMappingInput,
  SiteContactImportPreview,
} from '../../generated/site-orval/models.ts'
import { getSiteContactImportsPreviewMockHandler } from '../../generated/site-orval/site-contact-imports/site-contact-imports.msw.ts'
import {
  getSiteContactImportsGetUrl,
  getSiteContactImportsSaveMappingUrl,
  getSiteContactImportsRunUrl,
  getSiteContactImportsPreviewUrl,
} from '../../generated/site-orval/site-contact-imports/site-contact-imports.ts'
import { getSiteCustomFieldsListMockHandler } from '../../generated/site-orval/site-custom-fields/site-custom-fields.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as importPageRoute } from '../../routes/workspaces/$workspaceId/contacts_/imports/$importId.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { contactImport, page, testId, workspace } from '../../test/payloads.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { siteFields, siteRefusal } from '../../test/siteRefusal.ts'
import { worker } from '../../test/worker.ts'
import { ContactImportPage } from './importPage.tsx'

// An uploaded file of an email, a birthday whose format its sample left open and a status column.
const UPLOADED = contactImport({
  header: ['email', 'born', 'status'],
  rows: 2,
  mapping: {
    columns: [
      { kind: 'key', key: 'email' },
      { kind: 'attribute', attribute: 'birthday', dateFormat: null },
      { kind: 'ignore' },
    ],
    tag: 'Imported 2026-11-27',
  },
})

// The preview of the file: a row written with a warning, one written without a value and one refused.
const PREVIEW: SiteContactImportPreview = {
  rows: [
    {
      row: 1,
      cells: ['ann@example.com', '03/04/1990', ''],
      refusal: null,
      dropped: [],
      warnings: ['role_email'],
    },
    {
      row: 2,
      cells: ['bob@example.com', '31/31/1990'],
      refusal: null,
      dropped: [{ column: 1, reason: 'notDate', message: 'born: not a date in dd/mm/yyyy' }],
      warnings: [],
    },
    {
      row: 3,
      cells: ['', '', ''],
      refusal: { column: null, reason: 'noKey', message: 'no subject ID, email or phone' },
      dropped: [],
      warnings: [],
    },
  ],
  totalRows: 3,
  rowsWithoutKey: 1,
  malformedRows: 0,
  distinctTags: 1,
  newCustomFields: 0,
  optOuts: 0,
  suppressions: 0,
}

// The page of the uploaded import for an Owner, the saves it sends collected in sent. A save is
// refused with the problem's errors refuse gives for its body, else it answers the import with the
// mapping it saved; as the server does, a birthday without its format is refused under the format.
async function renderMapping(
  sent: ContactImportMappingInput[],
  refuse: (body: ContactImportMappingInput) => Record<string, string[]> | undefined = () =>
    undefined,
  uploaded = UPLOADED,
) {
  let stored = uploaded
  worker.use(
    getSiteWorkspacesListMockHandler([
      workspace({
        permissions: ['contacts:import', 'custom_fields:manage', 'suppressions:manage'],
      }),
    ]),
    http.get<{ workspaceId: string; importId: string }>(
      getSiteContactImportsGetUrl(':workspaceId', ':importId'),
      () => HttpResponse.json(stored),
    ),
    getSiteCustomFieldsListMockHandler(page([])),
    http.put<{ workspaceId: string; importId: string }, ContactImportMappingInput>(
      getSiteContactImportsSaveMappingUrl(':workspaceId', ':importId'),
      async ({ request }) => {
        const body = await request.json()
        sent.push(body)
        const birthday = body.columns[1]
        const errors =
          birthday?.kind === 'attribute' &&
          birthday.attribute === 'birthday' &&
          birthday.dateFormat === null
            ? { 'columns[1].dateFormat': ['Choose the date format.'] }
            : refuse(body)
        if (errors !== undefined) {
          return siteRefusal(400, { fields: siteFields(errors) })
        }
        stored = { ...stored, progressState: 'ready', mapping: body }
        return HttpResponse.json(stored)
      },
    ),
    getSiteContactImportsPreviewMockHandler(PREVIEW),
  )
  return renderWithRouter(
    <ContactImportPage />,
    routeMount(importPageRoute, { workspaceId: '101', importId: testId(7) }),
  )
}

test('resolves columns by position and runs only after saving all decisions', async () => {
  const sent: ContactImportMappingInput[] = []
  const uploaded = contactImport({
    header: ['email', 'born', 'status', 'status', ''],
    mapping: {
      columns: [
        { kind: 'key', key: 'email' },
        { kind: 'undecided' },
        { kind: 'undecided' },
        { kind: 'undecided' },
        { kind: 'undecided' },
      ],
    },
  })
  const { screen } = await renderMapping(sent, undefined, uploaded)
  const run = screen.getByRole('button', { name: 'Run import' })
  const save = screen.getByRole('button', { name: 'Save and preview' })
  const born = screen.getByRole('row', { name: /2\. born/ })
  const status = screen.getByRole('row', { name: /3\. status/ })

  await expect.element(born.getByText('Undecided')).toBeVisible()
  await expect.element(born.getByText('03/04/1990')).toBeVisible()
  await expect.element(screen.getByRole('heading', { name: 'Preview' })).toBeVisible()
  await expect.element(save).toBeEnabled()
  await expect.element(run).toBeDisabled()
  await expectAccessible()

  await born.getByRole('combobox', { name: 'What born imports as' }).click()
  await screen.getByRole('option', { name: 'First name', exact: true }).click()
  await status.getByRole('combobox', { name: 'What 3. status imports as' }).click()
  await screen.getByRole('option', { name: 'Skip column', exact: true }).click()
  await expect.element(status.getByText('Skipped')).toBeVisible()
  await expect
    .element(screen.getByRole('row', { name: /4\. status/ }).getByText('Undecided'))
    .toBeVisible()
  await screen.getByRole('button', { name: 'Skip all undecided columns' }).click()
  await expect.element(born.getByText('Mapped')).toBeVisible()
  await expect.element(status.getByText('Skipped')).toBeVisible()
  await expect.element(run).toBeDisabled()
  await save.click()
  await expect
    .poll(() => sent[0]?.columns)
    .toEqual([
      { kind: 'key', key: 'email' },
      { kind: 'attribute', attribute: 'firstName', dateFormat: null },
      { kind: 'ignore' },
      { kind: 'ignore' },
      { kind: 'ignore' },
    ])
  await expect.element(run).toBeEnabled()

  await status.getByRole('combobox', { name: 'What 3. status imports as' }).click()
  await screen.getByRole('option', { name: 'Tags', exact: true }).click()
  await expect.element(run).toBeDisabled()
  await expect.element(born.getByText('03/04/1990')).toBeVisible()
})

// A date column without its format is refused under its format on save, and the import cannot run;
// once the Member chooses one the mapping saves, its preview shows and the import may run.
test('a date column without a format is refused under it, and the import runs once one is chosen', async () => {
  const sent: ContactImportMappingInput[] = []
  const { screen } = await renderMapping(sent)

  await expect.element(screen.getByRole('button', { name: 'Run import' })).toBeDisabled()
  await expectAccessible()
  await screen.getByRole('button', { name: 'Save and preview' }).click()

  await expect.element(screen.getByText('Choose the date format.')).toBeVisible()
  await expect.element(screen.getByText('Could not save the mapping')).not.toBeInTheDocument()
  await expect.element(screen.getByRole('button', { name: 'Run import' })).toBeDisabled()
  await screen.getByRole('combobox', { name: 'Date format of born' }).click()
  await screen.getByRole('option', { name: 'dd/mm/yyyy' }).click()
  await screen.getByRole('button', { name: 'Save and preview' }).click()

  await expect
    .poll(() => sent[1]?.columns[1])
    .toEqual({ kind: 'attribute', attribute: 'birthday', dateFormat: 'dd/mm/yyyy' })
  await expect
    .element(screen.getByRole('cell', { name: 'ann@example.com', exact: true }))
    .toBeVisible()
  await expect
    .element(screen.getByText('The address looks like a disposable or a role address'))
    .toBeVisible()
  await expect.element(screen.getByText('born: not a date in dd/mm/yyyy')).toBeVisible()
  await expect.element(screen.getByText('no subject ID, email or phone')).toBeVisible()
  await expect.element(screen.getByRole('button', { name: 'Run import' })).toBeEnabled()
})

// A save the server refuses for one column shows its message under that column, not in an alert.
test('a save refused for a column shows the refusal under the column', async () => {
  const sent: ContactImportMappingInput[] = []
  const { screen } = await renderMapping(sent, () => ({
    'columns[2]': ['Two columns write the same value.'],
  }))
  await screen.getByRole('combobox', { name: 'Date format of born' }).click()
  await screen.getByRole('option', { name: 'dd/mm/yyyy' }).click()

  await screen.getByRole('button', { name: 'Save and preview' }).click()

  await expect.element(screen.getByText('Two columns write the same value.')).toBeVisible()
  await expect.element(screen.getByText('Could not save the mapping')).not.toBeInTheDocument()
  await screen.getByRole('combobox', { name: 'What status imports as' }).click()
  await screen.getByRole('option', { name: 'Tags' }).click()

  await expect
    .element(screen.getByText('Two columns write the same value.'))
    .not.toBeInTheDocument()
})

// A column turned into another kind starts with that kind's settings: a refusal column on
// Telegram turned into a consent column is on email, a Channel consent has, and a consent needs
// its values before it is sent.
test('a refusal column on Telegram turned into consent starts on email', async () => {
  const sent: ContactImportMappingInput[] = []
  const { screen } = await renderMapping(sent)
  await screen.getByRole('combobox', { name: 'What status imports as' }).click()
  await screen.getByRole('option', { name: 'Refusal (unsubscribe, bounce)' }).click()
  await screen.getByRole('combobox', { name: 'Channel of status' }).click()
  await screen.getByRole('option', { name: 'Telegram' }).click()
  await screen.getByRole('combobox', { name: 'What status imports as' }).click()
  await screen.getByRole('option', { name: 'Consent', exact: true }).click()

  await expect
    .element(screen.getByRole('combobox', { name: 'Channel of status' }))
    .toHaveValue('Email')
  await screen.getByRole('button', { name: 'Save and preview' }).click()

  await expect.element(screen.getByText('This field is required')).toBeVisible()
  expect(sent).toEqual([])
})

// A refusal of the save that names no column (a Permission) is an alert above the buttons; a run
// the server refuses, and a preview that fails to load, say so too.
test('a save, a run or a preview refused as a whole is an alert', async () => {
  const sent: ContactImportMappingInput[] = []
  worker.use(
    http.post<{ workspaceId: string; importId: string }>(
      getSiteContactImportsRunUrl(':workspaceId', ':importId'),
      () => siteRefusal(409, { fields: {}, form: 'Another import of the workspace runs.' }),
    ),
  )
  const { screen } = await renderMapping(sent)
  await screen.getByRole('combobox', { name: 'Date format of born' }).click()
  await screen.getByRole('option', { name: 'dd/mm/yyyy' }).click()
  worker.use(
    http.put<{ workspaceId: string; importId: string }, ContactImportMappingInput>(
      getSiteContactImportsSaveMappingUrl(':workspaceId', ':importId'),
      () => siteRefusal(403, { fields: {}, form: 'Your role cannot import.' }),
    ),
  )
  await screen.getByRole('button', { name: 'Save and preview' }).click()

  await expect.element(screen.getByText('Could not save the mapping')).toBeVisible()
  await expect.element(screen.getByText('Your role cannot import.')).toBeVisible()

  worker.use(
    http.put<{ workspaceId: string; importId: string }, ContactImportMappingInput>(
      getSiteContactImportsSaveMappingUrl(':workspaceId', ':importId'),
      async ({ request }) =>
        HttpResponse.json({ ...UPLOADED, progressState: 'ready', mapping: await request.json() }),
    ),
    http.get<{ workspaceId: string; importId: string }>(
      getSiteContactImportsPreviewUrl(':workspaceId', ':importId'),
      () => siteRefusal(500, { fields: {}, form: 'The preview broke.' }),
    ),
  )
  await screen.getByRole('button', { name: 'Save and preview' }).click()
  await expect.element(screen.getByText('Could not preview the import')).toBeVisible()
  await screen.getByRole('button', { name: 'Run import' }).click()

  await expect.element(screen.getByText('Could not run the import')).toBeVisible()
  await expect.element(screen.getByText('Another import of the workspace runs.')).toBeVisible()
})

// A refusal of a choice for every row (the Tag) shows under that choice.
test('a save refused for the Tag shows the refusal under it', async () => {
  const sent: ContactImportMappingInput[] = []
  const { screen } = await renderMapping(sent, () => ({ tag: ['The tag is too long.'] }))
  await screen.getByRole('combobox', { name: 'Date format of born' }).click()
  await screen.getByRole('option', { name: 'dd/mm/yyyy' }).click()

  await screen.getByRole('button', { name: 'Save and preview' }).click()

  await expect.element(screen.getByText('The tag is too long.')).toBeVisible()
  await expect.element(screen.getByText('Could not save the mapping')).not.toBeInTheDocument()
})

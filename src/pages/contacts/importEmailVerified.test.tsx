import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'
import { userEvent } from 'vitest/browser'

import type {
  ContactImportMappingInput,
  SiteContactImport,
} from '../../generated/site-orval/models.ts'
import {
  getSiteContactImportsGetMockHandler,
  getSiteContactImportsPreviewMockHandler,
} from '../../generated/site-orval/site-contact-imports/site-contact-imports.msw.ts'
import {
  getSiteContactImportsGetUrl,
  getSiteContactImportsSaveMappingUrl,
} from '../../generated/site-orval/site-contact-imports/site-contact-imports.ts'
import { getSiteCustomFieldsListMockHandler } from '../../generated/site-orval/site-custom-fields/site-custom-fields.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { importPreview, renderImportPage, serveMappingSave } from '../../test/contactImportPage.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { contactImport, page, workspace } from '../../test/payloads.ts'
import { readAgain } from '../../test/queryClients.ts'
import { worker } from '../../test/worker.ts'

const UPLOADED = contactImport({
  header: ['email', 'Checked'],
  mapping: {
    columns: [{ kind: 'key', key: 'email' }, { kind: 'ignore' }],
  },
})

async function renderImport(imp: SiteContactImport, sent: ContactImportMappingInput[] = []) {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['contacts:import'] })]),
    getSiteContactImportsGetMockHandler(imp),
    getSiteCustomFieldsListMockHandler(page([])),
    serveMappingSave(sent, imp),
    getSiteContactImportsPreviewMockHandler(importPreview({ totalRows: 1 })),
  )
  return renderImportPage()
}

const question = { name: 'Are these email addresses verified?' }

test('asks one question of a file with addresses, with no answer chosen', async () => {
  const sent: ContactImportMappingInput[] = []
  const { screen } = await renderImport(UPLOADED, sent)

  await expect.element(screen.getByRole('radiogroup', question)).toBeVisible()
  await expect
    .element(screen.getByRole('radiogroup', question))
    .toHaveAttribute('aria-required', 'true')
  await expect.element(screen.getByRole('radio', { name: 'Yes, verified' })).not.toBeChecked()
  await expect.element(screen.getByRole('radio', { name: 'No' })).not.toBeChecked()
  await expectAccessible()

  await screen.getByRole('radio', { name: 'No' }).click()
  await screen.getByRole('button', { name: 'Save and preview' }).click()

  await expect.poll(() => sent[0]?.emailVerified).toBe(false)
})

test('a column that says which addresses are verified takes the place of the question', async () => {
  const sent: ContactImportMappingInput[] = []
  const { screen } = await renderImport(UPLOADED, sent)

  await screen.getByRole('combobox', { name: 'What Checked imports as' }).click()
  await screen.getByRole('option', { name: 'Email address is verified' }).click()
  await screen.getByRole('combobox', { name: 'Values that mean yes' }).fill('yes')
  await userEvent.keyboard('{Enter}')

  await expect.element(screen.getByRole('radiogroup', question)).not.toBeInTheDocument()
  await screen.getByRole('button', { name: 'Save and preview' }).click()

  await expect.poll(() => sent[0]?.columns[1]).toEqual({ kind: 'emailVerified', values: ['yes'] })
})

test('says who answered on an import that has run', async () => {
  const { screen } = await renderImport(
    contactImport({
      progressState: 'done',
      emailVerifiedAnsweredBy: 'Jane',
      mapping: { columns: [{ kind: 'key', key: 'email' }], emailVerified: true },
    }),
  )

  await expect
    .element(screen.getByText('Jane answered that the addresses in the file are verified.'))
    .toBeVisible()
})

const ANSWERED = contactImport({
  progressState: 'ready',
  header: ['email', 'Work'],
  emailVerifiedAnsweredBy: 'Jane',
  mapping: { columns: [{ kind: 'key', key: 'email' }, { kind: 'ignore' }], emailVerified: true },
})

const answeredBy = 'Answered by Jane'

test('asks again when another column takes the addresses', async () => {
  const { screen } = await renderImport(ANSWERED)
  await expect.element(screen.getByRole('radio', { name: 'Yes, verified' })).toBeChecked()

  await screen.getByRole('combobox', { name: 'What email imports as' }).click()
  await screen.getByRole('option', { name: 'Skip column' }).click()
  await screen.getByRole('combobox', { name: 'What Work imports as' }).click()
  await screen.getByRole('option', { name: 'Email', exact: true }).click()

  await expect.element(screen.getByRole('radio', { name: 'Yes, verified' })).not.toBeChecked()
  await expect.element(screen.getByRole('radio', { name: 'No' })).not.toBeChecked()
})

test('names who answered only while their answer is the selected one', async () => {
  const { screen } = await renderImport(ANSWERED)
  await expect.element(screen.getByText(answeredBy)).toBeVisible()

  await screen.getByRole('radio', { name: 'No' }).click()
  await expect.element(screen.getByText(answeredBy)).not.toBeInTheDocument()

  await screen.getByRole('radio', { name: 'Yes, verified' }).click()
  await expect.element(screen.getByText(answeredBy)).toBeVisible()
})

// Renders the page over an import another Member can change: a save and `change` move what the next
// read answers.
async function renderChangingImport() {
  let current = ANSWERED
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions: ['contacts:import'] })]),
    http.get(getSiteContactImportsGetUrl(':workspaceId', ':importId'), () =>
      HttpResponse.json(current),
    ),
    getSiteCustomFieldsListMockHandler(page([])),
    http.put<{ workspaceId: string; importId: string }, ContactImportMappingInput>(
      getSiteContactImportsSaveMappingUrl(':workspaceId', ':importId'),
      async ({ request }) => {
        current = { ...current, mapping: await request.json() }
        return HttpResponse.json(current)
      },
    ),
    getSiteContactImportsPreviewMockHandler(importPreview({ totalRows: 1 })),
  )
  const { screen } = await renderImportPage()
  const change = async (fields: Partial<SiteContactImport>) => {
    current = { ...current, ...fields }
    await readAgain()
  }
  return { screen, change }
}

test('names who answered as last read, not as a save of this page answered', async () => {
  const { screen, change } = await renderChangingImport()
  await screen.getByRole('radio', { name: 'No' }).click()
  await screen.getByRole('button', { name: 'Save and preview' }).click()
  await expect.element(screen.getByRole('button', { name: 'Run import' })).toBeEnabled()

  await change({ emailVerifiedAnsweredBy: 'Omar', mapping: ANSWERED.mapping })

  await expect.element(screen.getByRole('radio', { name: 'Yes, verified' })).toBeChecked()
  await expect.element(screen.getByText('Answered by Omar')).toBeVisible()
})

test('keeps the saved answer when another Member gave it for another column', async () => {
  const { screen, change } = await renderChangingImport()
  await expect.element(screen.getByText(answeredBy)).toBeVisible()

  await change({
    emailVerifiedAnsweredBy: 'Omar',
    mapping: {
      ...ANSWERED.mapping,
      columns: [{ kind: 'ignore' }, { kind: 'key', key: 'email' }],
      emailVerified: false,
    },
  })

  await expect.element(screen.getByText('Answered by Omar')).toBeVisible()
  await expect.element(screen.getByRole('radio', { name: 'No' })).toBeChecked()
})

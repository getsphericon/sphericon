import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import type { ContactImportMappingInput, Permission } from '../../generated/site-orval/models.ts'
import { getSiteContactImportsGetMockHandler } from '../../generated/site-orval/site-contact-imports/site-contact-imports.msw.ts'
import {
  getSiteContactImportsPreviewUrl,
  getSiteContactImportsSaveMappingUrl,
} from '../../generated/site-orval/site-contact-imports/site-contact-imports.ts'
import { getSiteCustomFieldsListMockHandler } from '../../generated/site-orval/site-custom-fields/site-custom-fields.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { Route as importPageRoute } from '../../routes/workspaces/$workspaceId/contacts_/imports/$importId.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { contactImport, page, testId, workspace } from '../../test/payloads.ts'
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { ContactImportPage } from './importPage.tsx'

const UPLOADED = contactImport({
  header: ['email', 'Joined'],
  mapping: { columns: [{ kind: 'key', key: 'email' }, { kind: 'undecided' }] },
})

// The import's page for a Member holding permissions, its Workspace with no Custom field.
async function renderImport(permissions: Permission[], sent: ContactImportMappingInput[] = []) {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions })]),
    getSiteContactImportsGetMockHandler(UPLOADED),
    getSiteCustomFieldsListMockHandler(page([])),
    http.get<{ workspaceId: string; importId: string }>(
      getSiteContactImportsPreviewUrl(':workspaceId', ':importId'),
      () =>
        HttpResponse.json({
          rows: [],
          totalRows: 1,
          rowsWithoutKey: 0,
          malformedRows: 0,
          distinctTags: 0,
          newCustomFields: sent.length,
          optOuts: 0,
          suppressions: 0,
        }),
    ),
  )
  return renderWithRouter(
    <ContactImportPage />,
    routeMount(importPageRoute, { workspaceId: '101', importId: testId(7) }),
  )
}

test('maps a column to a new datetime field, and its preview counts the new field', async () => {
  const sent: ContactImportMappingInput[] = []
  worker.use(
    http.put<{ workspaceId: string; importId: string }, ContactImportMappingInput>(
      getSiteContactImportsSaveMappingUrl(':workspaceId', ':importId'),
      recording(sent, () =>
        HttpResponse.json({ ...UPLOADED, progressState: 'ready', mapping: sent.at(-1) }),
      ),
    ),
  )
  const { screen } = await renderImport(['contacts:import', 'custom_fields:manage'], sent)

  await screen.getByRole('combobox', { name: 'What Joined imports as' }).click()
  await screen.getByRole('option', { name: 'New custom field' }).click()
  await screen.getByRole('combobox', { name: 'Type of the new field for Joined' }).click()
  await screen.getByRole('option', { name: 'Date and time' }).click()
  await screen.getByRole('combobox', { name: 'Date format of Joined' }).click()
  await screen.getByRole('option', { name: 'dd/mm/yyyy' }).click()
  await screen.getByRole('button', { name: 'Save and preview' }).click()

  await expect
    .poll(() => sent[0]?.columns[1])
    .toEqual({
      kind: 'newCustomField',
      key: 'joined',
      label: 'Joined',
      type: 'datetime',
      dateFormat: 'dd/mm/yyyy',
    })
  await expect.element(screen.getByText(/1 new custom fields/)).toBeVisible()
  await expectAccessible()
})

test('offers no new field to a Member who cannot manage Custom fields', async () => {
  const { screen } = await renderImport(['contacts:import'])

  await screen.getByRole('combobox', { name: 'What Joined imports as' }).click()

  await expect.element(screen.getByRole('option', { name: 'New custom field' })).toBeDisabled()
  await expect
    .element(screen.getByText('Creating a custom field needs a role that manages custom fields'))
    .toBeVisible()
})

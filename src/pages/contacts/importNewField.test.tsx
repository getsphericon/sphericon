import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import type { ContactImportMappingInput, Permission } from '../../generated/site-orval/models.ts'
import { getSiteContactImportsGetMockHandler } from '../../generated/site-orval/site-contact-imports/site-contact-imports.msw.ts'
import { getSiteContactImportsPreviewUrl } from '../../generated/site-orval/site-contact-imports/site-contact-imports.ts'
import { getSiteCustomFieldsListMockHandler } from '../../generated/site-orval/site-custom-fields/site-custom-fields.msw.ts'
import { getSiteWorkspacesListMockHandler } from '../../generated/site-orval/site-workspaces/site-workspaces.msw.ts'
import { importPreview, renderImportPage, serveMappingSave } from '../../test/contactImportPage.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { contactImport, page, workspace } from '../../test/payloads.ts'
import { worker } from '../../test/worker.ts'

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
      () => HttpResponse.json(importPreview({ totalRows: 1, newCustomFields: sent.length })),
    ),
  )
  return renderImportPage()
}

test('maps a column to a new datetime field, and its preview counts the new field', async () => {
  const sent: ContactImportMappingInput[] = []
  worker.use(serveMappingSave(sent, UPLOADED))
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

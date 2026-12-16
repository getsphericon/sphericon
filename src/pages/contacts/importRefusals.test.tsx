import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import {
  handleSiteContactImportsGet,
  handleSiteContactImportsPreview,
  handleSiteContactImportsSaveMapping,
  handleSiteCustomFieldsList,
  handleSiteWorkspacesList,
} from '../../generated/site/msw.gen.ts'
import type { ContactImportMappingInput, Permission } from '../../generated/site/types.gen.ts'
import { Route as importPageRoute } from '../../routes/workspaces/$workspaceId/contacts/imports/$importId.tsx'
import { expectAccessible } from '../../test/expectAccessible.ts'
import { contactImport, page, testId, workspace } from '../../test/payloads.ts'
import { recording } from '../../test/recording.ts'
import { renderWithRouter } from '../../test/renderWithRouter.tsx'
import { routeMount } from '../../test/routeMount.ts'
import { worker } from '../../test/worker.ts'
import { ContactImportPage } from './importPage.tsx'

const UPLOADED = contactImport({
  header: ['email', 'Status'],
  rows: 2,
  mapping: { columns: [{ kind: 'key', key: 'email' }, { kind: 'undecided' }] },
})

// The import's page for a Member holding permissions, its Workspace with no Custom field.
async function renderImport(permissions: Permission[], sent: ContactImportMappingInput[] = []) {
  worker.use(
    handleSiteWorkspacesList({ body: [workspace({ permissions })] }),
    handleSiteContactImportsGet({ body: UPLOADED }),
    handleSiteCustomFieldsList({ body: page([]) }),
    handleSiteContactImportsPreview(() =>
      HttpResponse.json({
        rows: [],
        totalRows: 2,
        rowsWithoutKey: 0,
        malformedRows: 0,
        distinctTags: 0,
        newCustomFields: 0,
        optOuts: sent.length,
        suppressions: 0,
      }),
    ),
  )
  return renderWithRouter(
    <ContactImportPage />,
    routeMount(importPageRoute, { workspaceId: '101', importId: testId(7) }),
  )
}

test('maps a status column as refusals, and the preview counts them with the warning', async () => {
  const sent: ContactImportMappingInput[] = []
  worker.use(
    handleSiteContactImportsSaveMapping(
      recording(sent, () =>
        HttpResponse.json({ ...UPLOADED, progressState: 'ready', mapping: sent.at(-1) }),
      ),
    ),
  )
  const { screen } = await renderImport(['contacts:import'], sent)

  await screen.getByRole('combobox', { name: 'What Status imports as' }).click()
  await screen.getByRole('option', { name: 'Refusal (unsubscribe, bounce)' }).click()
  await screen.getByRole('textbox', { name: 'Value 1 of Status' }).fill('unsubscribed')
  await screen.getByRole('button', { name: 'Save and preview' }).click()

  await expect
    .poll(() => sent[0]?.columns[1])
    .toEqual({
      kind: 'refusal',
      channel: 'email',
      values: [{ value: 'unsubscribed', refusal: 'unsubscribeEverything', topicId: null }],
    })
  await expect
    .element(screen.getByText('The file would record up to 1 opt-outs and 0 suppressions'))
    .toBeVisible()
  await expectAccessible()
  await expect.element(screen.getByText(/cannot be undone/)).toBeVisible()
})

test('offers no suppression to a Member who cannot manage suppressions', async () => {
  const { screen } = await renderImport(['contacts:import'])

  await screen.getByRole('combobox', { name: 'What Status imports as' }).click()
  await screen.getByRole('option', { name: 'Refusal (unsubscribe, bounce)' }).click()
  await screen.getByRole('combobox', { name: 'What value 1 of Status records' }).click()

  await expect
    .element(screen.getByRole('option', { name: 'A suppression (bounced, complained)' }))
    .toBeDisabled()
  await expect
    .element(screen.getByText('Recording a suppression needs a role that manages suppressions.'))
    .toBeVisible()
})

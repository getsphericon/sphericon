import { http, HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import type { ContactImportMappingInput, Permission } from '../../generated/site-orval/models.ts'
import { getSiteContactImportsGetMockHandler } from '../../generated/site-orval/site-contact-imports/site-contact-imports.msw.ts'
import {
  getSiteContactImportsPreviewUrl,
  getSiteContactImportsSaveMappingUrl,
} from '../../generated/site-orval/site-contact-imports/site-contact-imports.ts'
import { getSiteCustomFieldsListMockHandler } from '../../generated/site-orval/site-custom-fields/site-custom-fields.msw.ts'
import { getSiteTopicsGetMockHandler } from '../../generated/site-orval/site-topics/site-topics.msw.ts'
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
  header: ['email', 'Status'],
  rows: 2,
  mapping: { columns: [{ kind: 'key', key: 'email' }, { kind: 'undecided' }] },
})

// The import's page for a Member holding permissions, its Workspace with no Custom field.
async function renderImport(
  permissions: Permission[],
  sent: ContactImportMappingInput[] = [],
  uploaded = UPLOADED,
) {
  worker.use(
    getSiteWorkspacesListMockHandler([workspace({ permissions })]),
    getSiteContactImportsGetMockHandler(uploaded),
    getSiteCustomFieldsListMockHandler(page([])),
    http.get<{ workspaceId: string; importId: string }>(
      getSiteContactImportsPreviewUrl(':workspaceId', ':importId'),
      () =>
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
    http.put<{ workspaceId: string; importId: string }, ContactImportMappingInput>(
      getSiteContactImportsSaveMappingUrl(':workspaceId', ':importId'),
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

test('changing the Channel keeps compatible refusals and requires a replacement for a Topic', async () => {
  const topicId = testId(8)
  const uploaded = contactImport({
    header: ['email', 'phone', 'Status', 'suppress'],
    rows: 2,
    mapping: {
      columns: [
        { kind: 'key', key: 'email' },
        { kind: 'key', key: 'phone' },
        {
          kind: 'refusal',
          channel: 'email',
          values: [
            { value: 'promo', refusal: 'unsubscribeTopic', topicId },
            { value: 'stopped', refusal: 'unsubscribeEverything', topicId: null },
          ],
        },
        {
          kind: 'refusal',
          channel: 'email',
          values: [{ value: 'left', refusal: 'unsubscribeBroadcasts', topicId: null }],
        },
      ],
    },
  })
  const sent: ContactImportMappingInput[] = []
  worker.use(
    getSiteTopicsGetMockHandler({ id: topicId, name: 'Promotions', archived: false }),
    http.put<{ workspaceId: string; importId: string }, ContactImportMappingInput>(
      getSiteContactImportsSaveMappingUrl(':workspaceId', ':importId'),
      recording(sent, () =>
        HttpResponse.json({ ...uploaded, progressState: 'ready', mapping: sent.at(-1) }),
      ),
    ),
  )
  const { screen } = await renderImport(['contacts:import'], sent, uploaded)
  const channel = screen.getByRole('combobox', { name: 'Channel of Status' })
  const records = screen.getByRole('combobox', { name: 'What value 1 of Status records' })
  const topic = screen.getByRole('combobox', { name: 'The topic value 1 of Status leaves' })
  const save = screen.getByRole('button', { name: 'Save and preview' })
  await expect.element(topic).toHaveValue('Promotions')

  await channel.click()
  await screen.getByRole('option', { name: 'SMS', exact: true }).click()
  await expect.element(topic).not.toBeInTheDocument()
  await expect.element(records).toHaveValue('')
  await expect
    .element(screen.getByRole('combobox', { name: 'What value 2 of Status records' }))
    .toHaveValue('An unsubscribe from everything')
  await save.click()
  await expect.element(records).toHaveAttribute('aria-invalid', 'true')
  expect(sent).toEqual([])

  await channel.click()
  await screen.getByRole('option', { name: 'Email', exact: true }).click()
  await expect.element(records).toHaveValue('')
  await records.click()
  await screen.getByRole('option', { name: 'An unsubscribe from a topic' }).click()
  await expect.element(topic).toHaveValue('')

  await channel.click()
  await screen.getByRole('option', { name: 'SMS', exact: true }).click()
  await records.click()
  await expect
    .element(screen.getByRole('option', { name: 'An unsubscribe from broadcasts' }))
    .toBeDisabled()
  await screen.getByRole('option', { name: 'An unsubscribe from everything' }).click()
  await save.click()

  await expect
    .poll(() => sent[0]?.columns)
    .toEqual([
      ...uploaded.mapping.columns.slice(0, 2),
      {
        kind: 'refusal',
        channel: 'sms',
        values: [
          { value: 'promo', refusal: 'unsubscribeEverything', topicId: null },
          { value: 'stopped', refusal: 'unsubscribeEverything', topicId: null },
        ],
      },
      uploaded.mapping.columns[3],
    ])
})

import { http, HttpResponse } from 'msw'

import type {
  ContactImportMappingInput,
  SiteContactImport,
  SiteContactImportPreview,
} from '../generated/site-orval/models.ts'
import { getSiteContactImportsSaveMappingUrl } from '../generated/site-orval/site-contact-imports/site-contact-imports.ts'
import { ContactImportPage } from '../pages/contacts/importPage.tsx'
import { Route as importPageRoute } from '../routes/workspaces/$workspaceId/contacts_/imports/$importId.tsx'
import { testId } from './payloads.ts'
import { recording } from './recording.ts'
import { renderWithRouter } from './renderWithRouter.tsx'
import { routeMount } from './routeMount.ts'

// Setup shared by the tests of the page of a CSV import.

export async function renderImportPage() {
  return renderWithRouter(
    <ContactImportPage />,
    routeMount(importPageRoute, { workspaceId: '101', importId: testId(7) }),
  )
}

// The preview of a file with nothing to report, with the figures given.
export function importPreview(
  fields: Partial<SiteContactImportPreview> = {},
): SiteContactImportPreview {
  return {
    rows: [],
    totalRows: 0,
    rowsWithoutKey: 0,
    malformedRows: 0,
    distinctTags: 0,
    newCustomFields: 0,
    optOuts: 0,
    suppressions: 0,
    ...fields,
  }
}

// Takes each save of the mapping of imp into sent and answers the import ready with it.
export function serveMappingSave(sent: ContactImportMappingInput[], imp: SiteContactImport) {
  return http.put<{ workspaceId: string; importId: string }, ContactImportMappingInput>(
    getSiteContactImportsSaveMappingUrl(':workspaceId', ':importId'),
    recording(sent, () =>
      HttpResponse.json({ ...imp, progressState: 'ready', mapping: sent.at(-1) }),
    ),
  )
}

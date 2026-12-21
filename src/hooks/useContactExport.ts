import { parse } from 'content-disposition-header'
import { useTranslation } from 'react-i18next'

import {
  siteContactDataExportsCreate,
  sitePrivacyDataExportsCreate,
} from '../generated/site/sdk.gen.ts'
import { useResourceMutation } from './useResourceMutation.ts'

// The filename the server suggested in Content-Disposition (RFC 6266, `filename*` included).
function exportFilename(response: Response): string {
  const header = response.headers.get('Content-Disposition')
  return (header ? parse(header).parameters.filename : undefined) ?? ''
}

// The Contact a Data export names: by its id, or, for a Privacy request, by the email address it holds.
export type ContactExportTarget = { contactId: string } | { email: string }

// useContactExport reads a Contact's ContactExportDocument (by id or by email) as a File named as
// the server suggested (Content-Disposition), for a DownloadTrigger to save: its mutateAsync is the
// trigger's data. The generated mutation helper drops the response, so the generated SDK function
// is called to keep both. A refusal shows the mutation's toast and rejects, so the trigger saves
// nothing; its onError is exportRefused.
export function useContactExport(workspaceId: string) {
  const { t } = useTranslation()
  return useResourceMutation({
    mutation: {
      mutationFn: async (target: ContactExportTarget) => {
        const { data, response } =
          'contactId' in target
            ? await siteContactDataExportsCreate({
                path: { workspaceId, contactId: target.contactId },
                parseAs: 'json',
                throwOnError: true,
              })
            : await sitePrivacyDataExportsCreate({
                path: { workspaceId },
                body: { email: target.email },
                parseAs: 'json',
                throwOnError: true,
              })
        return new File([JSON.stringify(data, null, 2)], exportFilename(response), {
          type: 'application/json',
        })
      },
    },
    invalidate: false,
    errorTitle: t(($) => $.alerts.exportErrorTitle),
  })
}

// The onError of a DownloadTrigger fed by useContactExport: the mutation's toast has already told
// the Member why nothing was saved.
export function exportRefused() {
  return undefined
}

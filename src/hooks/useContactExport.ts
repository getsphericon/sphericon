import { useMutation } from '@tanstack/react-query'
import { parse } from 'content-disposition-header'
import { useTranslation } from 'react-i18next'

import {
  siteContactDataExportsCreate,
  sitePrivacyDataExportsCreate,
} from '../generated/site-orval/site-contacts/site-contacts.ts'
import { useMutationFeedback } from './useMutationFeedback.ts'

// The filename the server suggested in Content-Disposition (RFC 6266, `filename*` included).
function exportFilename(headers: Headers): string {
  const header = headers.get('Content-Disposition')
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
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  return useMutation({
    mutationFn: async (target: ContactExportTarget) => {
      const { data, headers } =
        'contactId' in target
          ? await siteContactDataExportsCreate(workspaceId, target.contactId)
          : await sitePrivacyDataExportsCreate(workspaceId, { email: target.email })
      return new File([JSON.stringify(data, null, 2)], exportFilename(headers), {
        type: 'application/json',
      })
    },
    meta: { invalidates: false },
    onError: (error) =>
      actionFeedback.error(
        error,
        t(($) => $.alerts.exportErrorTitle),
      ),
  })
}

// The onError of a DownloadTrigger fed by useContactExport: the mutation's toast has already told
// the Member why nothing was saved.
export function exportRefused() {
  return undefined
}

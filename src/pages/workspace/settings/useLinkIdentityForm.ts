import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { refusedBy } from '../../../forms/refusals.ts'
import type { Refused } from '../../../forms/refusals.ts'
import { useAppForm } from '../../../forms/useAppForm.ts'
import { SiteSetLinkIdentityInput as zSiteSetLinkIdentityInput } from '../../../generated/site-orval/forms.ts'
import {
  getSiteWorkspacesGetLinkIdentitySuspenseQueryOptions,
  useSiteWorkspacesSetLinkIdentity,
} from '../../../generated/site-orval/site-workspaces/site-workspaces.ts'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'

// The settings as the form holds them: the update's input, which the read singleton is (ADR 0206).
type LinkIdentityValues = z.input<typeof zSiteSetLinkIdentityInput>

// One singleton holds two settings of the page, the Workspace's sites and the switch of its Link identity
// tokens. The form of each edits its own field and sends the other as read. A Save the server accepts
// closes the modal.
export function useLinkIdentityForm({
  workspaceId,
  errorTitle,
  onClose,
}: {
  workspaceId: string
  errorTitle: string
  onClose: () => void
}) {
  const actionFeedback = useMutationFeedback()
  const { t } = useTranslation()
  const { data } = useSuspenseQuery(
    getSiteWorkspacesGetLinkIdentitySuspenseQueryOptions(workspaceId),
  )
  const values: LinkIdentityValues = data
  const form = useAppForm({
    defaultValues: values,
    validators: {
      onDynamic: zSiteSetLinkIdentityInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const mutation = useSiteWorkspacesSetLinkIdentity({
    mutation: {
      onSuccess: () => {
        actionFeedback.success(t(($) => $.settings.saved))
        return onClose()
      },
      onError: (error) => actionFeedback.error(error, errorTitle, form),
    },
  })
  // The form's submit and the mutation each name the other: a function declaration is hoisted.
  async function save(value: LinkIdentityValues) {
    await mutation.mutateAsync({ workspaceId, data: value })
  }

  return { form, pending: mutation.isPending, hosts: data.linkIdentityHosts }
}

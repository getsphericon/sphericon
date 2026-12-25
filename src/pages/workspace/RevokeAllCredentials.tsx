import { Button } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { useSiteUserCredentialsDelete } from '../../generated/site-orval/site-user-credentials/site-user-credentials.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'

// RevokeAllCredentials ends every Personal token and Agent connection of the User at once, in every
// Workspace, after a confirmation (ADR 0382). It sits on each page that lists them.
export function RevokeAllCredentials() {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const confirm = useConfirmation()
  const mutation = useSiteUserCredentialsDelete({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.settings.revokeAll.done)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.revokeAll.error),
        ),
    },
  })

  return (
    <Button
      variant="default"
      loading={mutation.isPending}
      onClick={() =>
        confirm({
          title: t(($) => $.settings.revokeAll.confirmTitle),
          description: t(($) => $.settings.revokeAll.confirmDescription),
          confirmLabel: t(($) => $.settings.revokeAll.confirm),
          onConfirm: () => mutation.mutate(),
        })
      }
    >
      {t(($) => $.settings.revokeAll.button)}
    </Button>
  )
}

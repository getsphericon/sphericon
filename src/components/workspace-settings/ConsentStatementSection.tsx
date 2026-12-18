import { Button, Group, Stack, Text, Title } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { siteWorkspacesStateConsentMutation } from '../../generated/site/@tanstack/react-query.gen.ts'
import type { SiteWorkspaceResource } from '../../generated/site/types.gen.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useFormat } from '../../hooks/useFormat.ts'
import { useResourceMutation } from '../../hooks/useResourceMutation.ts'
import { can } from '../../utils/permissions.ts'

// ConsentStatementSection holds the Workspace's Consent statement (ADR 0268): that the people on its
// list agreed to receive its marketing. Every member sees who stated it and when; an Owner or Admin
// states it once, after a confirmation that says what is affirmed, and it cannot be withdrawn. A
// member who may not state it is told who can.
export function ConsentStatementSection({
  workspace,
  headingOrder = 4,
}: {
  workspace: SiteWorkspaceResource
  headingOrder?: 4 | 5
}) {
  const { t } = useTranslation()
  const confirm = useConfirmation()
  const { formatDateTime } = useFormat()
  const mutation = useResourceMutation({
    mutation: siteWorkspacesStateConsentMutation(),
    successMessage: t(($) => $.settings.consentStatement.saved),
    errorTitle: t(($) => $.settings.consentStatement.errorTitle),
  })
  const statement = workspace.consentStatement
  const mayState = can(workspace, 'workspace:update')
  const state = () =>
    confirm({
      title: t(($) => $.settings.consentStatement.confirmTitle),
      description: t(($) => $.settings.consentStatement.confirmDescription),
      confirmLabel: t(($) => $.settings.consentStatement.confirm),
      onConfirm: () => mutation.mutate({ path: { workspaceId: workspace.id } }),
    })

  return (
    <Stack gap="xs">
      <Title order={headingOrder}>{t(($) => $.settings.consentStatement.title)}</Title>
      <Text variant="description" size="sm" c="dimmed">
        {t(($) => $.settings.consentStatement.description)}
      </Text>
      {statement ? (
        <Text size="sm">
          {statement.statedBy
            ? t(($) => $.settings.consentStatement.statedBy, {
                email: statement.statedBy,
                at: formatDateTime(statement.statedAt),
              })
            : t(($) => $.settings.consentStatement.stated, {
                at: formatDateTime(statement.statedAt),
              })}
        </Text>
      ) : (
        <Text size="sm">{t(($) => $.settings.consentStatement.notStated)}</Text>
      )}
      {statement ? null : (
        <Stack gap="xs">
          {mayState ? (
            <Group>
              <Button variant="light" loading={mutation.isPending} onClick={state}>
                {t(($) => $.settings.consentStatement.state)}
              </Button>
            </Group>
          ) : null}
          {mayState ? null : (
            <Text size="sm" c="dimmed">
              {t(($) => $.settings.consentStatement.whoCan)}
            </Text>
          )}
        </Stack>
      )}
    </Stack>
  )
}

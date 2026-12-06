import { Alert, Button, Card, Divider, Group, Stack, Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { PageHeader } from '../components/PageHeader.tsx'
import { ButtonLink } from '../components/RouterLink.tsx'
import type { SiteWorkspaceResource } from '../generated/site/types.gen.ts'
import { useConfirmation } from '../hooks/useConfirmation.tsx'
import { useFormat } from '../hooks/useFormat.ts'
import { useLiftSecondFactorRequirement } from '../hooks/useSecondFactorRequirement.ts'
import { Route as securityRoute } from '../routes/account/security.tsx'
import { can } from '../utils/permissions.ts'

// SecondFactorGraceBanner reminds the User, on every page of the Workspace, of the
// date by which they must set up a Second factor.
export function SecondFactorGraceBanner({ endsAt }: { endsAt: string }) {
  const { formatDate } = useFormat()
  const { t } = useTranslation()
  return (
    <Alert color="yellow" title={t(($) => $.secondFactorRequirement.graceTitle)} mb="md">
      <Stack gap="xs" align="flex-start">
        <Text size="sm">
          {t(($) => $.secondFactorRequirement.graceDescription, { date: formatDate(endsAt) })}
        </Text>
        <ButtonLink to={securityRoute.to} size="xs" variant="light" color="yellow">
          {t(($) => $.secondFactorRequirement.setUp)}
        </ButtonLink>
      </Stack>
    </Alert>
  )
}

// SecondFactorBlocked replaces the Workspace's pages once the grace is over: every
// request to the Workspace is refused until the User enrolls a Second factor. A member
// who holds second_factor:manage may instead turn the requirement off (the one operation the server
// still accepts from them), so a Workspace is never left without anyone able to lift it.
export function SecondFactorBlocked({
  workspace,
}: {
  workspace:
    | Pick<SiteWorkspaceResource, 'id' | 'permissions' | 'secondFactorRequiredAt'>
    | undefined
}) {
  const { t } = useTranslation()
  return (
    <Card withBorder maw={560} mx="auto" mt="xl" p="xl">
      <Stack>
        <PageHeader title={t(($) => $.secondFactorRequirement.blockedTitle)} />
        <Text c="dimmed">{t(($) => $.secondFactorRequirement.blockedDescription)}</Text>
        <Group>
          <ButtonLink to={securityRoute.to}>{t(($) => $.secondFactorRequirement.setUp)}</ButtonLink>
        </Group>
        {workspace?.secondFactorRequiredAt && can(workspace, 'second_factor:manage') ? (
          <TurnRequirementOff workspaceId={workspace.id} />
        ) : null}
      </Stack>
    </Card>
  )
}

function TurnRequirementOff({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  const mutation = useLiftSecondFactorRequirement()
  const confirm = useConfirmation()
  return (
    <>
      <Divider />
      <Text size="sm">{t(($) => $.secondFactorRequirement.blockedManagerHint)}</Text>
      <Group>
        <Button
          variant="light"
          color="red"
          loading={mutation.isPending}
          onClick={() =>
            confirm({
              title: t(($) => $.secondFactorRequirement.turnOffTitle),
              description: t(($) => $.secondFactorRequirement.turnOffDescription),
              confirmLabel: t(($) => $.secondFactorRequirement.turnOff),
              onConfirm: () => mutation.mutate({ path: { workspaceId } }),
            })
          }
        >
          {t(($) => $.secondFactorRequirement.turnOff)}
        </Button>
      </Group>
    </>
  )
}

import { Box, Stack, Switch, Text, Title } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type { SiteWorkspaceResource } from '../../generated/site/types.gen.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useFormat } from '../../hooks/useFormat.ts'
import {
  useLiftSecondFactorRequirement,
  useRequireSecondFactor,
} from '../../hooks/useSecondFactorRequirement.ts'
import { can } from '../../utils/permissions.ts'

// SecondFactorRequirementSection shows the Workspace's Two-factor requirement and the
// grace it gives. An Owner or Admin can change a voluntary requirement.
export function SecondFactorRequirementSection({
  workspace,
}: {
  workspace: SiteWorkspaceResource
}) {
  const { formatDate, formatDateTime } = useFormat()
  const { t } = useTranslation()
  const canChange = can(workspace, 'second_factor:manage')
  const armedAt = workspace.marketingEmailArmedAt
  const requiredAt = workspace.secondFactorRequiredAt
  // The grace of the members there when the requirement began: the server's rule (ADR 0020).
  const graceEndsAt = workspace.secondFactorRequirementGraceEndsAt
  const requireMutation = useRequireSecondFactor()
  const liftMutation = useLiftSecondFactorRequirement()
  const confirm = useConfirmation()

  return (
    <Box>
      <Title order={4} mb="xs">
        {t(($) => $.secondFactorRequirement.settingTitle)}
      </Title>
      <Stack gap="sm">
        <Text variant="description" c="dimmed" size="sm">
          {armedAt
            ? t(($) => $.secondFactorRequirement.lockedDescription, {
                armedAt: formatDateTime(armedAt),
              })
            : t(($) => $.secondFactorRequirement.settingDescription)}
        </Text>
        <Switch
          label={t(($) => $.secondFactorRequirement.switchLabel)}
          checked={Boolean(requiredAt)}
          disabled={
            Boolean(armedAt) || !canChange || requireMutation.isPending || liftMutation.isPending
          }
          onChange={(event) => {
            const path = { workspaceId: workspace.id }
            if (event.currentTarget.checked) {
              requireMutation.mutate({ path, body: {} })
            } else {
              confirm({
                title: t(($) => $.secondFactorRequirement.turnOffTitle),
                description: t(($) => $.secondFactorRequirement.turnOffDescription),
                confirmLabel: t(($) => $.secondFactorRequirement.turnOff),
                onConfirm: () => liftMutation.mutate({ path }),
              })
            }
          }}
        />
        {requiredAt && graceEndsAt ? (
          <Text variant="description" size="sm">
            {t(($) => $.secondFactorRequirement.graceVisibility, {
              since: formatDate(requiredAt),
              until: formatDate(graceEndsAt),
            })}
          </Text>
        ) : null}
      </Stack>
    </Box>
  )
}

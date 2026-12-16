import { Alert, Button, Group, Stack, Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type { HoldReason } from '../../generated/site/types.gen.ts'
import { holdExplanation } from '../../utils/hold.ts'

/** Explains a held broadcast: reversible, nothing lost, and what lifts the hold. */
export function BroadcastHoldAlert({ reason }: { reason: HoldReason }) {
  const { t } = useTranslation()
  return (
    <Alert color="yellow" title={t(($) => $.broadcasts.hold.title)}>
      {holdExplanation(t, reason)} {t(($) => $.broadcasts.hold.description)}
    </Alert>
  )
}

/** A Broadcast held for its hard bounces (ADR 0269): the figures behind the hold and Continue. Cancel is
 * the page menu's, as for any sending Broadcast. */
export function BounceHoldAlert({
  hardBounces,
  sent,
  left,
  onContinue,
}: {
  hardBounces: number
  sent: number
  left: number
  onContinue: () => void
}) {
  const { t } = useTranslation()
  return (
    <Alert color="yellow" title={t(($) => $.broadcasts.bounceHold.title)}>
      <Stack gap="xs">
        <Text size="sm">
          {t(($) => $.broadcasts.bounceHold.description, { hardBounces, sent, left })}
        </Text>
        <Group gap="xs">
          <Button size="xs" onClick={onContinue}>
            {t(($) => $.broadcasts.bounceHold.continue)}
          </Button>
        </Group>
      </Stack>
    </Alert>
  )
}

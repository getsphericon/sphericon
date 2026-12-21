import { Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type { OpenCount } from '../../generated/site-orval/models.ts'
import { OpenFigure } from './OpenFigure.tsx'

export function MachineOpensLine({ figure }: { figure: OpenCount }) {
  const { t } = useTranslation()
  return (
    <Text size="xs" c="dimmed">
      <span>{t(($) => $.openFigure.machineOpens)}</span> <OpenFigure figure={figure} />
    </Text>
  )
}

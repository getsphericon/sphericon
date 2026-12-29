import { ActionIcon, useComputedColorScheme, useMantineColorScheme } from '@mantine/core'
import { IconMoon, IconSun } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'

import { Icon } from './Icon.tsx'

// ThemeToggle flips between the light and dark color schemes, one click away in the header
// (ADR 0352). It reads the computed scheme (resolving "auto" to the system value) so the first click
// always moves to the opposite of what the person currently sees. Mantine persists the choice.
export function ThemeToggle() {
  const { t } = useTranslation()
  const { setColorScheme } = useMantineColorScheme()
  const computed = useComputedColorScheme('light', { getInitialValueInEffect: true })
  const label = t(($) => $.theme.toggleLabel)

  return (
    <ActionIcon
      variant="subtle"
      color="gray"
      c="dimmed"
      aria-label={label}
      title={label}
      onClick={() => setColorScheme(computed === 'dark' ? 'light' : 'dark')}
    >
      {computed === 'dark' ? <Icon icon={IconSun} /> : <Icon icon={IconMoon} />}
    </ActionIcon>
  )
}

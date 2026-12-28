import { Menu, useComputedColorScheme, useMantineColorScheme } from '@mantine/core'
import { IconMoon, IconSun } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'

import { Icon } from './Icon.tsx'

// ColorSchemeMenuItem flips between the light and dark color schemes, a personal preference, so it
// is in the person's menu (ADR 0352). It reads the computed scheme (resolving "auto" to the system
// value) so the first click always moves to the opposite of what the person currently sees. Mantine
// persists the choice.
export function ColorSchemeMenuItem() {
  const { t } = useTranslation()
  const { setColorScheme } = useMantineColorScheme()
  const computed = useComputedColorScheme('light', { getInitialValueInEffect: true })

  return (
    <Menu.Item
      leftSection={<Icon icon={computed === 'dark' ? IconSun : IconMoon} />}
      onClick={() => setColorScheme(computed === 'dark' ? 'light' : 'dark')}
    >
      {t(($) => $.theme.toggleLabel)}
    </Menu.Item>
  )
}

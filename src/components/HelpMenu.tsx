import { ActionIcon, Group, Menu, VisuallyHidden } from '@mantine/core'
import { IconBook, IconHelp, IconMessages, IconVersions } from '@tabler/icons-react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { useInstanceRelease } from '../hooks/useInstanceRelease.ts'
import { docsLink } from '../utils/docs.ts'
import { Icon } from './Icon.tsx'

const COMMUNITY_URL = 'https://github.com/getsphericon/sphericon/discussions'

function ExternalItem({
  href,
  icon,
  children,
}: {
  href: string
  icon: ReactNode
  children: ReactNode
}) {
  const { t } = useTranslation()
  return (
    <Menu.Item component="a" href={href} target="_blank" rel="noreferrer" leftSection={icon}>
      {children}
      <VisuallyHidden> {t(($) => $.accessibility.opensInNewTab)}</VisuallyHidden>
    </Menu.Item>
  )
}

// RunningVersion ends the help menu with the version the Instance runs, for a User the server tells
// it to (useInstanceRelease): a link to the notes of a release, a plain line for any other build.
export function RunningVersion() {
  const { t } = useTranslation()
  const release = useInstanceRelease()
  if (!release?.runningVersion) {
    return null
  }

  const label = t(($) => $.help.version, { version: release.runningVersion })
  return (
    <>
      <Menu.Divider />
      {release.runningReleaseNotesUrl ? (
        <ExternalItem href={release.runningReleaseNotesUrl} icon={<Icon icon={IconVersions} />}>
          {label}
        </ExternalItem>
      ) : (
        <Menu.Label>
          <Group gap="xs" wrap="nowrap">
            <Icon icon={IconVersions} />
            {label}
          </Group>
        </Menu.Label>
      )}
    </>
  )
}

// HelpMenu is the "?" of the header: where to read about the app and where to ask, the same on every
// Instance. `children` end it: the running version, where a User is signed in (RunningVersion).
export function HelpMenu({ children }: { children?: ReactNode }) {
  const { t } = useTranslation()
  const label = t(($) => $.help.label)

  return (
    <Menu position="bottom-end">
      <Menu.Target>
        <ActionIcon variant="subtle" color="gray" c="dimmed" aria-label={label} title={label}>
          <Icon icon={IconHelp} />
        </ActionIcon>
      </Menu.Target>
      <Menu.Dropdown>
        <ExternalItem href={docsLink('docs')} icon={<Icon icon={IconBook} />}>
          {t(($) => $.help.documentation)}
        </ExternalItem>
        <ExternalItem href={COMMUNITY_URL} icon={<Icon icon={IconMessages} />}>
          {t(($) => $.help.community)}
        </ExternalItem>
        {children}
      </Menu.Dropdown>
    </Menu>
  )
}

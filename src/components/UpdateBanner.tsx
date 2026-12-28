import { Alert, Box, Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { useInstanceRelease } from '../hooks/useInstanceRelease.ts'

// ReleaseAlert says that a newer release exists (the Release check, ADR 0032) and which version
// runs: the one alert the app's banner and the Staff console's Instance page both show.
export function ReleaseAlert({ version, running }: { version: string; running: string }) {
  const { t } = useTranslation()

  return (
    <Alert color="teal" title={t(($) => $.instance.update.title)}>
      <Text size="sm" maw={720}>
        {t(($) => $.instance.update.description, { version, running })}
      </Text>
    </Alert>
  )
}

// UpdateBanner tells a Workspace Owner that a newer release exists. The server carries a release
// only when it is newer than the running version, and refuses it to a User who owns no live
// Workspace, so nothing renders for them.
export function UpdateBanner() {
  const release = useInstanceRelease()

  if (!release?.latestRelease || !release.runningVersion) {
    return null
  }
  return (
    <Box mb="md">
      <ReleaseAlert version={release.latestRelease} running={release.runningVersion} />
    </Box>
  )
}

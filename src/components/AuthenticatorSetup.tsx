import { Group, QRCode, Stack } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { CopyField } from './CopyField.tsx'

// AuthenticatorSetup shows a pending authenticator secret, for a User's Second factor and a Staff
// member's authenticator alike: the QR code to scan and the key to type in its place.
export function AuthenticatorSetup({ uri, secret }: { uri: string; secret: string }) {
  const { t } = useTranslation()
  return (
    <Stack gap="md">
      <Group justify="center">
        <QRCode value={uri} aria-label={t(($) => $.authenticatorSetup.qrAlt)} />
      </Group>
      <CopyField label={t(($) => $.authenticatorSetup.secretLabel)} value={secret} />
    </Stack>
  )
}

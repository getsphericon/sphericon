import { Button, Collapse, QRCode, Stack } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { useTranslation } from 'react-i18next'

import { CopyField } from './CopyField.tsx'

// AuthenticatorSetup shows a pending authenticator secret, for a User's Second factor and a Staff
// member's authenticator alike: the QR code to scan and, on request, the key to type in its place.
// The key is the way out for whoever cannot scan, so it stays folded: in view beside the field of
// the code, it reads as one more field to fill.
export function AuthenticatorSetup({ uri, secret }: { uri: string; secret: string }) {
  const { t } = useTranslation()
  const [opened, { toggle }] = useDisclosure(false)
  return (
    <Stack gap="xs" align="center">
      <QRCode value={uri} aria-label={t(($) => $.authenticatorSetup.qrAlt)} />
      <Button variant="subtle" aria-expanded={opened} onClick={toggle}>
        {opened
          ? t(($) => $.authenticatorSetup.hideSecret)
          : t(($) => $.authenticatorSetup.showSecret)}
      </Button>
      <Collapse expanded={opened} w="100%">
        <CopyField label={t(($) => $.authenticatorSetup.secretLabel)} value={secret} />
      </Collapse>
    </Stack>
  )
}

import { Group, QRCode, Stack } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { CopyField } from '../components/CopyField.tsx'
import type { StaffEnrolment } from '../generated/staff/types.gen.ts'

export function AuthenticatorSetup({ enrolment }: { enrolment: StaffEnrolment }) {
  const { t } = useTranslation()
  return (
    <Stack gap="md">
      <Group justify="center">
        <QRCode value={enrolment.uri} aria-label={t(($) => $.console.login.qrAlt)} />
      </Group>
      <CopyField label={t(($) => $.console.login.secretLabel)} value={enrolment.secret} />
    </Stack>
  )
}

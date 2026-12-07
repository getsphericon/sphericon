import { Grid, TextInput } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { CopyField } from './CopyField.tsx'

// DnsRecordFields is one DNS record to publish, as the DNS provider's form asks for it: the type,
// then the host and the value, each in a read-only field with a copy button. On a narrow screen
// the three stack.
export function DnsRecordFields({
  type,
  host,
  value,
}: {
  type: string
  host: string
  value: string
}) {
  const { t } = useTranslation()
  return (
    <Grid>
      <Grid.Col span={{ base: 12, sm: 2 }}>
        <TextInput readOnly label={t(($) => $.dnsRecord.type)} value={type} />
      </Grid.Col>
      <Grid.Col span={{ base: 12, sm: 5 }}>
        <CopyField label={t(($) => $.dnsRecord.host)} value={host} />
      </Grid.Col>
      <Grid.Col span={{ base: 12, sm: 5 }}>
        <CopyField label={t(($) => $.dnsRecord.value)} value={value} />
      </Grid.Col>
    </Grid>
  )
}

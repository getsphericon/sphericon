import { Stack, Text, Title } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { HighlightedCode } from '../../../components/HighlightedCode.tsx'

export function ApiEventSample({ format }: { format: 'curl' | 'http' }) {
  const { t } = useTranslation()
  const title = t(($) => $.settings.dataSources.apiSampleRequest)
  const url = new URL('/api/events', window.location.origin).href
  const body = JSON.stringify(
    { events: [{ subjectId: 'test-user', action: 'setup.test' }] },
    null,
    2,
  )
  const authorization = 'Authorization: Bearer WORKSPACE_API_TOKEN'
  const contentType = 'Content-Type: application/json'
  const request =
    format === 'curl'
      ? [
          `curl -X POST "${url}" \\`,
          `  -H "${authorization}" \\`,
          `  -H "${contentType}" \\`,
          `  --data '${body}'`,
        ].join('\n')
      : [`POST ${url}`, authorization, contentType, '', body].join('\n')

  return (
    <Stack component="section" aria-label={title} gap="xs">
      <Title order={2}>{title}</Title>
      <Text>
        {format === 'curl'
          ? t(($) => $.settings.dataSources.apiSampleInstructions)
          : t(($) => $.settings.dataSources.workflowSampleInstructions)}
      </Text>
      <HighlightedCode
        code={request}
        language={format === 'curl' ? 'bash' : undefined}
        copyLabel={t(($) => $.settings.dataSources.copySampleRequest)}
      />
      <Text>{t(($) => $.settings.dataSources.apiSampleVerification)}</Text>
    </Stack>
  )
}

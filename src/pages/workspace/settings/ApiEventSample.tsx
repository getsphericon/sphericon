import { Stack, Text, Title } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { HighlightedCode } from '../../../components/HighlightedCode.tsx'
import { apiCurlCommand, SAMPLE_HEADERS } from './apiSample.ts'

export function ApiEventSample({ format, apiUrl }: { format: 'curl' | 'http'; apiUrl: string }) {
  const { t } = useTranslation()
  const title = t(($) => $.settings.dataSources.apiSampleRequest)
  const url = `${apiUrl}/events`
  const body = { events: [{ subjectId: 'test-user', action: 'setup.test' }] }
  const request =
    format === 'curl'
      ? apiCurlCommand(url, body)
      : [`POST ${url}`, ...SAMPLE_HEADERS, '', JSON.stringify(body, null, 2)].join('\n')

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
        language={format === 'curl' ? 'bash' : 'http'}
        copyLabel={t(($) => $.settings.dataSources.copySampleRequest)}
      />
      <Text>{t(($) => $.settings.dataSources.apiSampleVerification)}</Text>
    </Stack>
  )
}

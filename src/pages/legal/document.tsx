import { Card, Container, Stack, Text } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { LegalMarkdown } from '../../components/LegalMarkdown.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { PageSkeleton } from '../../components/Skeletons.tsx'
import { getSiteLegalDocumentsGetSuspenseQueryOptions } from '../../generated/site-orval/site-legal-documents/site-legal-documents.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { Route as legalDocumentRoute } from '../../routes/legal.$key.tsx'
import { hasErrorStatus } from '../../utils/apiErrors.ts'

// The public page of a Sign-up item's Legal document (ADR 0062): the current version, read
// without signing in, its Markdown rendered.
export function LegalDocumentPage() {
  const { t } = useTranslation()
  return (
    <Container size="md" py="xl">
      <QueryBoundary
        fallback={<PageSkeleton />}
        errorTitle={t(($) => $.legal.loadError)}
        renderError={(error) =>
          hasErrorStatus(error, [404]) ? (
            <Text c="dimmed">{t(($) => $.legal.notFound)}</Text>
          ) : undefined
        }
      >
        <LegalDocument />
      </QueryBoundary>
    </Container>
  )
}

function LegalDocument() {
  const { formatDate } = useFormat()
  const { t } = useTranslation()
  const { key } = legalDocumentRoute.useParams()
  const legal = useSuspenseQuery({
    ...getSiteLegalDocumentsGetSuspenseQueryOptions(key),
    retry: false,
  }).data

  return (
    <Stack>
      <PageHeader title={legal.title} />
      <Text c="dimmed" size="sm">
        {t(($) => $.legal.version, {
          version: legal.version,
          date: formatDate(legal.publishedAt),
        })}
      </Text>
      <Card withBorder padding="xl">
        <LegalMarkdown markdown={legal.markdown} />
      </Card>
    </Stack>
  )
}

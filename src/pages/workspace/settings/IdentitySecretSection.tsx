import { Box, Button, Code, Group, Text, Title } from '@mantine/core'
import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { CopyTextButton } from '../../../components/CopyTextButton.tsx'
import { HighlightedCode } from '../../../components/HighlightedCode.tsx'
import {
  getSiteIdentitySecretGetQueryOptions,
  useSiteIdentitySecretRegenerate,
} from '../../../generated/site-orval/site-identity-secret/site-identity-secret.ts'
import { useConfirmation } from '../../../hooks/useConfirmation.tsx'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'

// IdentitySecretSection holds the Workspace's Identity secret (ADR 0171): the site's server signs an
// Identity token with it for the person signed in, and an identify that carries the token is proven.
// Owners and admins only, as the API refuses everyone else. Regenerating replaces the secret at once,
// so it is confirmed first.
export function IdentitySecretSection({
  workspaceId,
  description,
  sample,
}: {
  workspaceId: string
  description: string
  // How the signed token reaches the tracker: the call the source's clients make.
  sample: { code: string; language: string }
}) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const query = useQuery(getSiteIdentitySecretGetQueryOptions(workspaceId))
  const regenerate = useSiteIdentitySecretRegenerate({
    mutation: {
      onSuccess: () => actionFeedback.success(t(($) => $.settings.identitySecret.generated)),
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.settings.identitySecret.generateError),
        ),
    },
  })
  const confirm = useConfirmation()
  const secret = query.data?.secret

  const onGenerate = () => {
    if (!secret) {
      regenerate.mutate({ workspaceId })
      return
    }
    confirm({
      title: t(($) => $.settings.identitySecret.regenerateConfirmTitle),
      description: t(($) => $.settings.identitySecret.regenerateConfirmBody),
      confirmLabel: t(($) => $.settings.identitySecret.regenerate),
      onConfirm: () => regenerate.mutate({ workspaceId }),
    })
  }

  return (
    <Box>
      <Title order={4} mb="xs">
        {t(($) => $.settings.identitySecret.title)}
      </Title>
      <Text variant="description" c="dimmed" size="sm" mb="sm">
        {description}
      </Text>
      {secret ? (
        <Group gap="sm" mb="sm">
          <Code>{secret}</Code>
          <CopyTextButton value={secret} />
        </Group>
      ) : (
        <Text size="sm" mb="sm">
          {t(($) => $.settings.identitySecret.none)}
        </Text>
      )}
      <HighlightedCode code={sample.code} language={sample.language} />
      <Button
        mt="sm"
        variant={secret ? 'default' : 'filled'}
        loading={regenerate.isPending}
        disabled={query.isPending}
        onClick={onGenerate}
      >
        {secret
          ? t(($) => $.settings.identitySecret.regenerate)
          : t(($) => $.settings.identitySecret.generate)}
      </Button>
    </Box>
  )
}

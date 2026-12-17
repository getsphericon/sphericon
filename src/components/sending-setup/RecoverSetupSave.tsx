import { Alert, Button, Group, Stack, Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

export function RecoverSetupSave({
  candidates,
  loading,
  failed,
  onCheck,
  onStartOver,
}: {
  candidates: { id: string; name: string; select: () => void }[]
  loading: boolean
  failed: boolean
  onCheck: () => void
  onStartOver: () => void
}) {
  const { t } = useTranslation()
  return (
    <Stack>
      <Alert title={t(($) => $.settings.sendingProviders.saveUnconfirmed)}>
        {t(($) => $.settings.sendingProviders.recoverSave)}
      </Alert>
      {!loading && !failed && candidates.length === 0 && (
        <Text>{t(($) => $.settings.sendingProviders.noSavedSetup)}</Text>
      )}
      {!failed &&
        candidates.map((candidate) => (
          <Button
            key={candidate.id}
            variant="default"
            disabled={loading}
            onClick={candidate.select}
          >
            {candidate.name}
          </Button>
        ))}
      <Group>
        <Button variant="default" loading={loading} onClick={onCheck}>
          {t(($) => $.settings.sendingProviders.checkSavedSetup)}
        </Button>
        {!failed && candidates.length === 0 && (
          <Button disabled={loading} onClick={onStartOver}>
            {t(($) => $.settings.sendingProviders.startSetupOver)}
          </Button>
        )}
      </Group>
    </Stack>
  )
}

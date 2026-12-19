import { Button } from '@mantine/core'
import { useTranslation } from 'react-i18next'

export function SubmissionRecoveryActions({
  checking,
  retry,
  startOver,
  onCheck,
  onResume,
}: {
  checking: boolean
  retry: boolean
  startOver: boolean
  onCheck: () => void
  onResume: (startOver: boolean) => void
}) {
  const { t } = useTranslation()
  return (
    <>
      <Button variant="default" loading={checking} onClick={onCheck}>
        {t(($) => $.settings.sendingProviders.checkSavedSetup)}
      </Button>
      {(retry || startOver) && (
        <Button onClick={() => onResume(startOver)}>
          {retry
            ? t(($) => $.settings.sendingProviders.accountSubmission.retry)
            : t(($) => $.settings.sendingProviders.startSetupOver)}
        </Button>
      )}
    </>
  )
}

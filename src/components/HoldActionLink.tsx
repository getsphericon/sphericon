import { Button } from '@mantine/core'
import { useTranslation } from 'react-i18next'

// HoldActionLink leads to where the setter of a Staff hold says it can be resolved.
export function HoldActionLink({ actionUrl }: { actionUrl: string }) {
  const { t } = useTranslation()
  return (
    <Button component="a" href={actionUrl} variant="default">
      {t(($) => $.workspaceHold.actionLink)}
    </Button>
  )
}

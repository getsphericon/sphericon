import { useTranslation } from 'react-i18next'

import { FigureConfidence } from '../../generated/site-orval/models.ts'

export function useOpenFigureConfidence() {
  const { t } = useTranslation()
  const labels = {
    [FigureConfidence.low]: t(($) => $.openFigure.low),
  } satisfies Record<FigureConfidence, string>
  return (confidence: FigureConfidence) => labels[confidence]
}

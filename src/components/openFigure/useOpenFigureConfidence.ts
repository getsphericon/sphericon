import { useTranslation } from 'react-i18next'

import { FigureConfidence } from '../../generated/site/types.gen.ts'

export function useOpenFigureConfidence() {
  const { t } = useTranslation()
  const labels = {
    [FigureConfidence.LOW]: t(($) => $.openFigure.low),
  } satisfies Record<FigureConfidence, string>
  return (confidence: FigureConfidence) => labels[confidence]
}

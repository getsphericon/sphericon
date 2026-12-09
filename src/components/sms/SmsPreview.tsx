import { Box } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { fillSampleTags } from '../../utils/mergeTags.ts'
import { SmsMessage } from './SmsMessage.tsx'

// SmsPreview shows an SMS for the sample Contact: its merge tags filled in as they are, since an
// SMS escapes nothing. It is a figure named as the Preview is titled.
export function SmsPreview({ text }: { text: string }) {
  const { t } = useTranslation()
  return (
    <Box component="figure" m={0} aria-label={t(($) => $.messageEditor.previewTitle)}>
      <SmsMessage text={fillSampleTags(text)} />
    </Box>
  )
}

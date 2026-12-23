import { IconChartBar } from '@tabler/icons-react'

import { CenteredEmptyState } from '../../../components/CenteredEmptyState.tsx'
import { Icon } from '../../../components/Icon.tsx'

// ReportEmptyState stands in for a Channel's series when the range sent nothing on it, at the
// chart's height so the report keeps its layout.
export function ReportEmptyState({ title }: { title: string }) {
  return <CenteredEmptyState height={260} icon={<Icon icon={IconChartBar} />} title={title} />
}

import { Card, DataList, Group, Stack, Title } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { CopyTextButton } from '../components/CopyTextButton.tsx'
import type { StaffInstanceBuild } from '../generated/staff-orval/models.ts'
import { formatDateTime } from './format.ts'

// The build the Instance runs, with the line of `sphericon version` to copy into a bug report
// (ADR 0034). A build that does not know its commit or its date shows a hyphen for it.
export function BuildCard({ build }: { build: StaffInstanceBuild }) {
  const { t } = useTranslation()

  return (
    <Card withBorder>
      <Stack gap="sm">
        <Title order={2}>{t(($) => $.console.instance.build.title)}</Title>
        <DataList>
          <DataList.Item>
            <DataList.ItemLabel>{t(($) => $.console.instance.build.version)}</DataList.ItemLabel>
            <DataList.ItemValue>{build.version}</DataList.ItemValue>
          </DataList.Item>
          <DataList.Item>
            <DataList.ItemLabel>{t(($) => $.console.instance.build.commit)}</DataList.ItemLabel>
            <DataList.ItemValue>{build.commit ?? '-'}</DataList.ItemValue>
          </DataList.Item>
          <DataList.Item>
            <DataList.ItemLabel>{t(($) => $.console.instance.build.builtAt)}</DataList.ItemLabel>
            <DataList.ItemValue>
              {build.builtAt ? formatDateTime(build.builtAt) : '-'}
            </DataList.ItemValue>
          </DataList.Item>
        </DataList>
        <Group>
          <CopyTextButton value={build.line} label={t(($) => $.console.instance.build.copy)} />
        </Group>
      </Stack>
    </Card>
  )
}

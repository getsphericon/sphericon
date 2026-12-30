import { Button, Group, Menu, Stack, Tooltip } from '@mantine/core'
import { IconPlayerStop } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'

import { Icon } from '../../../../components/Icon.tsx'
import { ResourceActionsChevron } from '../../../../components/ResourceActionsChevron.tsx'
import { Setting } from '../../../../components/Setting.tsx'
import { FormActions } from '../../../../forms/FormActions.tsx'
import { refusedBy } from '../../../../forms/refusals.ts'
import type { Refused } from '../../../../forms/refusals.ts'
import { SaveForm } from '../../../../forms/SaveForm.tsx'
import { useAppForm } from '../../../../forms/useAppForm.ts'
import { SiteUpdateWarehouseFeedInput as zSiteUpdateWarehouseFeedInput } from '../../../../generated/site-orval/forms.ts'
import type {
  SiteUpdateWarehouseFeedInput,
  SiteWarehouseFeedSettings,
} from '../../../../generated/site-orval/models.ts'
import {
  useSiteWarehouseFeedsLoad,
  useSiteWarehouseFeedsPause,
  useSiteWarehouseFeedsResume,
  useSiteWarehouseFeedsTurnOff,
  useSiteWarehouseFeedsUpdate,
} from '../../../../generated/site-orval/site-warehouse-feeds/site-warehouse-feeds.ts'
import { useConfirmation } from '../../../../hooks/useConfirmation.tsx'
import { useMutationFeedback } from '../../../../hooks/useMutationFeedback.ts'
import { WarehouseFeedIntervalField } from './WarehouseFeedIntervalField.tsx'
import { useIntervalLabels } from './warehouseFeedIntervals.ts'
import { WarehouseFeedStartOver } from './WarehouseFeedStartOver.tsx'
import { askedLoad } from './warehouseFeedStatus.ts'

interface ControlsProps {
  workspaceId: string
  connectionId: string
  feed: SiteWarehouseFeedSettings
}

// What a Member who may manage integrations does with a feed that is turned on (ADR 0417).
export function WarehouseFeedActions({ workspaceId, connectionId, feed }: ControlsProps) {
  const { t } = useTranslation()
  const feedback = useMutationFeedback()
  const confirm = useConfirmation()
  const target = { workspaceId, connectionId }
  const started = {
    all: t(($) => $.settings.warehouseFeed.loadStarted),
    some: t(($) => $.settings.warehouseFeed.loadStartedPartly),
    none: t(($) => $.settings.warehouseFeed.loadWaits),
  }
  const load = useSiteWarehouseFeedsLoad({
    mutation: {
      onSuccess: (answer) => feedback.success(started[askedLoad(answer.feed?.tables ?? [])]),
      onError: (error) =>
        feedback.error(
          error,
          t(($) => $.settings.warehouseFeed.loadNowError),
        ),
    },
  })
  const pause = useSiteWarehouseFeedsPause({
    mutation: {
      onSuccess: () => feedback.success(t(($) => $.settings.warehouseFeed.pausedNow)),
      onError: (error) =>
        feedback.error(
          error,
          t(($) => $.settings.warehouseFeed.pauseError),
        ),
    },
  })
  const resume = useSiteWarehouseFeedsResume({
    mutation: {
      onSuccess: () => feedback.success(t(($) => $.settings.warehouseFeed.resumed)),
      onError: (error) =>
        feedback.error(
          error,
          t(($) => $.settings.warehouseFeed.resumeError),
        ),
    },
  })
  const turnOff = useSiteWarehouseFeedsTurnOff({
    mutation: {
      onSuccess: () => feedback.success(t(($) => $.settings.warehouseFeed.turnedOff)),
      onError: (error) =>
        feedback.error(
          error,
          t(($) => $.settings.warehouseFeed.turnOffError),
        ),
    },
  })
  const askTurnOff = () =>
    confirm({
      title: t(($) => $.settings.warehouseFeed.turnOffTitle),
      description: t(($) => $.settings.warehouseFeed.turnOffDescription),
      confirmLabel: t(($) => $.settings.warehouseFeed.turnOff),
      onConfirm: () => turnOff.mutate(target),
    })
  return (
    <Group gap="xs">
      {feed.state === 'paused' ? (
        <>
          <Tooltip
            label={t(($) => $.settings.warehouseFeed.availableOnceResumed)}
            events={{ hover: true, focus: true, touch: true }}
          >
            <Button
              variant="default"
              data-disabled
              aria-disabled
              onClick={(event) => event.preventDefault()}
            >
              {t(($) => $.settings.warehouseFeed.loadNow)}
            </Button>
          </Tooltip>
          <Button
            variant="default"
            loading={resume.isPending}
            onClick={() => resume.mutate(target)}
          >
            {t(($) => $.settings.warehouseFeed.resume)}
          </Button>
        </>
      ) : (
        <>
          <Button variant="default" loading={load.isPending} onClick={() => load.mutate(target)}>
            {t(($) => $.settings.warehouseFeed.loadNow)}
          </Button>
          <Button variant="default" loading={pause.isPending} onClick={() => pause.mutate(target)}>
            {t(($) => $.settings.warehouseFeed.pause)}
          </Button>
        </>
      )}
      <ResourceActionsChevron label={t(($) => $.settings.warehouseFeed.actions)}>
        <WarehouseFeedStartOver {...target} paused={feed.state === 'paused'} />
        <Menu.Item
          leftSection={<Icon icon={IconPlayerStop} />}
          disabled={turnOff.isPending}
          onClick={askTurnOff}
        >
          {t(($) => $.settings.warehouseFeed.turnOff)}
        </Menu.Item>
      </ResourceActionsChevron>
    </Group>
  )
}

// The interval of a feed that is turned on, with a pencil for who may change it.
export function WarehouseFeedIntervalSetting({
  canManage,
  ...props
}: ControlsProps & { canManage: boolean }) {
  const { t } = useTranslation()
  const labels = useIntervalLabels()
  return (
    <Setting
      label={t(($) => $.settings.warehouseFeed.interval)}
      value={labels[props.feed.interval]}
      editLabel={canManage ? t(($) => $.settings.warehouseFeed.editInterval) : undefined}
      errorTitle={t(($) => $.settings.warehouseFeed.loadError)}
      renderForm={(close) => <IntervalForm {...props} onClose={close} />}
    />
  )
}

function IntervalForm({
  workspaceId,
  connectionId,
  feed,
  onClose,
}: ControlsProps & { onClose: () => void }) {
  const { t } = useTranslation()
  const feedback = useMutationFeedback()
  const initial: SiteUpdateWarehouseFeedInput = { interval: feed.interval }
  const form = useAppForm({
    defaultValues: initial,
    validators: {
      onDynamic: zSiteUpdateWarehouseFeedInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, save(value)),
    },
  })
  const update = useSiteWarehouseFeedsUpdate({
    mutation: {
      onSuccess: () => {
        feedback.success(t(($) => $.settings.warehouseFeed.intervalSaved))
        onClose()
      },
      onError: (error) =>
        feedback.error(
          error,
          t(($) => $.settings.warehouseFeed.intervalError),
          form,
        ),
    },
  })
  async function save(data: SiteUpdateWarehouseFeedInput) {
    return update.mutateAsync({ workspaceId, connectionId, data })
  }
  return (
    <>
      <SaveForm form={form} pending={update.isPending}>
        <Stack>
          <WarehouseFeedIntervalField form={form} fields={{ interval: 'interval' }} />
          <FormActions loading={update.isPending} onCancel={onClose} />
        </Stack>
      </SaveForm>
      <form.AppForm>
        <form.LeaveGuard message={t(($) => $.leave.message)} pending={update.isPending} />
      </form.AppForm>
    </>
  )
}

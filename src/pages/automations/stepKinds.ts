import {
  IconArrowsSplit,
  IconBolt,
  IconBrandTelegram,
  IconBrandWhatsapp,
  IconCalendarTime,
  IconBellRinging,
  IconClock,
  IconDatabaseEdit,
  IconUserPlus,
  IconFlag,
  IconGitBranch,
  IconHourglass,
  IconMail,
  IconMailOff,
  IconMessage,
  IconPuzzle,
  IconTag,
  IconTagOff,
  IconWebhook,
} from '@tabler/icons-react'
import type { Icon } from '@tabler/icons-react'
import { useCallback, useMemo } from 'react'
import { useTranslation } from 'react-i18next'

import type { FlowStep, InsertedKind } from './definition.ts'

export interface StepKindInfo {
  label: string
  icon: Icon
}

// useStepKinds names each kind a person puts on the canvas and gives it an icon, in the order the
// insertion menu offers them. It is the same object until the language changes.
export function useStepKinds(): Record<InsertedKind, StepKindInfo> {
  const { t } = useTranslation()
  return useMemo(
    () => ({
      email: {
        label: t(($) => $.automations.stepEmail),
        icon: IconMail,
      },
      telegram: {
        label: t(($) => $.automations.stepTelegram),
        icon: IconBrandTelegram,
      },
      sms: {
        label: t(($) => $.automations.stepSms),
        icon: IconMessage,
      },
      whatsapp: {
        label: t(($) => $.automations.stepWhatsApp),
        icon: IconBrandWhatsapp,
      },
      wait: {
        label: t(($) => $.automations.stepWait),
        icon: IconClock,
      },
      wait_until: {
        label: t(($) => $.automations.stepWaitUntil),
        icon: IconCalendarTime,
      },
      wait_for_event: {
        label: t(($) => $.automations.stepWaitForEvent),
        icon: IconHourglass,
      },
      apply_tag: {
        label: t(($) => $.automations.stepApplyTag),
        icon: IconTag,
      },
      remove_tag: {
        label: t(($) => $.automations.stepRemoveTag),
        icon: IconTagOff,
      },
      set_field: {
        label: t(($) => $.automations.stepSetField),
        icon: IconDatabaseEdit,
      },
      enroll: {
        label: t(($) => $.automations.stepEnroll),
        icon: IconUserPlus,
      },
      notify: {
        label: t(($) => $.automations.stepNotify),
        icon: IconBellRinging,
      },
      record_opt_out: {
        label: t(($) => $.automations.stepRecordOptOut),
        icon: IconMailOff,
      },
      http: {
        label: t(($) => $.automations.stepHttp),
        icon: IconWebhook,
      },
      branch: {
        label: t(($) => $.automations.stepBranch),
        icon: IconGitBranch,
      },
      split: {
        label: t(($) => $.automations.stepSplit),
        icon: IconArrowsSplit,
      },
      end: {
        label: t(($) => $.automations.stepEnd),
        icon: IconFlag,
      },
    }),
    [t],
  )
}

// The kinds in the order the insertion menu offers them. An End finishes its path, so it is
// offered only at a path's end.
export function insertableKinds(kinds: Record<InsertedKind, StepKindInfo>, pathEnd: boolean) {
  return Object.keys(kinds).flatMap((kind) =>
    isKind(kinds, kind) && (pathEnd || kind !== 'end') ? [{ kind, ...kinds[kind] }] : [],
  )
}

function isKind(kinds: Record<InsertedKind, StepKindInfo>, kind: string): kind is InsertedKind {
  return Object.hasOwn(kinds, kind)
}

// useStepKindLabel names a Step's kind by its type as stored: a kind newer than the editor is named by
// that type.
export function useStepKindLabel(): (type: string) => string {
  const kinds = useStepKinds()
  return (type) => (isKind(kinds, type) ? kinds[type].label : type)
}

export const TRIGGER_ICON = IconBolt

// useStepInfo is what a node shows of its Step: its kind's name and icon. A kind newer than the
// editor is named by its type as stored. It is the same function until the language changes.
export function useStepInfo(): (step: FlowStep) => { label: string; icon: Icon } {
  const kinds = useStepKinds()
  return useCallback(
    (step: FlowStep) =>
      step.kind === 'kept' ? { label: step.step.type, icon: IconPuzzle } : kinds[step.kind],
    [kinds],
  )
}

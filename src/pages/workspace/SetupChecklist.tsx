import {
  Badge,
  Button,
  Group,
  Menu,
  Paper,
  Progress,
  Stack,
  Text,
  ThemeIcon,
  Title,
} from '@mantine/core'
import {
  IconCheck,
  IconChevronDown,
  IconCircle,
  IconMail,
  IconMessage,
  IconPlug,
  IconSend,
} from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'

import { headerControl } from '../../components/headerControl.ts'
import { MenuItemLink } from '../../components/RouterLink.tsx'
import type { SiteSetupProgress } from '../../generated/site/types.gen.ts'
import { Route as emailRoute } from '../../routes/workspaces/$workspaceId/settings/email.tsx'
import { Route as smsRoute } from '../../routes/workspaces/$workspaceId/settings/sms.tsx'
import { Route as telegramRoute } from '../../routes/workspaces/$workspaceId/settings/telegram.tsx'

function ConnectChannelMenu({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  const choices = [
    { to: emailRoute.to, label: t(($) => $.settings.integrations.channels.email), Icon: IconMail },
    { to: smsRoute.to, label: t(($) => $.settings.integrations.channels.sms), Icon: IconMessage },
    {
      to: telegramRoute.to,
      label: t(($) => $.settings.integrations.channels.telegram),
      Icon: IconSend,
    },
  ]

  return (
    <Menu position="bottom-end">
      <Menu.Target>
        <Button
          {...headerControl}
          leftSection={<IconPlug size={14} aria-hidden />}
          rightSection={<IconChevronDown size={14} aria-hidden />}
        >
          {t(($) => $.setupChecklist.connect)}
        </Button>
      </Menu.Target>
      <Menu.Dropdown>
        {choices.map(({ to, label, Icon }) => (
          <MenuItemLink
            key={to}
            to={to}
            params={{ workspaceId }}
            leftSection={<Icon size={14} aria-hidden />}
          >
            {label}
          </MenuItemLink>
        ))}
      </Menu.Dropdown>
    </Menu>
  )
}

export function SetupChecklist({
  workspaceId,
  checklist,
}: {
  workspaceId: string
  checklist: SiteSetupProgress
}) {
  const { t } = useTranslation()
  const steps = [
    {
      title: t(($) => $.setupChecklist.steps.integration.title),
      description: t(($) => $.setupChecklist.steps.integration.description),
      done: checklist.steps.integration === 'done',
      action: <ConnectChannelMenu workspaceId={workspaceId} />,
    },
    {
      title: t(($) => $.setupChecklist.steps.contact.title),
      description: t(($) => $.setupChecklist.steps.contact.description),
      done: checklist.steps.contact === 'done',
    },
  ]
  const completed = steps.filter((step) => step.done).length
  const progress = t(($) => $.setupChecklist.progress, { completed, total: steps.length })

  return (
    <Paper component="section" withBorder radius="md" p={{ base: 'md', sm: 'lg' }}>
      <Stack gap="lg">
        <Stack gap="xs">
          <Group justify="space-between" align="baseline" gap="xs">
            <Title order={3}>{t(($) => $.setupChecklist.title)}</Title>
            <Text size="sm" c="dimmed" aria-hidden>
              {progress}
            </Text>
          </Group>
          <Progress
            aria-label={t(($) => $.setupChecklist.progressLabel)}
            aria-valuetext={progress}
            value={(completed / steps.length) * 100}
            color="teal"
            size="sm"
          />
        </Stack>
        <Stack component="ul" gap="sm" m={0} p={0}>
          {steps.map(({ title, description, done, action }) => (
            <Group
              component="li"
              key={title}
              justify="space-between"
              wrap="nowrap"
              gap="xs"
              mih={42}
            >
              <Group gap="sm" wrap="nowrap" align="flex-start">
                <ThemeIcon variant="light" color={done ? 'teal' : 'gray'} size="sm" radius="xl">
                  {done ? (
                    <IconCheck size={13} aria-hidden />
                  ) : (
                    <IconCircle size={13} aria-hidden />
                  )}
                </ThemeIcon>
                <Stack gap={2}>
                  <Text size="sm" fw={500}>
                    {title}
                  </Text>
                  <Text size="sm" c="dimmed">
                    {description}
                  </Text>
                </Stack>
              </Group>
              {!done && action ? (
                action
              ) : (
                <Badge variant="light" color={done ? 'teal' : 'gray'}>
                  {done ? t(($) => $.setupChecklist.done) : t(($) => $.setupChecklist.todo)}
                </Badge>
              )}
            </Group>
          ))}
        </Stack>
      </Stack>
    </Paper>
  )
}

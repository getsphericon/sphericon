import { Alert, Group, Select, Stack, Text } from '@mantine/core'
import { useSelector } from '@tanstack/react-form'
import { useTranslation } from 'react-i18next'

import { shownError } from '../../forms/fieldState.ts'
import { withFieldGroup } from '../../forms/useAppForm.ts'
import { useSiteIntegrationsListWhatsAppTemplates } from '../../generated/site-orval/site-integrations/site-integrations.ts'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { NOTHING_BOUND } from '../../utils/mergeTags.ts'
import type { BoundTags } from '../../utils/mergeTags.ts'
import { MESSAGE_WIDTH } from '../../utils/messageWidth.ts'
import { ApiErrorAlert } from '../ApiErrorAlert.tsx'
import { BlockSkeleton } from '../Skeletons.tsx'
import { TaggedInput } from './TaggedInput.tsx'
import { WhatsAppMessage } from './WhatsAppMessage.tsx'
import { WhatsAppPreview } from './WhatsAppPreview.tsx'
import {
  contentOfTemplate,
  lacksOptOut,
  mayBeLink,
  NO_TEMPLATE,
  templateKey,
  usesUnsubscribeLink,
} from './whatsappTemplate.ts'

// What a surface gives the fields: the Integration whose templates are offered and the tags it binds
// beyond the Contact's.
const noProps: { integrationId: string; bound: BoundTags } = {
  integrationId: '',
  bound: NOTHING_BOUND,
}

// WhatsAppContentEditor is the fields of a WhatsApp message (ADR 0078), for every form that holds
// one: the template, picked among the Integration's approved marketing ones as Meta has them now,
// and a Liquid expression for each value it takes. The text is Meta's and is only shown.
export const WhatsAppContentEditor = withFieldGroup({
  defaultValues: NO_TEMPLATE,
  props: noProps,
  render: function Render({ group, integrationId, bound }) {
    const { t } = useTranslation()
    const { workspaceId } = workspaceRoute.useParams()
    // Read from Meta each time the editor opens: the app keeps no copy.
    const templates = useSiteIntegrationsListWhatsAppTemplates(workspaceId, integrationId, {
      query: { staleTime: 0 },
    })
    const content = useSelector(group.store, (state) => state.values)
    const chosen = templates.data?.items.find(
      (item) => item.name === content.templateName && item.language === content.templateLanguage,
    )
    const key = content.templateName
      ? templateKey(content.templateName, content.templateLanguage)
      : null

    function pick(picked: string | null) {
      const template = templates.data?.items.find(
        (item) => templateKey(item.name, item.language) === picked,
      )
      if (!template) {
        return
      }
      const next = contentOfTemplate(template)
      group.setFieldValue('templateName', next.templateName)
      group.setFieldValue('templateLanguage', next.templateLanguage)
      group.setFieldValue('body', next.body)
      // A part the template has none of is left out: the contract refuses one that is undefined.
      if (next.headerText) {
        group.setFieldValue('headerText', next.headerText)
      } else {
        group.deleteField('headerText')
      }
      if (next.headerMedia) {
        group.setFieldValue('headerMedia', next.headerMedia)
      } else {
        group.deleteField('headerMedia')
      }
      group.setFieldValue('buttons', next.buttons)
    }

    if (templates.isPending) {
      return <BlockSkeleton />
    }
    if (templates.isError) {
      return (
        <ApiErrorAlert error={templates.error} title={t(($) => $.whatsappEditor.loadFailedTitle)} />
      )
    }

    return (
      <Stack gap="sm" maw={MESSAGE_WIDTH}>
        <group.AppField name="templateName">
          {(field) => (
            <Select
              label={t(($) => $.whatsappEditor.template)}
              description={t(($) => $.whatsappEditor.metaText)}
              placeholder={t(($) => $.whatsappEditor.templatePlaceholder)}
              nothingFoundMessage={t(($) => $.whatsappEditor.noTemplates)}
              searchable
              data={templates.data.items.map(({ name, language }) => ({
                value: templateKey(name, language),
                label: `${name} (${language})`,
              }))}
              value={key}
              onChange={pick}
              error={
                key && !chosen
                  ? t(($) => $.whatsappEditor.unavailable, {
                      name: content.templateName,
                      language: content.templateLanguage,
                    })
                  : shownError(field.state.meta)
              }
            />
          )}
        </group.AppField>
        {chosen ? (
          <>
            <Group justify="flex-end">
              <WhatsAppPreview template={chosen} content={() => group.state.values} />
            </Group>
            <WhatsAppMessage template={chosen} />
            {lacksOptOut(chosen) ? (
              <Alert variant="light" color="yellow">
                {t(($) => $.whatsappEditor.noOptOutButton)}
              </Alert>
            ) : null}
          </>
        ) : null}
        {content.headerMedia ? (
          <group.AppField name="headerMedia.url">
            {() => (
              <TaggedInput
                label={t(($) => $.whatsappEditor.mediaUrl[content.headerMedia?.kind ?? 'image'])}
                bound={bound}
              />
            )}
          </group.AppField>
        ) : null}
        {content.headerText ? (
          <group.AppField name="headerText.value">
            {() => (
              <TaggedInput
                label={t(($) => $.whatsappEditor.headerValue, {
                  placeholder: content.headerText?.placeholder ?? '',
                })}
                bound={bound}
              />
            )}
          </group.AppField>
        ) : null}
        {content.body.map((variable, i) => (
          <group.AppField key={variable.placeholder} name={`body[${i}].value`}>
            {() => (
              <TaggedInput
                label={t(($) => $.whatsappEditor.bodyValue, { placeholder: variable.placeholder })}
                bound={bound}
              />
            )}
          </group.AppField>
        ))}
        {content.buttons.map((button, i) => {
          const templateButton = chosen?.buttons.find(({ index }) => index === button.index)
          const unsubscribes = usesUnsubscribeLink(button.suffix)
          const broken = unsubscribes && templateButton?.breaksUnsubscribeLink === true
          // Neither opened nor broken: the whole link is added to the button's address.
          const appended =
            unsubscribes &&
            templateButton?.breaksUnsubscribeLink === false &&
            !templateButton.opensUnsubscribeLink
          const untracked =
            !unsubscribes && templateButton?.tracksSuffix === false && mayBeLink(button.suffix)
          const notes = {
            appended: t(($) => $.whatsappEditor.buttonSuffixUnsubscribeAppended, {
              url: button.url,
            }),
            untracked: t(($) => $.whatsappEditor.buttonSuffixUntracked, { url: button.url }),
          }
          return (
            <group.AppField key={button.index} name={`buttons[${i}].suffix`}>
              {() => (
                <TaggedInput
                  label={t(($) => $.whatsappEditor.buttonSuffix, {
                    button: templateButton?.text ?? '',
                  })}
                  description={
                    (appended && notes.appended) || (untracked && notes.untracked) || undefined
                  }
                  problem={
                    broken
                      ? t(($) => $.whatsappEditor.buttonSuffixUnsubscribeBroken, {
                          url: button.url,
                        })
                      : undefined
                  }
                  bound={bound}
                />
              )}
            </group.AppField>
          )
        })}
        {content.buttons.length > 0 ? (
          <Text size="sm" c="dimmed">
            {t(($) => $.whatsappEditor.buttonSuffixHint)}
          </Text>
        ) : null}
      </Stack>
    )
  },
})

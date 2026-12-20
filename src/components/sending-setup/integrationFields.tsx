import { useSelector } from '@tanstack/react-form'
import type { ComponentProps } from 'react'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { withFieldGroup } from '../../forms/useAppForm.ts'
import type {
  zFirstSenderConfigInput,
  zSiteIntegrationConfigInput,
} from '../../generated/site/zod.gen.ts'
import { QueryBoundary } from '../QueryBoundary.tsx'
import { BlockSkeleton } from '../Skeletons.tsx'
import { senderFieldRequired } from './providerSetup.ts'
import type { ConnectTile } from './providerSetup.ts'
import { SenderConnections } from './SenderConnections.tsx'
import { SenderGuideLink } from './SetupGuideLink.tsx'

// An Integration's sender configuration as the form holds it.
type ConfigValues = z.input<typeof zSiteIntegrationConfigInput | typeof zFirstSenderConfigInput>

const initialConfig: { config: ConfigValues } = { config: { kind: 'connectedTelegram' } }

// Which of a sender's fields a form draws: the required ones, with no default, up front, the rest
// under Advanced settings (ADR 0299), or all of them where a form has no such split.
export type SenderSection = 'all' | 'required' | 'advanced'

// The section a form without the split takes, typed as the section it is (a literal widens to string in the props).
const startingProps: { section: SenderSection } = { section: 'all' }

// Whether the section holds a field, by its schema alone (senderFieldRequired).
function inSection(section: SenderSection, kind: ConnectTile, name: string) {
  return (
    section === 'all' ||
    (senderFieldRequired(kind, name) ? section === 'required' : section === 'advanced')
  )
}

const connectionProps: Pick<ComponentProps<typeof SenderConnections>, 'workspaceId'> = {
  workspaceId: '',
}

// Shared sender settings for creation and editing. Account authorization lives in Connections.
export const ConfigFields = withFieldGroup({
  defaultValues: initialConfig,
  props: {
    ...connectionProps,
    ...startingProps,
    fixedConnection: false,
  },
  render: function Render({ group, workspaceId, section, fixedConnection }) {
    const { t } = useTranslation()
    const currentConfig: ConfigValues & { connectionId?: string } = useSelector(
      group.store,
      (state) => state.values.config,
    )
    if (currentConfig.kind === 'generic') {
      // A generic sender is drawn from its Provider's use schema (GenericSenderForm), not here.
      return null
    }
    const { kind, connectionId } = currentConfig
    const shows = (name: string) => inSection(section, kind, name)

    // The choice of the sender's Connection and the guide to its Provider. The step that fixes the
    // Connection heads the form with both (ProviderHeader).
    const connection = (onChange?: (connectionId: string) => void) =>
      fixedConnection || connectionId === undefined || !shows('connectionId') ? null : (
        <>
          <QueryBoundary
            fallback={<BlockSkeleton />}
            errorTitle={t(($) => $.settings.connections.loadError)}
          >
            <SenderConnections workspaceId={workspaceId} kind={kind}>
              {(options) => (
                <group.AppField
                  name="config.connectionId"
                  listeners={{
                    onChange: ({ value }) => {
                      if (value !== undefined) {
                        onChange?.(value)
                      }
                    },
                  }}
                >
                  {(field) => (
                    <field.SelectField
                      label={t(($) => $.settings.integrations.fields.connection)}
                      data={options}
                      allowDeselect={false}
                      required
                    />
                  )}
                </group.AppField>
              )}
            </SenderConnections>
          </QueryBoundary>
          <SenderGuideLink workspaceId={workspaceId} connectionId={connectionId} />
        </>
      )

    return connection()
  },
})

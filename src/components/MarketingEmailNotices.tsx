import { ConsentStatementNotice } from './ConsentStatementNotice.tsx'
import { PostalAddressNotice } from './PostalAddressNotice.tsx'

// MarketingEmailNotices are the Content checks of what arming marketing email needs of the
// Workspace (ADR 0156, ADR 0268): a postal address and, where the Instance asks for one, a Consent
// statement. Each says so before the Schedule, Send or Publish is refused, and links to the setting.
export function MarketingEmailNotices({ workspaceId }: { workspaceId: string }) {
  return (
    <>
      <PostalAddressNotice workspaceId={workspaceId} />
      <ConsentStatementNotice workspaceId={workspaceId} />
    </>
  )
}

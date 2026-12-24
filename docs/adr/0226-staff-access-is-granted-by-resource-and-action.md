---
status: accepted
build: [2378, 2379, 2380, 2381, 2382, 2383, 2384, 2385]
---

# Staff access is granted by resource and action

Staff manage Instance settings and can perform privileged operations across Workspaces. Giving each
Staff member the same access makes it unsafe to delegate only one of those duties. The Instance
manages Staff invitations and access in the Staff console on every Instance. The CLI bootstraps the
first Staff member and provides recovery when nobody can sign in.

## Authorization

- A **Staff permission** names a resource type and an action. Permissions are granted directly to
  Staff members. Every protected operation checks its required permission on the server using
  current grants. An operation without an applicable grant is denied.
- Separate viewing a resource from changing it. For example, viewing Workspaces, suspending
  sending, setting a Staff hold, setting a Send cap, and retrying a Job are separately grantable.
  Inviting a Staff member, disabling an account, and granting or revoking access are separate
  actions too.
- A Workspace permission covers all Workspaces for that Staff operation, including the Workspace
  selected for [Instance activity Events](0225-staff-choose-a-workspace-for-instance-activity-events.md).
  Staff change that destination under a separate Instance permission. Membership permissions
  in the selected Workspace determine access to its Events.
- A Staff member who can grant access can grant only permissions they currently hold, within
  their own scope. Each grant belongs to its recipient and can be revoked independently.
  Revoking a grant changes authorization on the recipient's next request. Disabling a Staff
  member ends all their sessions and prevents sign-in. Preserve the Staff member's audit identity.

## Invitations and recovery

- The CLI gives the first Staff member the complete initial set of permissions. The console
  protects the last enabled Staff member with confirmed TOTP who can invite Staff and manage
  access from losing that ability. A pending invitation does not count.
- A **Staff invitation** fixes the email address and initial permissions. At most one invitation
  per address is active. Reissuing it invalidates the previous link. It expires after 24 hours,
  and canceling it also stops an activation in progress.
- An invitation belongs to the Staff member who is shown its link: whoever issued it, or reissued it
  last. It ends, recorded as canceled, when they may no longer issue it: they are disabled, or a
  grant it takes is revoked (inviting, and for one that carries permissions granting access and each
  of those permissions). The link stays with them, as with a Workspace Invitation
  ([0354](0354-invitations-and-a-join-link-work-only-while-their-author-may-invite.md)).
- Send the invitation through the System sender when configured. Without it, the inviter can copy
  the one-use link and deliver it directly to the intended recipient. The invitee sets a password
  and confirms TOTP. Only then is the invitation consumed, the account activated, and a Staff
  session issued. Password and TOTP are required on later sign-ins.
- Granting access, disabling a Staff member, and changing the Instance activity Events destination
  require TOTP confirmation within the preceding five minutes. The console prompts again when
  that period has passed.
- Password and TOTP recovery use the CLI and end all sessions for the same Staff member, preserving
  their grants and audit attribution. TOTP reset requires reenrollment at the next sign-in.
- A signed-in Staff member can change their own password or replace their authenticator with the
  current password and a fresh TOTP. The replacement takes effect after a code from the new
  authenticator is verified. Both changes end all sessions and require no Staff permission.
- Record invitations, account disabling, and grant changes in the
  [Instance audit log](0070-instance-level-staff-changes-go-to-the-instance-audit-log.md)
  in the same transaction as the change. Record who acted, the target, and the access changed.
  Keep passwords, invitation links, and TOTP secrets out of the log.

This amends ADR 0026's CLI-only creation and single set of Staff privileges. Staff members retain
their separate identity from [ADR 0008](0008-operator-separate-identity.md). The console and its
license boundaries follow [ADR 0063](0063-every-instance-has-a-staff-console-and-sign-up-is-always-open.md).

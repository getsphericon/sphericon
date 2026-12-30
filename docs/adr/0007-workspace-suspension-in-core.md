# Workspace suspension: the mechanism is the core's, the detector and the console over it are an Edition's

For abuse control on SaaS, an abusive sender must be stoppable before it torches the shared
sending reputation. We model this as a reversible `suspended` state on Workspace that
**freezes all outbound sending** (Broadcast, Automation, Transactional) while preserving
login, dashboard/API reads, and `/collect` tracking: a reputation-protection measure, not a
lockout, so the owner can still see the notice and appeal.

The **enforcement** lives in the **core** because the send path (in the binary) is the
only reliable choke point: a SaaS-layer gate in front of core would be bypassed by anything
calling the send path directly. So the core ships the mechanism: the `suspended` state with
its attribution (actor and reason), the send-path refusal, a notice to the owner in the console,
and the `sphericon workspace suspend` and `unsuspend` commands. The automated abuse detector and the
Staff console's sections across Workspaces belong to an Edition
([[0026-operator-console-and-abuse-detector]], [[0400-an-edition-is-a-module-outside-this-repository]]).

## Decisions

- **The refusal is a hold at the source, in Outbound send.** It is the **`Held`** outcome of the single
  Outbound send module ([[0015-outbound-send-single-chokepoint]]), checked for every message on all three
  surfaces. It is reversible and not a per-recipient skip: a Broadcast in flight pauses with its remaining
  recipients still pending and resumes on unsuspend, Automation Enrollments are held, and Transactional
  requests get a 4xx.
- **A Staff hold is a second reason for the same freeze**, answered by the same question and never merged
  with this one ([[0009-usage-metering-and-operator-holds]]).
- **A suspended Workspace admits nobody**, nor does one in its deletion window: not by a Join link, not by a
  Join domain and not by an Invitation. It sends no Invitation (Invite and Resend are refused, and one still
  queued is not mailed), and a pending Invitation link names nothing until the suspension is lifted or the
  Workspace restored. An Invitation's mail leaves by the Instance's System sender, under the Workspace's
  name, so it is part of what the freeze stops.

## Considered options

- **SaaS-layer gate** (rejected): no choke point in the binary; bypassable.
- **An entitlement state** (rejected): suspension is an abuse fact, not an entitlement; conflating
  them couples abuse control to whatever decides entitlements.

## Consequences

- An Instance without an Edition (typically one Workspace, doesn't police itself) gets the full mechanism
  and the command, and needs nothing more.
- The automated detector only fires above a minimum send volume (a complaint/bounce _rate_ is
  noise at low volume), notifies the owner, and is one-click reversible by a Staff member, which bounds
  the blast radius of a false positive on a legitimate sender.
- Impersonation is deferred ([[0008-operator-separate-identity]]).

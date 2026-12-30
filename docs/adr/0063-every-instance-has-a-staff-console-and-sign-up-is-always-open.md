# Every Instance has a Staff console, which holds the Instance's own settings

What belongs to an Instance rather than to a Workspace had no owner of its own: sign-up followed the
Mode ([[0060-an-instance-runs-in-one-mode]]), and the Telemetry report was set by the Owners of the
oldest Workspace, a rule that depends on who happened to create a Workspace first. What the Instance asks a
person to accept at sign-up ([[0062-sign-up-items-the-operator-sets-and-every-decision-is-recorded]]) is the
operator's to decide in every market, on a self-hosted Instance as much as on the SaaS. The people who
run an Instance already have an identity, the Staff member ([[0008-operator-separate-identity]]), so the
Staff member and the console are in the open core, on every Instance, and the console is where the Instance's
own settings live.

## Decisions

- **The Staff member, its sign-in and the Staff console run on every Instance**, in both Modes and
  without a License key. A Staff member is not a User and holds no Membership (ADR 0008).
  `sphericon staff create` makes the first one. Nobody needs one to try the product.
- **The console has core sections and Enterprise sections.** The core holds the Instance's own
  settings: its Sign-up items, the sign-up switch
  ([[0237-sign-up-follows-the-mode-and-a-bot-check-guards-what-anyone-can-trigger]]) and the Telemetry report
  ([[0032-instance-telemetry-report-and-release-check]]). The cross-Workspace
  views and actions of [[0026-operator-console-and-abuse-detector]] (Workspace metadata, suspension,
  the Abuse detector, Staff holds) and the Service credentials stay under the `staff` license feature,
  shown in the same console when the key has it.
- **The Staff surface is under `/ui-staff`** ([[0390-the-consoles-own-apis-are-under-ui-and-ui-staff]]). Its core
  routes answer on every Instance, its Enterprise routes answer 404 without the `staff` feature.
- **A Staff member needs `SPHERICON_STAFF_JWT_SECRET`**, the secret of the Staff member's session,
  set explicitly and distinct from `SPHERICON_JWT_SECRET`. Without it the Staff sign-in is off, the whole
  `/ui-staff` prefix answers 404, and `sphericon staff create` refuses, naming the variable to set.

## Considered options

- **Sign-up always open, on every Instance.** We did this and dropped it: it rested on a self-hosted Instance not
  facing the internet, and its Tracking domain and Form host must.
- **An Instance-admin flag on a User**: one login, but it is the global role on User that ADR 0008
  rejects; rejected.
- **A CLI for the Instance's settings on a self-hosted Instance, the console only on the SaaS**: two
  ways to do one thing, and a self-hoster writing legal texts from a shell; rejected.
- **Keep the console Enterprise**: a self-hoster without the key could not set what their market
  requires; rejected.

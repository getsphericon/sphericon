// Why a send is held: /site and /api show the same reasons.

namespace Sphericon;

/** Why a send is held (a Hold). A hold is reversible and not a failure: a held Broadcast keeps its
 * status and its remaining recipients send once it lifts, and an Automation's email steps wait. */
enum HoldReason {
  /** Sending is suspended for the workspace */
  workspace_suspended,

  /** The workspace is deleted and pending erasure */
  workspace_pending_deletion,

  /** Sending is on hold for the workspace */
  staff_hold,

  /** No email integration can send: the one named is disabled or archived, or there is no default */
  no_integration,

  /** The sender's Provider is not a Built-in provider and the sender has no connection, so there is no account to send through: it is held until a connection is attached to it (ADR 0327) */
  no_connection,

  /** The sender's domain is not a verified sending domain */
  unverified_domain,

  /** The provider has stopped sending from the connection's account: every integration through it is held (ADR 0327) */
  provider_stopped,

  /** The provider refused the connection's credentials or account at send time (a revoked bot token or API key, a suspended account, a sender the account cannot use): every integration through it is held until the connection is saved again with working credentials (ADR 0327) */
  provider_refused,

  /** The app cannot use the stored settings of the Connection (ADR 0349): a new authorization lifts it. */
  settings_unusable,

  /** An email broadcast's hard bounces reached the core's limits (at least 10, and at least 5% of what it sent): its remaining recipients wait until a member continues it in the console or cancels it (ADR 0269) */
  high_bounces,

  /** At least 10 of an SMS broadcast's texts were refused for their content, and those refusals reached at least 5% of the number sent. The remaining recipients wait for a member to continue or cancel in the console (ADR 0290). */
  content_refused,
}

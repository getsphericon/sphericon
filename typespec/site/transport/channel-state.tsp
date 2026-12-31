// A Channel state (ADR 0213): a Destination's standing on its Channel as a Broadcast meets it, one
// value read the same on every surface that shows or tests it.

namespace Sphericon;

/** A Destination's standing on its Channel as a Broadcast meets it (ADR 0213): `none` without a
 * Destination on the Channel, `may_receive` where a Broadcast reaches it, `needs_confirmation` where
 * the Channel asks a Confirmation it has not given, `not_verified` where an email address is not a
 * Verified address and the Workspace requires one, `opted_out` where it opted out of everything or
 * of Broadcasts, and `suppressed` where a Suppression stands. An opt-out of one Automation leaves it
 * `may_receive`. On Telegram a Contact reads as the chat that fares best. */
enum ChannelState {
  none,
  may_receive,
  needs_confirmation,
  not_verified,
  opted_out,
  suppressed,
}

/** A Channel a Contact has a Channel state on */
enum ChannelStateChannel {
  ...SiteAnalyticsChannel,
}

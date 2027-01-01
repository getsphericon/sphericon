namespace Sphericon;

/** What kind of row a refused removal names as a user of the row (ADR 0049). One value per kind
 * of live user a removal can find, so a client branches on it without parsing text. */
enum UsedByKind {
  /** A Broadcast that has not finished sending */
  broadcast,

  /** An active Broadcast series: its next issue would use the row (ADR 0135) */
  broadcastSeries,

  /** An Automation */
  automation,

  /** A Segment, through a rule that names a Tag */
  segment,

  /** A Segment whose running Contact erasure pinned a version that names the row; the erasure keeps re-checking Contacts against that version until it ends, whatever the segment's own condition names now */
  segmentErasure,

  /** An active Rule that uses the row, through a Condition leaf or an Action */
  rule,

  /** The active Enrollments of an Automation that is archived, as one entry carrying their count */
  enrollment,

  /** A published On-site form whose Segment audience pins a version that names the row, or a live one that sends the confirmation email from the Sending domain */
  onsiteForm,

  /** An Ad audience whose pinned Segment version names the row, or that uses the Segment (ADR 0402) */
  adAudience,

  /** A Result of the Workspace's Results list whose matcher names the row (ADR 0404) */
  workspaceResult,
}

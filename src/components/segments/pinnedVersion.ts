// Whether a Segment has a version newer than the one a use pinned (ADR 0316): a use that pinned
// none (a draft, which follows the latest) is never behind, and an unread latest version is not
// newer. The one comparison every place that shows a pin marks a newer version by.
export function isBehind(
  pinned: number | null | undefined,
  latest: number | undefined,
): latest is number {
  return pinned !== null && pinned !== undefined && latest !== undefined && latest > pinned
}

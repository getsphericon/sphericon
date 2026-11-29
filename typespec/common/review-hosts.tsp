import "../lib/main.tsp";

// The hosts a message's links and images reach, as the review of a send lists them (ADR 0132):
// /site and /api show the same.

namespace Sphericon;

/** What a message uses a host for */
enum HostUse {
  /** A link the recipient follows */
  link,

  /** An image the recipient's mail client loads */
  image,
}

/** A host the message reaches, or a link whose host is decided per recipient (ADR 0132) */
model ReviewHost {
  /** The host: lower case, in its ASCII form, without a port; absent for a link whose host is decided per recipient */
  @untrusted
  host?: string;

  /** Whether the Workspace never sent to the host in a send a person confirmed, and it is none of its Sending or Tracking domains; false for a link whose host is decided per recipient */
  new: boolean;

  /** What the message uses the host for: a link, an image or both */
  uses: HostUse[];

  /** The URL as written, with its merge tag, for a link whose host is decided per recipient; absent for a host */
  @untrusted
  url?: string;
}

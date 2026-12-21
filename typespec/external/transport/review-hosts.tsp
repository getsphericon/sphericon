import "../../lib/main.tsp";

// The hosts a message's links and images reach, and those an HTTP step or an HTTP Action calls, as
// the review of a send or a Publish lists them (ADR 0132): /site and /api show the same.

namespace Sphericon;

/** What uses a host: a message's link or image, or an HTTP call */
enum HostUse {
  /** A link the recipient follows */
  link,

  /** An image the recipient's mail client loads */
  image,

  /** An HTTP step or an HTTP Action calls it: only its host is shown, never the URL, which may carry a secret */
  http,
}

/** A host a message reaches or an HTTP call is made to, or a link whose host is decided per recipient (ADR 0132) */
model ReviewHost {
  /** The host: lower case, in its ASCII form, without a port; absent for a link whose host is decided per recipient */
  @untrusted
  host?: string;

  /** Whether the Workspace never sent to the host in a send a person confirmed, and it is none of its Sending or Tracking domains; false for a link whose host is decided per recipient */
  new: boolean;

  /** What uses the host: a link, an image, an HTTP call, or several of them */
  uses: HostUse[];

  /** The URL as written, with its merge tag, for a link whose host is decided per recipient; absent for a host */
  @untrusted
  url?: string;
}

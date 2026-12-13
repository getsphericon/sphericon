# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # Where a Tracking domain is on its way to serving (ADR 0038): `pending` until the CNAME is found at the edge host with the ownership TXT beside it, `dns_verified` once both are (the edge may provision), `serving` once HTTPS on the host answers
      TrackingDomainServingState = {
        Pending: "pending",
        Dns_verified: "dns_verified",
        Serving: "serving"
      }.freeze
    end
  end
end

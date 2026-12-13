# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # What a Tracking domain does for the Workspace (ADR 0071): `current` is used for new mail and thesnippet while it is `serving`; `replacement` takes over once it is `serving`; `retired` serves onlythe links already sent and the snippet already installed on it, until its CNAME leaves the edge
      TrackingDomainRotationState = {
        Current: "current",
        Replacement: "replacement",
        Retired: "retired"
      }.freeze
    end
  end
end

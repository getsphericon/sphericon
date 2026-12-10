# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # Why a Tracking domain is held back although its records may be right: `host_taken` means another Workspace already has this host verified (ADR 0038)
      TrackingReason = {
        Host_taken: "host_taken"
      }.freeze
    end
  end
end

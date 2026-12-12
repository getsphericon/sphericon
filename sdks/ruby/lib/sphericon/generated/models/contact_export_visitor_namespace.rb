# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # The namespace of a visitor id: the tracker's, or that of the customer data platform whose anonymousId it is (ADR 0236). The same text in two namespaces is two visitors
      ContactExportVisitorNamespace = {
        Tracker: "tracker",
        Segment: "segment",
        Rudderstack: "rudderstack"
      }.freeze
    end
  end
end

# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # What kind of row a refused removal names as a user of the row (ADR 0049). One value per kindof live user a removal can find, so a client branches on it without parsing text.
      UsedByKind = {
        Broadcast: "broadcast",
        Automation: "automation",
        Segment: "segment",
        SegmentErasure: "segmentErasure",
        Rule: "rule",
        Enrollment: "enrollment",
        OnsiteForm: "onsiteForm"
      }.freeze
    end
  end
end

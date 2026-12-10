# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # Why the entry was skipped
      SkippedEntryReason = {
        No_enrollment_key: "no_enrollment_key",
        Cycle: "cycle",
        Active_enrollment: "active_enrollment",
        Once: "once",
        Cooldown: "cooldown",
        Enrollment_ceiling: "enrollment_ceiling",
        Missed: "missed",
        Send_locked: "send_locked"
      }.freeze
    end
  end
end

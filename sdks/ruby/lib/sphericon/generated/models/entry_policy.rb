# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # Whether an automation enrolls a contact again (ADR 0127): `once` enrolls a contact at most once,ever; `again` enrolls it again once its previous enrollment ended, however it ended, and thecooldown from that enrollment's beginning passed. Either way a contact has at most one activeenrollment in an automation, or one per value of its Enrollment key, by which the policy and thecooldown then count.
      EntryPolicy = {
        Once: "once",
        Again: "again"
      }.freeze
    end
  end
end

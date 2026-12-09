# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # Whether a stored Event would fire a Rule, and if not, why
      RuleDryRunOutcome = {
        Would_fire: "would_fire",
        Not_triggered: "not_triggered",
        No_contact: "no_contact",
        Machine: "machine",
        Backfill: "backfill",
        Condition_not_met: "condition_not_met"
      }.freeze
    end
  end
end

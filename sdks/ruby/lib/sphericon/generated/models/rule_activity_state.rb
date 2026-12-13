# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # Whether a Rule acts: active reacts to Events, inactive acts on nothing. Which version is live is thelive and draft of the Rule, not this state.
      RuleActivityState = {
        Active: "active",
        Inactive: "inactive"
      }.freeze
    end
  end
end

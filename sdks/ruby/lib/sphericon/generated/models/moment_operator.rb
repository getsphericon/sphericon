# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # Which side of `day` a moment is on. The day is whole on both sides, so a moment on it is onneither: before is earlier than the start of the day, after is from the start of the next day
      MomentOperator = {
        Before: "before",
        After: "after"
      }.freeze
    end
  end
end

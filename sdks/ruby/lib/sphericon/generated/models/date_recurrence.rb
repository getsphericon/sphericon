# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # How often a date comes: `yearly` on each anniversary, from the year after the date's own;`once` on the date itself. The birthday is always past, so it is only yearly.
      DateRecurrence = {
        Yearly: "yearly",
        Once: "once"
      }.freeze
    end
  end
end

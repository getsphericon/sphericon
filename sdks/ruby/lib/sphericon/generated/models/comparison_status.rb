# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # What a comparison says: `collecting` until each side holds 100 counted samples and 10successes, then `significant` when its interval at 95% (shared over every comparison of the Split)excludes zero, else `not_significant`. The reading stays valid however often it is read.
      ComparisonStatus = {
        Collecting: "collecting",
        Significant: "significant",
        Not_significant: "not_significant"
      }.freeze
    end
  end
end

# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # How the Enrollment left a Step: it did it (`done`), skipped it (`skipped`, see `skipReason`), orwent down a path of its fork (`path`, see `pathId`).
      StepOutcome = {
        Done: "done",
        Skipped: "skipped",
        Path: "path"
      }.freeze
    end
  end
end

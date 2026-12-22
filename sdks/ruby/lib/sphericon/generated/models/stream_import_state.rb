# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # Where a stream's import stands.
      StreamImportState = {
        Idle: "idle",
        Running: "running",
        Paused: "paused",
        Complete: "complete",
        Failed: "failed"
      }.freeze
    end
  end
end

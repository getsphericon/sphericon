# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # Where a Sync run stands, or how it ended.
      SyncRunState = {
        Running: "running",
        Paused: "paused",
        Succeeded: "succeeded",
        Failed: "failed",
        Stopped: "stopped"
      }.freeze
    end
  end
end

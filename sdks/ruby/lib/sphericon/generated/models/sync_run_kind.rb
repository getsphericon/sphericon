# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # What started a Sync run: a Member's import, or the schedule's reconciliation.
      SyncRunKind = {
        Import: "import",
        Reconciliation: "reconciliation"
      }.freeze
    end
  end
end

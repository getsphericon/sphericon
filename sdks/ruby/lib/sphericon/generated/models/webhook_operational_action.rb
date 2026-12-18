# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # Operational Events available by explicit subscription.
      WebhookOperationalAction = {
        AuditEntry: "audit.entry",
        Needs_attentionOpened: "needs_attention.opened",
        Needs_attentionResolved: "needs_attention.resolved",
        SuppressionAdded: "suppression.added",
        SuppressionLifted: "suppression.lifted"
      }.freeze
    end
  end
end

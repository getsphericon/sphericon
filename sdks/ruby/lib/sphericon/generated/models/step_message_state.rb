# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # Where a send Step's message is: claimed and unanswered (`pending`), accepted by the provider(`sent`), skipped (`skipped`, see `skipReason`), refused or failed (`failed`, see `failure`), orleft with its acceptance unknown (`unconfirmed`).
      StepMessageState = {
        Pending: "pending",
        Sent: "sent",
        Skipped: "skipped",
        Failed: "failed",
        Unconfirmed: "unconfirmed"
      }.freeze
    end
  end
end

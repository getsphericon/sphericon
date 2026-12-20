# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # What became of a Confirmation request (ADR 0013): its email is on its way (`sent`), or the address already holds a Confirmation and gets none (`alreadyConfirmed`)
      ConfirmationRequestOutcome = {
        Sent: "sent",
        AlreadyConfirmed: "alreadyConfirmed"
      }.freeze
    end
  end
end

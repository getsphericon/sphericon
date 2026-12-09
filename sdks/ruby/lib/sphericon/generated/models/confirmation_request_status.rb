# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # What became of a Confirmation request (ADR 0013): its email is on its way (`accepted`), or the address already holds a Confirmation and gets none (`confirmed`)
      ConfirmationRequestStatus = {
        Accepted: "accepted",
        Confirmed: "confirmed"
      }.freeze
    end
  end
end

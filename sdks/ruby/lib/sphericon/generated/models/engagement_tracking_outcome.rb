# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # What became of an Engagement tracking observation: it set the consent (`applied`), or it occurred before the consent standing and changed nothing (`superseded`, recorded in the contact's history as `contact.consent_superseded`)
      EngagementTrackingOutcome = {
        Applied: "applied",
        Superseded: "superseded"
      }.freeze
    end
  end
end

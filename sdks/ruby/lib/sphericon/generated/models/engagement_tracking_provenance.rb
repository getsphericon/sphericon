# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # Who recorded an Engagement tracking consent: the person on a page reached from a message (page), a member of the Workspace on the Contact card (manual), the customer through the API or an import (imported), or an On-site form's checkbox (onsite_form). A `denied` applies from any of them; only the person lifts one
      EngagementTrackingProvenance = {
        Page: "page",
        Manual: "manual",
        Imported: "imported",
        Onsite_form: "onsite_form"
      }.freeze
    end
  end
end

# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # What a Sending source is: every message of the Workspace on a Channel (`everything`), all Broadcasts (`broadcasts`), one Automation (`automation`), or one Topic (`topic`, ADR 0276)
      SendingSourceKind = {
        Everything: "everything",
        Broadcasts: "broadcasts",
        Automation: "automation",
        Topic: "topic"
      }.freeze
    end
  end
end

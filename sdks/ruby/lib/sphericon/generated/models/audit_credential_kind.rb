# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # What the actor acted with; a Personal token and an Agent connection act as their User
      AuditCredentialKind = {
        Session: "session",
        Personal_token: "personal_token",
        Agent_connection: "agent_connection",
        Api_token: "api_token"
      }.freeze
    end
  end
end

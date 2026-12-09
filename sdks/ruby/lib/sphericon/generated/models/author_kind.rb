# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # What wrote a change to an authored object (ADR 0132)
      AuthorKind = {
        User: "user",
        Api_token: "api_token",
        Agent_connection: "agent_connection"
      }.freeze
    end
  end
end

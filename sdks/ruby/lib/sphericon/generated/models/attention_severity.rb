# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # What happens to sending now; the list orders items by it, most urgent first. A closed set:`blocked` (some mail does not go out at all), `degraded` (mail goes out later, in part or atrisk) and `notice` (sending is not hurt now: something failed or switched itself off).
      AttentionSeverity = {
        Blocked: "blocked",
        Degraded: "degraded",
        Notice: "notice"
      }.freeze
    end
  end
end

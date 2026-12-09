# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # Where an email Integration's envelope domain (MAIL FROM, Return-Path) is set for a Sendingdomain, and so where SPF is checked for its mail (ADR 0184).
      SendingDomainEnvelopeState = {
        Provider_default: "provider_default",
        Custom: "custom",
        Unknown: "unknown",
        Set_at_provider: "set_at_provider"
      }.freeze
    end
  end
end

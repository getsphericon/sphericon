# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # A reason to look at an Integration's Provider limit
      ProviderLimitWarning = {
        Unlimited: "unlimited",
        ProviderQuotaUnavailable: "providerQuotaUnavailable",
        ProviderStopped: "providerStopped",
        ProviderProbation: "providerProbation",
        ProviderSandbox: "providerSandbox"
      }.freeze
    end
  end
end

# frozen_string_literal: true

module Sphericon
  module Generated
    module Models
      # How a Workspace sets the Provider up from the catalog, or why it cannot: a setup flow the app understands, or the reason the adapter's manifest or its executor holds it back.
      ProviderSetup = {
        Oauth: "oauth",
        OauthNotConfigured: "oauthNotConfigured",
        Telegram: "telegram",
        Smtp: "smtp",
        Ses: "ses",
        Sms: "sms",
        EventSource: "eventSource",
        GuideOnly: "guideOnly",
        UnsupportedProvider: "unsupportedProvider",
        Unavailable: "unavailable",
        UpgradeRequired: "upgradeRequired",
        ExecutorUnavailable: "executorUnavailable",
        ExecutorUnconfigured: "executorUnconfigured",
        Restricted: "restricted",
        Retired: "retired",
        AuthorizationRequired: "authorizationRequired",
        SettingsIncompatible: "settingsIncompatible"
      }.freeze
    end
  end
end

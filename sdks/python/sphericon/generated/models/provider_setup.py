from enum import Enum

class ProviderSetup(str, Enum):
    Oauth = "oauth",
    OauthNotConfigured = "oauthNotConfigured",
    AccountSchema = "accountSchema",
    EventSource = "eventSource",
    GuideOnly = "guideOnly",
    UnsupportedProvider = "unsupportedProvider",
    Unavailable = "unavailable",
    UpgradeRequired = "upgradeRequired",
    ExecutorUnavailable = "executorUnavailable",
    ExecutorUnconfigured = "executorUnconfigured",
    Restricted = "restricted",
    Retired = "retired",
    AuthorizationRequired = "authorizationRequired",
    SettingsIncompatible = "settingsIncompatible",


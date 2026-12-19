from enum import Enum

class ProviderSetup(str, Enum):
    Oauth = "oauth",
    OauthNotConfigured = "oauthNotConfigured",
    Telegram = "telegram",
    Smtp = "smtp",
    Ses = "ses",
    Sms = "sms",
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


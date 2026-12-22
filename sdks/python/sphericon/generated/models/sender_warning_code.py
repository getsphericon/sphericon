from enum import Enum

class SenderWarningCode(str, Enum):
    SettingNotFound = "settingNotFound",
    SettingsOutdated = "settingsOutdated",


package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * What a check or a sender&apos;s setting found wrong, from a closed set the console words itself from the code and the title of the property.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum SenderWarningCode implements ValuedEnum {
    SettingNotFound("settingNotFound"),
    SettingsOutdated("settingsOutdated");
    public final String value;
    SenderWarningCode(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static SenderWarningCode forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "settingNotFound": return SettingNotFound;
            case "settingsOutdated": return SettingsOutdated;
            default: return null;
        }
    }
}

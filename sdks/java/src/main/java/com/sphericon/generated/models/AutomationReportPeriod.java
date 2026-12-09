package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * The length of the period an automation&apos;s results are read over, in Report days (ADR 0057), today included
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum AutomationReportPeriod implements ValuedEnum {
    Sevend("7d"),
    OneFourd("14d"),
    ThreeZerod("30d"),
    NineZerod("90d");
    public final String value;
    AutomationReportPeriod(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static AutomationReportPeriod forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "7d": return Sevend;
            case "14d": return OneFourd;
            case "30d": return ThreeZerod;
            case "90d": return NineZerod;
            default: return null;
        }
    }
}

package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * How the consent was obtained
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum ConfirmationProvenance implements ValuedEnum {
    Double_opt_in("double_opt_in"),
    Keyword("keyword"),
    Imported("imported"),
    Grandfathered("grandfathered");
    public final String value;
    ConfirmationProvenance(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static ConfirmationProvenance forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "double_opt_in": return Double_opt_in;
            case "keyword": return Keyword;
            case "imported": return Imported;
            case "grandfathered": return Grandfathered;
            default: return null;
        }
    }
}

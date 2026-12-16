package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * How a Confirmation was obtained, strongest first: a double opt-in (the person clicked the link), a keyword (the person texted START), imported (consent an API client or an import collected itself, with its evidence), grandfathered (a prior basis asserted when confirmed opt-in was turned on), carried (the email Confirmation of the Contact&apos;s previous address, which followed it to a new one; the weakest). A Confirmation is replaced only by a stronger one.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum ConfirmationProvenance implements ValuedEnum {
    Double_opt_in("double_opt_in"),
    Keyword("keyword"),
    Imported("imported"),
    Grandfathered("grandfathered"),
    Carried("carried");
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
            case "carried": return Carried;
            default: return null;
        }
    }
}

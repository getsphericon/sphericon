package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Who recorded an Engagement tracking consent: the person on a page reached from a message (page), a member of the Workspace on the Contact card (manual), the customer through the API or an import (imported), or an On-site form&apos;s checkbox (onsite_form). A `denied` applies from any of them; only the person lifts one
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum EngagementTrackingProvenance implements ValuedEnum {
    Page("page"),
    Manual("manual"),
    Imported("imported"),
    Onsite_form("onsite_form");
    public final String value;
    EngagementTrackingProvenance(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static EngagementTrackingProvenance forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "page": return Page;
            case "manual": return Manual;
            case "imported": return Imported;
            case "onsite_form": return Onsite_form;
            default: return null;
        }
    }
}

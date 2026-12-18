package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Operational Events available by explicit subscription.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum WebhookOperationalAction implements ValuedEnum {
    AuditEntry("audit.entry"),
    Needs_attentionOpened("needs_attention.opened"),
    Needs_attentionResolved("needs_attention.resolved"),
    SuppressionAdded("suppression.added"),
    SuppressionLifted("suppression.lifted");
    public final String value;
    WebhookOperationalAction(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static WebhookOperationalAction forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "audit.entry": return AuditEntry;
            case "needs_attention.opened": return Needs_attentionOpened;
            case "needs_attention.resolved": return Needs_attentionResolved;
            case "suppression.added": return SuppressionAdded;
            case "suppression.lifted": return SuppressionLifted;
            default: return null;
        }
    }
}

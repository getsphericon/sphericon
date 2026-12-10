package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Who runs a recipient domain&apos;s mail, read from where its mail goes (its MX hosts), whatever thedomain&apos;s name (ADR 0185)
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum MailboxProvider implements ValuedEnum {
    Gmail("gmail"),
    Microsoft_consumer("microsoft_consumer"),
    Microsoft_365("microsoft_365"),
    Yahoo("yahoo"),
    Icloud("icloud"),
    Other("other");
    public final String value;
    MailboxProvider(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static MailboxProvider forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "gmail": return Gmail;
            case "microsoft_consumer": return Microsoft_consumer;
            case "microsoft_365": return Microsoft_365;
            case "yahoo": return Yahoo;
            case "icloud": return Icloud;
            case "other": return Other;
            default: return null;
        }
    }
}

package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * A Destination&apos;s standing on its Channel as a Broadcast meets it (ADR 0213): `none` without aDestination on the Channel, `may_receive` where a Broadcast reaches it, `needs_confirmation` wherethe Channel asks a Confirmation it has not given, `opted_out` where it opted out of everything orof Broadcasts, and `suppressed` where a Suppression stands. An opt-out of one Automation leaves it`may_receive`. On Telegram a Contact reads as the chat that fares best.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum ChannelState implements ValuedEnum {
    None("none"),
    May_receive("may_receive"),
    Needs_confirmation("needs_confirmation"),
    Opted_out("opted_out"),
    Suppressed("suppressed");
    public final String value;
    ChannelState(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static ChannelState forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "none": return None;
            case "may_receive": return May_receive;
            case "needs_confirmation": return Needs_confirmation;
            case "opted_out": return Opted_out;
            case "suppressed": return Suppressed;
            default: return null;
        }
    }
}

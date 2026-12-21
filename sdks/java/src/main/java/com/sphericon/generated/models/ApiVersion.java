package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * The versions of the external API (ADR 0222), each the date it was released on, oldest first. Thelast is the current one. A client names the version it speaks in the `Sphericon-Version` requestheader, and a credential (an API token, an Agent connection) and a Webhook endpoint pin thecurrent one when they are created. A version is added here and nowhere else: the server and itsSDKs read it from this enum. It lives in the common contract because the `unknown_api_version`refusal lists the served ones in `ProblemDetails.servedVersions`; only /api sends it.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum ApiVersion implements ValuedEnum {
    TwoZeroTwoSixOneTwoOneZero("2026-12-10");
    public final String value;
    ApiVersion(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static ApiVersion forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "2026-12-10": return TwoZeroTwoSixOneTwoOneZero;
            default: return null;
        }
    }
}

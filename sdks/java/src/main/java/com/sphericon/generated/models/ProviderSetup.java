package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * How a Workspace sets the Provider up from the catalog, or why it cannot: a setup flow the app understands, or the reason the adapter&apos;s manifest or its executor holds it back.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum ProviderSetup implements ValuedEnum {
    Oauth("oauth"),
    OauthNotConfigured("oauthNotConfigured"),
    Telegram("telegram"),
    Smtp("smtp"),
    Ses("ses"),
    Sms("sms"),
    EventSource("eventSource"),
    GuideOnly("guideOnly"),
    UnsupportedProvider("unsupportedProvider"),
    Unavailable("unavailable"),
    UpgradeRequired("upgradeRequired"),
    ExecutorUnavailable("executorUnavailable"),
    ExecutorUnconfigured("executorUnconfigured"),
    Restricted("restricted"),
    Retired("retired"),
    AuthorizationRequired("authorizationRequired"),
    SettingsIncompatible("settingsIncompatible");
    public final String value;
    ProviderSetup(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static ProviderSetup forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "oauth": return Oauth;
            case "oauthNotConfigured": return OauthNotConfigured;
            case "telegram": return Telegram;
            case "smtp": return Smtp;
            case "ses": return Ses;
            case "sms": return Sms;
            case "eventSource": return EventSource;
            case "guideOnly": return GuideOnly;
            case "unsupportedProvider": return UnsupportedProvider;
            case "unavailable": return Unavailable;
            case "upgradeRequired": return UpgradeRequired;
            case "executorUnavailable": return ExecutorUnavailable;
            case "executorUnconfigured": return ExecutorUnconfigured;
            case "restricted": return Restricted;
            case "retired": return Retired;
            case "authorizationRequired": return AuthorizationRequired;
            case "settingsIncompatible": return SettingsIncompatible;
            default: return null;
        }
    }
}

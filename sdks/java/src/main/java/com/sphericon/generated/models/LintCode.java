package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * What a lint finding is about (ADR 0040)
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum LintCode implements ValuedEnum {
    Invalid_content("invalid_content"),
    Missing_alt("missing_alt"),
    Low_contrast("low_contrast"),
    No_reply_sender("no_reply_sender"),
    Reserved_host("reserved_host"),
    Hidden_text("hidden_text"),
    Hidden_characters("hidden_characters"),
    Images_only("images_only"),
    Insecure_url("insecure_url"),
    Url_shortener("url_shortener"),
    Missing_unsubscribe_url("missing_unsubscribe_url"),
    Missing_postal_address("missing_postal_address");
    public final String value;
    LintCode(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static LintCode forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "invalid_content": return Invalid_content;
            case "missing_alt": return Missing_alt;
            case "low_contrast": return Low_contrast;
            case "no_reply_sender": return No_reply_sender;
            case "reserved_host": return Reserved_host;
            case "hidden_text": return Hidden_text;
            case "hidden_characters": return Hidden_characters;
            case "images_only": return Images_only;
            case "insecure_url": return Insecure_url;
            case "url_shortener": return Url_shortener;
            case "missing_unsubscribe_url": return Missing_unsubscribe_url;
            case "missing_postal_address": return Missing_postal_address;
            default: return null;
        }
    }
}

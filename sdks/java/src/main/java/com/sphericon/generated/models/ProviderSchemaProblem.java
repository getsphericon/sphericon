package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Why the app cannot take a Provider&apos;s setup schema; the console words each itself.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum ProviderSchemaProblem implements ValuedEnum {
    DoesNotCompile("doesNotCompile"),
    TooLarge("tooLarge"),
    RootNotObject("rootNotObject"),
    RootNotClosed("rootNotClosed"),
    PropertyNotString("propertyNotString"),
    PropertyNameNotPlain("propertyNameNotPlain"),
    RequiredNotDeclared("requiredNotDeclared");
    public final String value;
    ProviderSchemaProblem(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static ProviderSchemaProblem forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "doesNotCompile": return DoesNotCompile;
            case "tooLarge": return TooLarge;
            case "rootNotObject": return RootNotObject;
            case "rootNotClosed": return RootNotClosed;
            case "propertyNotString": return PropertyNotString;
            case "propertyNameNotPlain": return PropertyNameNotPlain;
            case "requiredNotDeclared": return RequiredNotDeclared;
            default: return null;
        }
    }
}

package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.SerializationWriter;
import com.microsoft.kiota.store.BackedModel;
import com.microsoft.kiota.store.BackingStore;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Set the Workspace&apos;s Tracking domain
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class SetTrackingDomainInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link SetTrackingDomainInput} and sets the default values.
     */
    public SetTrackingDomainInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link SetTrackingDomainInput}
     */
    @jakarta.annotation.Nonnull
    public static SetTrackingDomainInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new SetTrackingDomainInput();
    }
    /**
     * Gets the backingStore property value. Stores model information.
     * @return a {@link BackingStore}
     */
    @jakarta.annotation.Nonnull
    public BackingStore getBackingStore() {
        return this.backingStore;
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(1);
        deserializerMap.put("host", (n) -> { this.setHost(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Gets the host property value. A host below a domain of your own, e.g. &quot;t.example.com&quot;: never the apex (a CNAME cannot sitthere) nor one of the Instance&apos;s own hosts. Stored lower case, IDN as punycode.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getHost() {
        return this.backingStore.get("host");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeStringValue("host", this.getHost());
    }
    /**
     * Sets the backingStore property value. Stores model information.
     * @param value Value to set for the backingStore property.
     */
    public void setBackingStore(@jakarta.annotation.Nonnull final BackingStore value) {
        Objects.requireNonNull(value);
        this.backingStore = value;
    }
    /**
     * Sets the host property value. A host below a domain of your own, e.g. &quot;t.example.com&quot;: never the apex (a CNAME cannot sitthere) nor one of the Instance&apos;s own hosts. Stored lower case, IDN as punycode.
     * @param value Value to set for the host property.
     */
    public void setHost(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("host", value);
    }
}

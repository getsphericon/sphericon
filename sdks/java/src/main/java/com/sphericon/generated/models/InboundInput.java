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
 * The Inbound adapter to read provider callbacks with, and its settings. Changing the adapter requires its settings in full: no secret carries over. A blank secret stays as saved; a new value rotates it
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class InboundInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link InboundInput} and sets the default values.
     */
    public InboundInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link InboundInput}
     */
    @jakarta.annotation.Nonnull
    public static InboundInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new InboundInput();
    }
    /**
     * Gets the adapter property value. The adapter&apos;s name, as the Provider&apos;s manifest in the provider catalog lists it
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getAdapter() {
        return this.backingStore.get("adapter");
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(2);
        deserializerMap.put("adapter", (n) -> { this.setAdapter(n.getStringValue()); });
        deserializerMap.put("values", (n) -> { this.setValues(n.getObjectValue(InboundValues::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the values property value. The value of each field of an Inbound adapter, by the property names of the adapter&apos;s schema in the provider catalog; a secret is a field the schema marks `writeOnly`
     * @return a {@link InboundValues}
     */
    @jakarta.annotation.Nullable
    public InboundValues getValues() {
        return this.backingStore.get("values");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeStringValue("adapter", this.getAdapter());
        writer.writeObjectValue("values", this.getValues());
    }
    /**
     * Sets the adapter property value. The adapter&apos;s name, as the Provider&apos;s manifest in the provider catalog lists it
     * @param value Value to set for the adapter property.
     */
    public void setAdapter(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("adapter", value);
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
     * Sets the values property value. The value of each field of an Inbound adapter, by the property names of the adapter&apos;s schema in the provider catalog; a secret is a field the schema marks `writeOnly`
     * @param value Value to set for the values property.
     */
    public void setValues(@jakarta.annotation.Nullable final InboundValues value) {
        this.backingStore.set("values", value);
    }
}

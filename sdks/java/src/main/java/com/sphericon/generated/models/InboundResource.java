package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.AdditionalDataHolder;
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
 * The Inbound adapter an Integration reads its callbacks with, as saved
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class InboundResource implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link InboundResource} and sets the default values.
     */
    public InboundResource() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link InboundResource}
     */
    @jakarta.annotation.Nonnull
    public static InboundResource createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new InboundResource();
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
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return a {@link Map<String, Object>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, Object> getAdditionalData() {
        Map<String, Object> value = this.backingStore.get("additionalData");
        if(value == null) {
            value = new HashMap<>();
            this.setAdditionalData(value);
        }
        return value;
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(4);
        deserializerMap.put("adapter", (n) -> { this.setAdapter(n.getStringValue()); });
        deserializerMap.put("secretsRetiring", (n) -> { this.setSecretsRetiring(n.getCollectionOfPrimitiveValues(String.class)); });
        deserializerMap.put("secretsSet", (n) -> { this.setSecretsSet(n.getCollectionOfPrimitiveValues(String.class)); });
        deserializerMap.put("values", (n) -> { this.setValues(n.getObjectValue(InboundValues::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the secretsRetiring property value. The names of the secret fields that are rotating: their old value is still accepted
     * @return a {@link java.util.List<String>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<String> getSecretsRetiring() {
        return this.backingStore.get("secretsRetiring");
    }
    /**
     * Gets the secretsSet property value. The names of the secret fields that have a saved value, which no read shows
     * @return a {@link java.util.List<String>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<String> getSecretsSet() {
        return this.backingStore.get("secretsSet");
    }
    /**
     * Gets the values property value. The settings that are not secrets, by field name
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
        writer.writeCollectionOfPrimitiveValues("secretsRetiring", this.getSecretsRetiring());
        writer.writeCollectionOfPrimitiveValues("secretsSet", this.getSecretsSet());
        writer.writeObjectValue("values", this.getValues());
        writer.writeAdditionalData(this.getAdditionalData());
    }
    /**
     * Sets the adapter property value. The adapter&apos;s name, as the Provider&apos;s manifest in the provider catalog lists it
     * @param value Value to set for the adapter property.
     */
    public void setAdapter(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("adapter", value);
    }
    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param value Value to set for the AdditionalData property.
     */
    public void setAdditionalData(@jakarta.annotation.Nullable final Map<String, Object> value) {
        this.backingStore.set("additionalData", value);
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
     * Sets the secretsRetiring property value. The names of the secret fields that are rotating: their old value is still accepted
     * @param value Value to set for the secretsRetiring property.
     */
    public void setSecretsRetiring(@jakarta.annotation.Nullable final java.util.List<String> value) {
        this.backingStore.set("secretsRetiring", value);
    }
    /**
     * Sets the secretsSet property value. The names of the secret fields that have a saved value, which no read shows
     * @param value Value to set for the secretsSet property.
     */
    public void setSecretsSet(@jakarta.annotation.Nullable final java.util.List<String> value) {
        this.backingStore.set("secretsSet", value);
    }
    /**
     * Sets the values property value. The settings that are not secrets, by field name
     * @param value Value to set for the values property.
     */
    public void setValues(@jakarta.annotation.Nullable final InboundValues value) {
        this.backingStore.set("values", value);
    }
}

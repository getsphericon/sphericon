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
 * A Broadcast that needs attention.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AttentionBroadcastObject implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AttentionBroadcastObject} and sets the default values.
     */
    public AttentionBroadcastObject() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AttentionBroadcastObject}
     */
    @jakarta.annotation.Nonnull
    public static AttentionBroadcastObject createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new AttentionBroadcastObject();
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
     * Gets the channel property value. The Channel the Broadcast sends on.
     * @return a {@link BroadcastChannel}
     */
    @jakarta.annotation.Nullable
    public BroadcastChannel getChannel() {
        return this.backingStore.get("channel");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(3);
        deserializerMap.put("channel", (n) -> { this.setChannel(n.getEnumValue(BroadcastChannel::forValue)); });
        deserializerMap.put("id", (n) -> { this.setId(n.getStringValue()); });
        deserializerMap.put("type", (n) -> { this.setType(n.getEnumValue(AttentionBroadcastObjectType::forValue)); });
        return deserializerMap;
    }
    /**
     * Gets the id property value. A primary key, written as a decimal string so JavaScript never rounds it. The formatmakes the Go servers parse it into an int64: a malformed id is refused as a 400 beforea handler runs. The pattern says the same in the contract, so a client (or a fuzzer) cantell a malformed id from a valid one without trying it: a key is positive and writtenwithout leading zeros, and eighteen digits is the most it reaches, so every id the schemaadmits fits an int64.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getId() {
        return this.backingStore.get("id");
    }
    /**
     * Gets the type property value. The type property
     * @return a {@link AttentionBroadcastObjectType}
     */
    @jakarta.annotation.Nullable
    public AttentionBroadcastObjectType getType() {
        return this.backingStore.get("type");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeEnumValue("channel", this.getChannel());
        writer.writeStringValue("id", this.getId());
        writer.writeEnumValue("type", this.getType());
        writer.writeAdditionalData(this.getAdditionalData());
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
     * Sets the channel property value. The Channel the Broadcast sends on.
     * @param value Value to set for the channel property.
     */
    public void setChannel(@jakarta.annotation.Nullable final BroadcastChannel value) {
        this.backingStore.set("channel", value);
    }
    /**
     * Sets the id property value. A primary key, written as a decimal string so JavaScript never rounds it. The formatmakes the Go servers parse it into an int64: a malformed id is refused as a 400 beforea handler runs. The pattern says the same in the contract, so a client (or a fuzzer) cantell a malformed id from a valid one without trying it: a key is positive and writtenwithout leading zeros, and eighteen digits is the most it reaches, so every id the schemaadmits fits an int64.
     * @param value Value to set for the id property.
     */
    public void setId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("id", value);
    }
    /**
     * Sets the type property value. The type property
     * @param value Value to set for the type property.
     */
    public void setType(@jakarta.annotation.Nullable final AttentionBroadcastObjectType value) {
        this.backingStore.set("type", value);
    }
}

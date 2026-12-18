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
 * The object that needs attention, by `type`.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AttentionObject implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AttentionObject} and sets the default values.
     */
    public AttentionObject() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AttentionObject}
     */
    @jakarta.annotation.Nonnull
    public static AttentionObject createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new AttentionObject();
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(6);
        deserializerMap.put("channel", (n) -> { this.setChannel(n.getEnumValue(BroadcastChannel::forValue)); });
        deserializerMap.put("id", (n) -> { this.setId(n.getStringValue()); });
        deserializerMap.put("inputId", (n) -> { this.setInputId(n.getStringValue()); });
        deserializerMap.put("inputName", (n) -> { this.setInputName(n.getStringValue()); });
        deserializerMap.put("platform", (n) -> { this.setPlatform(n.getStringValue()); });
        deserializerMap.put("type", (n) -> { this.setType(n.getEnumValue(AttentionObjectType::forValue)); });
        return deserializerMap;
    }
    /**
     * Gets the id property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getId() {
        return this.backingStore.get("id");
    }
    /**
     * Gets the inputId property value. The affected input&apos;s stable id.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getInputId() {
        return this.backingStore.get("inputId");
    }
    /**
     * Gets the inputName property value. The affected input&apos;s name.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getInputName() {
        return this.backingStore.get("inputName");
    }
    /**
     * Gets the platform property value. The platform it receives from.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getPlatform() {
        return this.backingStore.get("platform");
    }
    /**
     * Gets the type property value. The type property
     * @return a {@link AttentionObjectType}
     */
    @jakarta.annotation.Nullable
    public AttentionObjectType getType() {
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
        writer.writeStringValue("inputId", this.getInputId());
        writer.writeStringValue("inputName", this.getInputName());
        writer.writeStringValue("platform", this.getPlatform());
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
     * Sets the id property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @param value Value to set for the id property.
     */
    public void setId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("id", value);
    }
    /**
     * Sets the inputId property value. The affected input&apos;s stable id.
     * @param value Value to set for the inputId property.
     */
    public void setInputId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("inputId", value);
    }
    /**
     * Sets the inputName property value. The affected input&apos;s name.
     * @param value Value to set for the inputName property.
     */
    public void setInputName(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("inputName", value);
    }
    /**
     * Sets the platform property value. The platform it receives from.
     * @param value Value to set for the platform property.
     */
    public void setPlatform(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("platform", value);
    }
    /**
     * Sets the type property value. The type property
     * @param value Value to set for the type property.
     */
    public void setType(@jakarta.annotation.Nullable final AttentionObjectType value) {
        this.backingStore.set("type", value);
    }
}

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
 * Counts for an SMS broadcast held for content refusals (ADR 0290).
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AttentionContentRefusals implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AttentionContentRefusals} and sets the default values.
     */
    public AttentionContentRefusals() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AttentionContentRefusals}
     */
    @jakarta.annotation.Nonnull
    public static AttentionContentRefusals createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new AttentionContentRefusals();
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(3);
        deserializerMap.put("left", (n) -> { this.setLeft(n.getIntegerValue()); });
        deserializerMap.put("refused", (n) -> { this.setRefused(n.getIntegerValue()); });
        deserializerMap.put("sent", (n) -> { this.setSent(n.getIntegerValue()); });
        return deserializerMap;
    }
    /**
     * Gets the left property value. Pending recipients
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getLeft() {
        return this.backingStore.get("left");
    }
    /**
     * Gets the refused property value. Distinct texts refused for their content, at send time or in a delivery report
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getRefused() {
        return this.backingStore.get("refused");
    }
    /**
     * Gets the sent property value. Texts accepted by the provider
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getSent() {
        return this.backingStore.get("sent");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeIntegerValue("left", this.getLeft());
        writer.writeIntegerValue("refused", this.getRefused());
        writer.writeIntegerValue("sent", this.getSent());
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
     * Sets the left property value. Pending recipients
     * @param value Value to set for the left property.
     */
    public void setLeft(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("left", value);
    }
    /**
     * Sets the refused property value. Distinct texts refused for their content, at send time or in a delivery report
     * @param value Value to set for the refused property.
     */
    public void setRefused(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("refused", value);
    }
    /**
     * Sets the sent property value. Texts accepted by the provider
     * @param value Value to set for the sent property.
     */
    public void setSent(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("sent", value);
    }
}

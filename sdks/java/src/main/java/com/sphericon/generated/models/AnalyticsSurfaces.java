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
 * What a Channel sent, by what asked for it
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class AnalyticsSurfaces implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link AnalyticsSurfaces} and sets the default values.
     */
    public AnalyticsSurfaces() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link AnalyticsSurfaces}
     */
    @jakarta.annotation.Nonnull
    public static AnalyticsSurfaces createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new AnalyticsSurfaces();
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
     * Gets the automation property value. The automation property
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getAutomation() {
        return this.backingStore.get("automation");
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
     * Gets the broadcast property value. The broadcast property
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getBroadcast() {
        return this.backingStore.get("broadcast");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(3);
        deserializerMap.put("automation", (n) -> { this.setAutomation(n.getIntegerValue()); });
        deserializerMap.put("broadcast", (n) -> { this.setBroadcast(n.getIntegerValue()); });
        deserializerMap.put("transactional", (n) -> { this.setTransactional(n.getIntegerValue()); });
        return deserializerMap;
    }
    /**
     * Gets the transactional property value. The transactional property
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getTransactional() {
        return this.backingStore.get("transactional");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeIntegerValue("automation", this.getAutomation());
        writer.writeIntegerValue("broadcast", this.getBroadcast());
        writer.writeIntegerValue("transactional", this.getTransactional());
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
     * Sets the automation property value. The automation property
     * @param value Value to set for the automation property.
     */
    public void setAutomation(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("automation", value);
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
     * Sets the broadcast property value. The broadcast property
     * @param value Value to set for the broadcast property.
     */
    public void setBroadcast(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("broadcast", value);
    }
    /**
     * Sets the transactional property value. The transactional property
     * @param value Value to set for the transactional property.
     */
    public void setTransactional(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("transactional", value);
    }
}

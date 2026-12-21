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
 * Progress committed for a single historical Event stream.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class EventImportProgress implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link EventImportProgress} and sets the default values.
     */
    public EventImportProgress() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link EventImportProgress}
     */
    @jakarta.annotation.Nonnull
    public static EventImportProgress createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new EventImportProgress();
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
     * Gets the complete property value. The complete property
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getComplete() {
        return this.backingStore.get("complete");
    }
    /**
     * Gets the failed property value. The failed property
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getFailed() {
        return this.backingStore.get("failed");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(5);
        deserializerMap.put("complete", (n) -> { this.setComplete(n.getBooleanValue()); });
        deserializerMap.put("failed", (n) -> { this.setFailed(n.getBooleanValue()); });
        deserializerMap.put("recorded", (n) -> { this.setRecorded(n.getLongValue()); });
        deserializerMap.put("skipped", (n) -> { this.setSkipped(n.getLongValue()); });
        deserializerMap.put("started", (n) -> { this.setStarted(n.getBooleanValue()); });
        return deserializerMap;
    }
    /**
     * Gets the recorded property value. The recorded property
     * @return a {@link Long}
     */
    @jakarta.annotation.Nullable
    public Long getRecorded() {
        return this.backingStore.get("recorded");
    }
    /**
     * Gets the skipped property value. The skipped property
     * @return a {@link Long}
     */
    @jakarta.annotation.Nullable
    public Long getSkipped() {
        return this.backingStore.get("skipped");
    }
    /**
     * Gets the started property value. The started property
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getStarted() {
        return this.backingStore.get("started");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeBooleanValue("complete", this.getComplete());
        writer.writeBooleanValue("failed", this.getFailed());
        writer.writeLongValue("recorded", this.getRecorded());
        writer.writeLongValue("skipped", this.getSkipped());
        writer.writeBooleanValue("started", this.getStarted());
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
     * Sets the complete property value. The complete property
     * @param value Value to set for the complete property.
     */
    public void setComplete(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("complete", value);
    }
    /**
     * Sets the failed property value. The failed property
     * @param value Value to set for the failed property.
     */
    public void setFailed(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("failed", value);
    }
    /**
     * Sets the recorded property value. The recorded property
     * @param value Value to set for the recorded property.
     */
    public void setRecorded(@jakarta.annotation.Nullable final Long value) {
        this.backingStore.set("recorded", value);
    }
    /**
     * Sets the skipped property value. The skipped property
     * @param value Value to set for the skipped property.
     */
    public void setSkipped(@jakarta.annotation.Nullable final Long value) {
        this.backingStore.set("skipped", value);
    }
    /**
     * Sets the started property value. The started property
     * @param value Value to set for the started property.
     */
    public void setStarted(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("started", value);
    }
}

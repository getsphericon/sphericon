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
 * Saved progress for a Connection&apos;s historical order import.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class OrderImportProgress implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link OrderImportProgress} and sets the default values.
     */
    public OrderImportProgress() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link OrderImportProgress}
     */
    @jakarta.annotation.Nonnull
    public static OrderImportProgress createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new OrderImportProgress();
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(6);
        deserializerMap.put("complete", (n) -> { this.setComplete(n.getBooleanValue()); });
        deserializerMap.put("failed", (n) -> { this.setFailed(n.getBooleanValue()); });
        deserializerMap.put("parameters", (n) -> { this.setParameters(n.getObjectValue(ImportStreamParameters::createFromDiscriminatorValue)); });
        deserializerMap.put("processed", (n) -> { this.setProcessed(n.getLongValue()); });
        deserializerMap.put("started", (n) -> { this.setStarted(n.getBooleanValue()); });
        deserializerMap.put("syncMode", (n) -> { this.setSyncMode(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Gets the parameters property value. Named string values declared by the Import stream.
     * @return a {@link ImportStreamParameters}
     */
    @jakarta.annotation.Nullable
    public ImportStreamParameters getParameters() {
        return this.backingStore.get("parameters");
    }
    /**
     * Gets the processed property value. The processed property
     * @return a {@link Long}
     */
    @jakarta.annotation.Nullable
    public Long getProcessed() {
        return this.backingStore.get("processed");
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
     * Gets the syncMode property value. The saved sync mode. Empty before a run is started.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getSyncMode() {
        return this.backingStore.get("syncMode");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeBooleanValue("complete", this.getComplete());
        writer.writeBooleanValue("failed", this.getFailed());
        writer.writeObjectValue("parameters", this.getParameters());
        writer.writeLongValue("processed", this.getProcessed());
        writer.writeBooleanValue("started", this.getStarted());
        writer.writeStringValue("syncMode", this.getSyncMode());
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
     * Sets the parameters property value. Named string values declared by the Import stream.
     * @param value Value to set for the parameters property.
     */
    public void setParameters(@jakarta.annotation.Nullable final ImportStreamParameters value) {
        this.backingStore.set("parameters", value);
    }
    /**
     * Sets the processed property value. The processed property
     * @param value Value to set for the processed property.
     */
    public void setProcessed(@jakarta.annotation.Nullable final Long value) {
        this.backingStore.set("processed", value);
    }
    /**
     * Sets the started property value. The started property
     * @param value Value to set for the started property.
     */
    public void setStarted(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("started", value);
    }
    /**
     * Sets the syncMode property value. The saved sync mode. Empty before a run is started.
     * @param value Value to set for the syncMode property.
     */
    public void setSyncMode(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("syncMode", value);
    }
}

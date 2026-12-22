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
 * What the run has applied up to its last committed page.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class StreamImportProgress implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link StreamImportProgress} and sets the default values.
     */
    public StreamImportProgress() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link StreamImportProgress}
     */
    @jakarta.annotation.Nonnull
    public static StreamImportProgress createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new StreamImportProgress();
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
     * Gets the created property value. Contacts created, or Events recorded.
     * @return a {@link Long}
     */
    @jakarta.annotation.Nullable
    public Long getCreated() {
        return this.backingStore.get("created");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(4);
        deserializerMap.put("created", (n) -> { this.setCreated(n.getLongValue()); });
        deserializerMap.put("processed", (n) -> { this.setProcessed(n.getLongValue()); });
        deserializerMap.put("skipped", (n) -> { this.setSkipped(n.getLongValue()); });
        deserializerMap.put("updated", (n) -> { this.setUpdated(n.getLongValue()); });
        return deserializerMap;
    }
    /**
     * Gets the processed property value. Order operations processed.
     * @return a {@link Long}
     */
    @jakarta.annotation.Nullable
    public Long getProcessed() {
        return this.backingStore.get("processed");
    }
    /**
     * Gets the skipped property value. Records left out.
     * @return a {@link Long}
     */
    @jakarta.annotation.Nullable
    public Long getSkipped() {
        return this.backingStore.get("skipped");
    }
    /**
     * Gets the updated property value. Contacts updated.
     * @return a {@link Long}
     */
    @jakarta.annotation.Nullable
    public Long getUpdated() {
        return this.backingStore.get("updated");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeLongValue("created", this.getCreated());
        writer.writeLongValue("processed", this.getProcessed());
        writer.writeLongValue("skipped", this.getSkipped());
        writer.writeLongValue("updated", this.getUpdated());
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
     * Sets the created property value. Contacts created, or Events recorded.
     * @param value Value to set for the created property.
     */
    public void setCreated(@jakarta.annotation.Nullable final Long value) {
        this.backingStore.set("created", value);
    }
    /**
     * Sets the processed property value. Order operations processed.
     * @param value Value to set for the processed property.
     */
    public void setProcessed(@jakarta.annotation.Nullable final Long value) {
        this.backingStore.set("processed", value);
    }
    /**
     * Sets the skipped property value. Records left out.
     * @param value Value to set for the skipped property.
     */
    public void setSkipped(@jakarta.annotation.Nullable final Long value) {
        this.backingStore.set("skipped", value);
    }
    /**
     * Sets the updated property value. Contacts updated.
     * @param value Value to set for the updated property.
     */
    public void setUpdated(@jakarta.annotation.Nullable final Long value) {
        this.backingStore.set("updated", value);
    }
}

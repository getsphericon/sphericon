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
 * Saved configuration and progress of a historical Event stream.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class EventImportSettings implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link EventImportSettings} and sets the default values.
     */
    public EventImportSettings() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link EventImportSettings}
     */
    @jakarta.annotation.Nonnull
    public static EventImportSettings createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new EventImportSettings();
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
        deserializerMap.put("parameters", (n) -> { this.setParameters(n.getObjectValue(ImportStreamParameters::createFromDiscriminatorValue)); });
        deserializerMap.put("progress", (n) -> { this.setProgress(n.getObjectValue(EventImportProgress::createFromDiscriminatorValue)); });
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
     * Gets the progress property value. Progress committed for a single historical Event stream.
     * @return a {@link EventImportProgress}
     */
    @jakarta.annotation.Nullable
    public EventImportProgress getProgress() {
        return this.backingStore.get("progress");
    }
    /**
     * Gets the syncMode property value. The syncMode property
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
        writer.writeObjectValue("parameters", this.getParameters());
        writer.writeObjectValue("progress", this.getProgress());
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
     * Sets the parameters property value. Named string values declared by the Import stream.
     * @param value Value to set for the parameters property.
     */
    public void setParameters(@jakarta.annotation.Nullable final ImportStreamParameters value) {
        this.backingStore.set("parameters", value);
    }
    /**
     * Sets the progress property value. Progress committed for a single historical Event stream.
     * @param value Value to set for the progress property.
     */
    public void setProgress(@jakarta.annotation.Nullable final EventImportProgress value) {
        this.backingStore.set("progress", value);
    }
    /**
     * Sets the syncMode property value. The syncMode property
     * @param value Value to set for the syncMode property.
     */
    public void setSyncMode(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("syncMode", value);
    }
}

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
 * The saved configuration and the run of one Import stream.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class StreamImport implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link StreamImport} and sets the default values.
     */
    public StreamImport() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link StreamImport}
     */
    @jakarta.annotation.Nonnull
    public static StreamImport createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new StreamImport();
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(6);
        deserializerMap.put("fields", (n) -> { this.setFields(n.getCollectionOfPrimitiveValues(String.class)); });
        deserializerMap.put("mode", (n) -> { this.setMode(n.getEnumValue(CustomerImportMode::forValue)); });
        deserializerMap.put("parameters", (n) -> { this.setParameters(n.getObjectValue(ImportStreamParameters::createFromDiscriminatorValue)); });
        deserializerMap.put("progress", (n) -> { this.setProgress(n.getObjectValue(StreamImportProgress::createFromDiscriminatorValue)); });
        deserializerMap.put("state", (n) -> { this.setState(n.getEnumValue(StreamImportState::forValue)); });
        deserializerMap.put("syncMode", (n) -> { this.setSyncMode(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Gets the fields property value. The fields property
     * @return a {@link java.util.List<String>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<String> getFields() {
        return this.backingStore.get("fields");
    }
    /**
     * Gets the mode property value. Which fields a stream of customers takes; `disabled` for other streams until they are saved.
     * @return a {@link CustomerImportMode}
     */
    @jakarta.annotation.Nullable
    public CustomerImportMode getMode() {
        return this.backingStore.get("mode");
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
     * Gets the progress property value. What the run has applied up to its last committed page.
     * @return a {@link StreamImportProgress}
     */
    @jakarta.annotation.Nullable
    public StreamImportProgress getProgress() {
        return this.backingStore.get("progress");
    }
    /**
     * Gets the state property value. Where a stream&apos;s import stands.
     * @return a {@link StreamImportState}
     */
    @jakarta.annotation.Nullable
    public StreamImportState getState() {
        return this.backingStore.get("state");
    }
    /**
     * Gets the syncMode property value. The saved sync mode. Empty before the configuration is saved.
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
        writer.writeCollectionOfPrimitiveValues("fields", this.getFields());
        writer.writeEnumValue("mode", this.getMode());
        writer.writeObjectValue("parameters", this.getParameters());
        writer.writeObjectValue("progress", this.getProgress());
        writer.writeEnumValue("state", this.getState());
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
     * Sets the fields property value. The fields property
     * @param value Value to set for the fields property.
     */
    public void setFields(@jakarta.annotation.Nullable final java.util.List<String> value) {
        this.backingStore.set("fields", value);
    }
    /**
     * Sets the mode property value. Which fields a stream of customers takes; `disabled` for other streams until they are saved.
     * @param value Value to set for the mode property.
     */
    public void setMode(@jakarta.annotation.Nullable final CustomerImportMode value) {
        this.backingStore.set("mode", value);
    }
    /**
     * Sets the parameters property value. Named string values declared by the Import stream.
     * @param value Value to set for the parameters property.
     */
    public void setParameters(@jakarta.annotation.Nullable final ImportStreamParameters value) {
        this.backingStore.set("parameters", value);
    }
    /**
     * Sets the progress property value. What the run has applied up to its last committed page.
     * @param value Value to set for the progress property.
     */
    public void setProgress(@jakarta.annotation.Nullable final StreamImportProgress value) {
        this.backingStore.set("progress", value);
    }
    /**
     * Sets the state property value. Where a stream&apos;s import stands.
     * @param value Value to set for the state property.
     */
    public void setState(@jakarta.annotation.Nullable final StreamImportState value) {
        this.backingStore.set("state", value);
    }
    /**
     * Sets the syncMode property value. The saved sync mode. Empty before the configuration is saved.
     * @param value Value to set for the syncMode property.
     */
    public void setSyncMode(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("syncMode", value);
    }
}

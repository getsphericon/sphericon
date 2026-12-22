package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.SerializationWriter;
import com.microsoft.kiota.store.BackedModel;
import com.microsoft.kiota.store.BackingStore;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
@jakarta.annotation.Generated("com.microsoft.kiota")
public class SetStreamImportInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link SetStreamImportInput} and sets the default values.
     */
    public SetStreamImportInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link SetStreamImportInput}
     */
    @jakarta.annotation.Nonnull
    public static SetStreamImportInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new SetStreamImportInput();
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
        deserializerMap.put("fields", (n) -> { this.setFields(n.getCollectionOfPrimitiveValues(String.class)); });
        deserializerMap.put("mode", (n) -> { this.setMode(n.getEnumValue(CustomerImportMode::forValue)); });
        deserializerMap.put("parameters", (n) -> { this.setParameters(n.getObjectValue(ImportStreamParameters::createFromDiscriminatorValue)); });
        deserializerMap.put("syncMode", (n) -> { this.setSyncMode(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Gets the fields property value. The fields of the `manual` mode; left out, they keep their value.
     * @return a {@link java.util.List<String>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<String> getFields() {
        return this.backingStore.get("fields");
    }
    /**
     * Gets the mode property value. Required the first time for a stream of customers; left out, it keeps its value.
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
        writer.writeCollectionOfPrimitiveValues("fields", this.getFields());
        writer.writeEnumValue("mode", this.getMode());
        writer.writeObjectValue("parameters", this.getParameters());
        writer.writeStringValue("syncMode", this.getSyncMode());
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
     * Sets the fields property value. The fields of the `manual` mode; left out, they keep their value.
     * @param value Value to set for the fields property.
     */
    public void setFields(@jakarta.annotation.Nullable final java.util.List<String> value) {
        this.backingStore.set("fields", value);
    }
    /**
     * Sets the mode property value. Required the first time for a stream of customers; left out, it keeps its value.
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
     * Sets the syncMode property value. The syncMode property
     * @param value Value to set for the syncMode property.
     */
    public void setSyncMode(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("syncMode", value);
    }
}

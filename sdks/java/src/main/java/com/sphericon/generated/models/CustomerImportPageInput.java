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
public class CustomerImportPageInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link CustomerImportPageInput} and sets the default values.
     */
    public CustomerImportPageInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link CustomerImportPageInput}
     */
    @jakarta.annotation.Nonnull
    public static CustomerImportPageInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new CustomerImportPageInput();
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
        deserializerMap.put("pageToken", (n) -> { this.setPageToken(n.getStringValue()); });
        deserializerMap.put("parameters", (n) -> { this.setParameters(n.getObjectValue(ImportStreamParameters::createFromDiscriminatorValue)); });
        deserializerMap.put("syncMode", (n) -> { this.setSyncMode(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Gets the pageToken property value. The pageToken property
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getPageToken() {
        return this.backingStore.get("pageToken");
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
        writer.writeStringValue("pageToken", this.getPageToken());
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
     * Sets the pageToken property value. The pageToken property
     * @param value Value to set for the pageToken property.
     */
    public void setPageToken(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("pageToken", value);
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

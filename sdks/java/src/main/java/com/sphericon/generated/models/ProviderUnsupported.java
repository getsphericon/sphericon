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
 * Why a Provider&apos;s setup is `unsupportedProvider`: the problem found in its setup schema.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class ProviderUnsupported implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link ProviderUnsupported} and sets the default values.
     */
    public ProviderUnsupported() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link ProviderUnsupported}
     */
    @jakarta.annotation.Nonnull
    public static ProviderUnsupported createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new ProviderUnsupported();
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(2);
        deserializerMap.put("problem", (n) -> { this.setProblem(n.getEnumValue(ProviderSchemaProblem::forValue)); });
        deserializerMap.put("property", (n) -> { this.setProperty(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Gets the problem property value. Why the app cannot take a Provider&apos;s setup schema; the console words each itself.
     * @return a {@link ProviderSchemaProblem}
     */
    @jakarta.annotation.Nullable
    public ProviderSchemaProblem getProblem() {
        return this.backingStore.get("problem");
    }
    /**
     * Gets the property property value. The property the problem concerns, absent when it concerns the schema as a whole.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getProperty() {
        return this.backingStore.get("property");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeEnumValue("problem", this.getProblem());
        writer.writeStringValue("property", this.getProperty());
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
     * Sets the problem property value. Why the app cannot take a Provider&apos;s setup schema; the console words each itself.
     * @param value Value to set for the problem property.
     */
    public void setProblem(@jakarta.annotation.Nullable final ProviderSchemaProblem value) {
        this.backingStore.set("problem", value);
    }
    /**
     * Sets the property property value. The property the problem concerns, absent when it concerns the schema as a whole.
     * @param value Value to set for the property property.
     */
    public void setProperty(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("property", value);
    }
}

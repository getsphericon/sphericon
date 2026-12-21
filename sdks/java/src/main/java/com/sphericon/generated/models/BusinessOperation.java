package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.AdditionalDataHolder;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.SerializationWriter;
import com.microsoft.kiota.store.BackedModel;
import com.microsoft.kiota.store.BackingStore;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
import java.time.OffsetDateTime;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Safe diagnostic for one operation, in the order received.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class BusinessOperation implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link BusinessOperation} and sets the default values.
     */
    public BusinessOperation() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link BusinessOperation}
     */
    @jakarta.annotation.Nonnull
    public static BusinessOperation createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new BusinessOperation();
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(4);
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(BusinessOperationKind::forValue)); });
        deserializerMap.put("outcome", (n) -> { this.setOutcome(n.getEnumValue(BusinessOperationOutcome::forValue)); });
        deserializerMap.put("propertiesAsOf", (n) -> { this.setPropertiesAsOf(n.getOffsetDateTimeValue()); });
        deserializerMap.put("reason", (n) -> { this.setReason(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Gets the kind property value. The kind property
     * @return a {@link BusinessOperationKind}
     */
    @jakarta.annotation.Nullable
    public BusinessOperationKind getKind() {
        return this.backingStore.get("kind");
    }
    /**
     * Gets the outcome property value. The outcome property
     * @return a {@link BusinessOperationOutcome}
     */
    @jakarta.annotation.Nullable
    public BusinessOperationOutcome getOutcome() {
        return this.backingStore.get("outcome");
    }
    /**
     * Gets the propertiesAsOf property value. When the current object properties were read. Absent for stored occurrence facts.
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getPropertiesAsOf() {
        return this.backingStore.get("propertiesAsOf");
    }
    /**
     * Gets the reason property value. A safe reason code for an ignored operation.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getReason() {
        return this.backingStore.get("reason");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeEnumValue("kind", this.getKind());
        writer.writeEnumValue("outcome", this.getOutcome());
        writer.writeOffsetDateTimeValue("propertiesAsOf", this.getPropertiesAsOf());
        writer.writeStringValue("reason", this.getReason());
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
     * Sets the kind property value. The kind property
     * @param value Value to set for the kind property.
     */
    public void setKind(@jakarta.annotation.Nullable final BusinessOperationKind value) {
        this.backingStore.set("kind", value);
    }
    /**
     * Sets the outcome property value. The outcome property
     * @param value Value to set for the outcome property.
     */
    public void setOutcome(@jakarta.annotation.Nullable final BusinessOperationOutcome value) {
        this.backingStore.set("outcome", value);
    }
    /**
     * Sets the propertiesAsOf property value. When the current object properties were read. Absent for stored occurrence facts.
     * @param value Value to set for the propertiesAsOf property.
     */
    public void setPropertiesAsOf(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("propertiesAsOf", value);
    }
    /**
     * Sets the reason property value. A safe reason code for an ignored operation.
     * @param value Value to set for the reason property.
     */
    public void setReason(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("reason", value);
    }
}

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
 * Safe processing details for a verified Business event delivery.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class StoreOrderEvent implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link StoreOrderEvent} and sets the default values.
     */
    public StoreOrderEvent() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link StoreOrderEvent}
     */
    @jakarta.annotation.Nonnull
    public static StoreOrderEvent createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new StoreOrderEvent();
    }
    /**
     * Gets the acknowledgedAt property value. When a Member acknowledged this Conflict; only a conflicting delivery has it.
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getAcknowledgedAt() {
        return this.backingStore.get("acknowledgedAt");
    }
    /**
     * Gets the acknowledgedBy property value. The User id of the Member who acknowledged this Conflict; absent once that User is erased.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getAcknowledgedBy() {
        return this.backingStore.get("acknowledgedBy");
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(7);
        deserializerMap.put("acknowledgedAt", (n) -> { this.setAcknowledgedAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("acknowledgedBy", (n) -> { this.setAcknowledgedBy(n.getStringValue()); });
        deserializerMap.put("id", (n) -> { this.setId(n.getStringValue()); });
        deserializerMap.put("kind", (n) -> { this.setKind(n.getStringValue()); });
        deserializerMap.put("operations", (n) -> { this.setOperations(n.getCollectionOfObjectValues(BusinessOperation::createFromDiscriminatorValue)); });
        deserializerMap.put("outcome", (n) -> { this.setOutcome(n.getEnumValue(StoreOrderEventOutcome::forValue)); });
        deserializerMap.put("receivedAt", (n) -> { this.setReceivedAt(n.getOffsetDateTimeValue()); });
        return deserializerMap;
    }
    /**
     * Gets the id property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getId() {
        return this.backingStore.get("id");
    }
    /**
     * Gets the kind property value. The kind property
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getKind() {
        return this.backingStore.get("kind");
    }
    /**
     * Gets the operations property value. The operations property
     * @return a {@link java.util.List<BusinessOperation>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<BusinessOperation> getOperations() {
        return this.backingStore.get("operations");
    }
    /**
     * Gets the outcome property value. Outcome of one verified store order delivery.
     * @return a {@link StoreOrderEventOutcome}
     */
    @jakarta.annotation.Nullable
    public StoreOrderEventOutcome getOutcome() {
        return this.backingStore.get("outcome");
    }
    /**
     * Gets the receivedAt property value. The receivedAt property
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getReceivedAt() {
        return this.backingStore.get("receivedAt");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeOffsetDateTimeValue("acknowledgedAt", this.getAcknowledgedAt());
        writer.writeStringValue("acknowledgedBy", this.getAcknowledgedBy());
        writer.writeStringValue("id", this.getId());
        writer.writeStringValue("kind", this.getKind());
        writer.writeCollectionOfObjectValues("operations", this.getOperations());
        writer.writeEnumValue("outcome", this.getOutcome());
        writer.writeOffsetDateTimeValue("receivedAt", this.getReceivedAt());
        writer.writeAdditionalData(this.getAdditionalData());
    }
    /**
     * Sets the acknowledgedAt property value. When a Member acknowledged this Conflict; only a conflicting delivery has it.
     * @param value Value to set for the acknowledgedAt property.
     */
    public void setAcknowledgedAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("acknowledgedAt", value);
    }
    /**
     * Sets the acknowledgedBy property value. The User id of the Member who acknowledged this Conflict; absent once that User is erased.
     * @param value Value to set for the acknowledgedBy property.
     */
    public void setAcknowledgedBy(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("acknowledgedBy", value);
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
     * Sets the id property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @param value Value to set for the id property.
     */
    public void setId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("id", value);
    }
    /**
     * Sets the kind property value. The kind property
     * @param value Value to set for the kind property.
     */
    public void setKind(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("kind", value);
    }
    /**
     * Sets the operations property value. The operations property
     * @param value Value to set for the operations property.
     */
    public void setOperations(@jakarta.annotation.Nullable final java.util.List<BusinessOperation> value) {
        this.backingStore.set("operations", value);
    }
    /**
     * Sets the outcome property value. Outcome of one verified store order delivery.
     * @param value Value to set for the outcome property.
     */
    public void setOutcome(@jakarta.annotation.Nullable final StoreOrderEventOutcome value) {
        this.backingStore.set("outcome", value);
    }
    /**
     * Sets the receivedAt property value. The receivedAt property
     * @param value Value to set for the receivedAt property.
     */
    public void setReceivedAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("receivedAt", value);
    }
}

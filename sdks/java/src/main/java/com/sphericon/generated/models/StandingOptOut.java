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
 * An opt-out that stands on a Destination: the Sending source the person left, when, how, and the message it answered
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class StandingOptOut implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link StandingOptOut} and sets the default values.
     */
    public StandingOptOut() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link StandingOptOut}
     */
    @jakarta.annotation.Nonnull
    public static StandingOptOut createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new StandingOptOut();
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(5);
        deserializerMap.put("message", (n) -> { this.setMessage(n.getObjectValue(OptOutMessage::createFromDiscriminatorValue)); });
        deserializerMap.put("optedOutAt", (n) -> { this.setOptedOutAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("returnedByCapture", (n) -> { this.setReturnedByCapture(n.getBooleanValue()); });
        deserializerMap.put("sendingSource", (n) -> { this.setSendingSource(n.getObjectValue(SendingSource::createFromDiscriminatorValue)); });
        deserializerMap.put("via", (n) -> { this.setVia(n.getEnumValue(OptOutVia::forValue)); });
        return deserializerMap;
    }
    /**
     * Gets the message property value. The message whose link or button the person used; null for an opt-out recorded by hand or imported, made another way, or whose message is no longer named
     * @return a {@link OptOutMessage}
     */
    @jakarta.annotation.Nullable
    public OptOutMessage getMessage() {
        return this.backingStore.get("message");
    }
    /**
     * Gets the optedOutAt property value. When the person opted out
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getOptedOutAt() {
        return this.backingStore.get("optedOutAt");
    }
    /**
     * Gets the returnedByCapture property value. Whether the person returned through a link of a Captured message: the opt-out then lets through only sends that a Test inbox captures, and stands for every other
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getReturnedByCapture() {
        return this.backingStore.get("returnedByCapture");
    }
    /**
     * Gets the sendingSource property value. The Sending source opted out of
     * @return a {@link SendingSource}
     */
    @jakarta.annotation.Nullable
    public SendingSource getSendingSource() {
        return this.backingStore.get("sendingSource");
    }
    /**
     * Gets the via property value. How the person stopped; null on an opt-out recorded before the way was kept
     * @return a {@link OptOutVia}
     */
    @jakarta.annotation.Nullable
    public OptOutVia getVia() {
        return this.backingStore.get("via");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("message", this.getMessage());
        writer.writeOffsetDateTimeValue("optedOutAt", this.getOptedOutAt());
        writer.writeBooleanValue("returnedByCapture", this.getReturnedByCapture());
        writer.writeObjectValue("sendingSource", this.getSendingSource());
        writer.writeEnumValue("via", this.getVia());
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
     * Sets the message property value. The message whose link or button the person used; null for an opt-out recorded by hand or imported, made another way, or whose message is no longer named
     * @param value Value to set for the message property.
     */
    public void setMessage(@jakarta.annotation.Nullable final OptOutMessage value) {
        this.backingStore.set("message", value);
    }
    /**
     * Sets the optedOutAt property value. When the person opted out
     * @param value Value to set for the optedOutAt property.
     */
    public void setOptedOutAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("optedOutAt", value);
    }
    /**
     * Sets the returnedByCapture property value. Whether the person returned through a link of a Captured message: the opt-out then lets through only sends that a Test inbox captures, and stands for every other
     * @param value Value to set for the returnedByCapture property.
     */
    public void setReturnedByCapture(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("returnedByCapture", value);
    }
    /**
     * Sets the sendingSource property value. The Sending source opted out of
     * @param value Value to set for the sendingSource property.
     */
    public void setSendingSource(@jakarta.annotation.Nullable final SendingSource value) {
        this.backingStore.set("sendingSource", value);
    }
    /**
     * Sets the via property value. How the person stopped; null on an opt-out recorded before the way was kept
     * @param value Value to set for the via property.
     */
    public void setVia(@jakarta.annotation.Nullable final OptOutVia value) {
        this.backingStore.set("via", value);
    }
}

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
 * The hours a Sending window is open on one day of the week, in the recipient&apos;s local time
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class SendingWindowHours implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link SendingWindowHours} and sets the default values.
     */
    public SendingWindowHours() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link SendingWindowHours}
     */
    @jakarta.annotation.Nonnull
    public static SendingWindowHours createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new SendingWindowHours();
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
     * Gets the day property value. The day, in the recipient&apos;s local time
     * @return a {@link Weekday}
     */
    @jakarta.annotation.Nullable
    public Weekday getDay() {
        return this.backingStore.get("day");
    }
    /**
     * Gets the endMinute property value. The minute of the day it closes, after it opens
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getEndMinute() {
        return this.backingStore.get("endMinute");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(3);
        deserializerMap.put("day", (n) -> { this.setDay(n.getEnumValue(Weekday::forValue)); });
        deserializerMap.put("endMinute", (n) -> { this.setEndMinute(n.getIntegerValue()); });
        deserializerMap.put("startMinute", (n) -> { this.setStartMinute(n.getIntegerValue()); });
        return deserializerMap;
    }
    /**
     * Gets the startMinute property value. The minute of the day it opens
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getStartMinute() {
        return this.backingStore.get("startMinute");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeEnumValue("day", this.getDay());
        writer.writeIntegerValue("endMinute", this.getEndMinute());
        writer.writeIntegerValue("startMinute", this.getStartMinute());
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
     * Sets the day property value. The day, in the recipient&apos;s local time
     * @param value Value to set for the day property.
     */
    public void setDay(@jakarta.annotation.Nullable final Weekday value) {
        this.backingStore.set("day", value);
    }
    /**
     * Sets the endMinute property value. The minute of the day it closes, after it opens
     * @param value Value to set for the endMinute property.
     */
    public void setEndMinute(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("endMinute", value);
    }
    /**
     * Sets the startMinute property value. The minute of the day it opens
     * @param value Value to set for the startMinute property.
     */
    public void setStartMinute(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("startMinute", value);
    }
}
